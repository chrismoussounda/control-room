package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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
	return []session.Past{{ID: "a", Title: "in " + folder}}, f.err
}

func (f fakePast) Resume(_ context.Context, folder, id string, req takeover.ResumeRequest) (terminal.Info, bool, error) {
	return terminal.Info{ID: "t1", Title: strings.Join([]string{folder, id, req.Profile}, " ")}, f.started, f.err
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
			API(Deps{Projects: fakeProjects{tt.unknown}, Past: tt.past, Resumer: tt.past}).
				ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))
			if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.want) || strings.Contains(rec.Body.String(), "private") {
				t.Errorf("status %d, body %s", rec.Code, rec.Body)
			}
		})
	}
}
