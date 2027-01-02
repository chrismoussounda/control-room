package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chrismoussounda/control-room/internal/limits"
	"github.com/chrismoussounda/control-room/internal/projects"
	"github.com/chrismoussounda/control-room/internal/session"
	"github.com/chrismoussounda/control-room/internal/takeover"
	"github.com/chrismoussounda/control-room/internal/terminal"
)

type fakePast struct {
	started bool
	err     error
}

func (f fakePast) Past(_ context.Context, folder string) ([]session.Past, error) {
	return []session.Past{{ID: "a", Title: "in " + folder, Tokens: 150_000, Profiles: []string{"claude", "claude-2", "claude-3"}}}, f.err
}

func (f fakePast) Resume(_ context.Context, folder, id string, req takeover.ResumeRequest) (terminal.Info, bool, error) {
	return terminal.Info{ID: "t1", Title: strings.Join([]string{folder, id, req.Profile}, " ")}, f.started, f.err
}

func adviceDeps(past fakePast, unknown error) Deps {
	return Deps{
		Projects: fakeProjects{unknown}, Past: past, Resumer: past,
		Profiles: func() ([]string, error) { return []string{"claude", "claude-2", "claude-3", "claude-4"}, nil },
		Working:  func(context.Context) (map[string]int, error) { return nil, nil },
		SignedIn: func(profile string) (bool, error) { return profile != "claude-3", nil },
		Limits: func(profile string) (limits.Limits, error) {
			used := map[string]float64{"claude": 50, "claude-2": 20}[profile]
			return limits.Limits{FiveHour: &limits.Window{Used: used, ResetsAt: time.Now().Add(time.Hour)}}, nil
		},
		Usage: func(string) (limits.SessionUse, error) { return limits.SessionUse{}, limits.ErrNoUse },
	}
}

func TestPastConversationsComeWithTheCheapestWayToGoOn(t *testing.T) {
	for _, tt := range []struct {
		name  string
		cache time.Duration
		want  string
	}{
		{"out of the cache: the roomiest that is signed in and holds it", -time.Hour, `"advice":{"profile":"claude-2","handOver":true}`},
		{"in the cache: where it was", time.Hour, `"advice":{"profile":"claude","handOver":true}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			until := time.Now().Add(tt.cache)
			deps := adviceDeps(fakePast{}, nil)
			deps.Usage = func(string) (limits.SessionUse, error) {
				return limits.SessionUse{Profile: "claude", HandoffAt: 200_000, CacheUntil: &until}, nil
			}
			rec := httptest.NewRecorder()
			API(deps).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/projects/shop/conversations", nil))
			if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), tt.want) {
				t.Errorf("status %d, body %s, want %s", rec.Code, rec.Body, tt.want)
			}
		})
	}
}

func TestPastConversationsEndpoints(t *testing.T) {
	const list, resume = "/api/projects/shop/conversations", "/api/projects/shop/conversations/a/resume"
	for _, tt := range []struct {
		name, method, path, body string
		unknown                  error
		past                     fakePast
		status                   int
		want                     string
	}{
		{"list", http.MethodGet, list, "", nil, fakePast{}, http.StatusOK, `"title":"in /work/shop"`},
		{"unknown project", http.MethodGet, list, "", projects.ErrUnknown, fakePast{}, http.StatusNotFound, "no such project"},
		{"broken list", http.MethodGet, list, "", nil, fakePast{err: errors.New("C:/private failed")}, http.StatusInternalServerError, "could not reach"},
		{"resume", http.MethodPost, resume, `{"profile":"claude-2"}`, nil, fakePast{started: true}, http.StatusCreated, "/work/shop a claude-2"},
		{"resumed already", http.MethodPost, resume, `{}`, nil, fakePast{}, http.StatusOK, `"t1"`},
		{"not json", http.MethodPost, resume, `x`, nil, fakePast{}, http.StatusBadRequest, "not a resume"},
		{"unknown project to resume in", http.MethodPost, resume, `{}`, projects.ErrUnknown, fakePast{}, http.StatusNotFound, "no such project"},
		{"still open", http.MethodPost, resume, `{}`, nil, fakePast{err: session.ErrStillOpen}, http.StatusConflict, "still open"},
		{"gone", http.MethodPost, resume, `{}`, nil, fakePast{err: session.ErrNoTranscript}, http.StatusNotFound, "no transcript"},
		{"wrong profile", http.MethodPost, resume, `{}`, nil, fakePast{err: terminal.ErrInvalidRequest}, http.StatusBadRequest, "invalid"},
		{"too many", http.MethodPost, resume, `{}`, nil, fakePast{err: terminal.ErrTooMany}, http.StatusTooManyRequests, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			API(adviceDeps(tt.past, tt.unknown)).
				ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))
			if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.want) || strings.Contains(rec.Body.String(), "private") {
				t.Errorf("status %d, body %s", rec.Code, rec.Body)
			}
		})
	}
}
