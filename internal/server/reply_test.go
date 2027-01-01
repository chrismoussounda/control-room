package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chrismoussounda/control-room/internal/reply"
	"github.com/chrismoussounda/control-room/internal/session"
)

type fakeReplier struct{ err error }

func (f fakeReplier) Send(context.Context, string, reply.Request) error { return f.err }

func (f fakeReplier) Mode(context.Context, string) (reply.Mode, error) { return "plan", f.err }

func (f fakeReplier) NextMode(context.Context, string) (reply.Mode, error) { return "auto", f.err }

func TestReplyEndpoint(t *testing.T) {
	long := strings.Repeat("x", 8<<10)
	tests := []struct {
		name, body string
		err        error
		status     int
		want       string
	}{
		{"sent", `{"text":"` + long + `"}`, nil, http.StatusNoContent, ""},
		{"not json", `x`, nil, http.StatusBadRequest, "not a reply"},
		{"too long", `{"text":"` + strings.Repeat("x", replyBodyLimit) + `"}`, nil, http.StatusRequestEntityTooLarge, "not a reply"},
		{"blank", `{}`, reply.ErrInvalid, http.StatusBadRequest, "invalid"},
		{"closed", `{}`, session.ErrNotOpen, http.StatusNotFound, "no longer open"},
		{"question open", `{}`, reply.ErrWaiting, http.StatusConflict, "waits"},
		{"question gone", `{}`, reply.ErrAnswered, http.StatusConflict, "no longer open"},
		{"opened by hand", `{}`, reply.ErrNoTerminal, http.StatusConflict, "does not run"},
		{"typed but not entered", `{}`, errors.Join(reply.ErrTyped, reply.ErrWaiting), http.StatusAccepted, "not sent"},
		{"stuck", `{}`, reply.ErrStuck, http.StatusGatewayTimeout, "does not respond"},
		{"refused by the system", `{}`, errors.New("broken pipe"), http.StatusInternalServerError, "could not reply"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/api/sessions/abc/reply", strings.NewReader(tt.body))
			API(Deps{Reply: fakeReplier{tt.err}}).ServeHTTP(rec, req)
			if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.want) {
				t.Errorf("status %d, body %s", rec.Code, rec.Body)
			}
		})
	}
}

func TestModeEndpoint(t *testing.T) {
	for _, tt := range []struct {
		method string
		err    error
		status int
		want   string
	}{
		{http.MethodGet, nil, http.StatusOK, `{"mode":"plan"}`},
		{http.MethodPost, nil, http.StatusOK, `{"mode":"auto"}`},
		{http.MethodPost, reply.ErrWaiting, http.StatusConflict, "waits"},
		{http.MethodPost, reply.ErrNoMode, http.StatusConflict, "does not show"},
	} {
		rec := httptest.NewRecorder()
		API(Deps{Reply: fakeReplier{tt.err}}).ServeHTTP(rec, httptest.NewRequest(tt.method, "/api/sessions/abc/mode", nil))
		if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.want) {
			t.Errorf("%s, %v: status %d, body %s", tt.method, tt.err, rec.Code, rec.Body)
		}
	}
}

func (f fakeReplier) Dialog(context.Context, string) (reply.Dialog, error) {
	return reply.Dialog{Text: "Resume?", Options: []reply.Option{{Label: "Resume"}}}, f.err
}

func TestDialogEndpoint(t *testing.T) {
	for _, tt := range []struct {
		err    error
		status int
		want   string
	}{
		{nil, http.StatusOK, `"options":[{"label":"Resume"}]`},
		{reply.ErrNoDialog, http.StatusConflict, "no dialog"},
	} {
		rec := httptest.NewRecorder()
		API(Deps{Reply: fakeReplier{tt.err}}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/sessions/abc/dialog", nil))
		if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.want) {
			t.Errorf("status %d, body %s", rec.Code, rec.Body)
		}
	}
}

func (f fakeReplier) Ask(context.Context, string, string) error { return f.err }

func (f fakeReplier) CloseAside(context.Context, string) error { return f.err }

func (f fakeReplier) Aside(context.Context, string) (reply.Aside, error) {
	return reply.Aside{State: reply.AsideDone, Answer: "42"}, f.err
}

func TestAsideEndpoints(t *testing.T) {
	for _, tt := range []struct {
		method, body string
		err          error
		status       int
		want         string
	}{
		{http.MethodGet, "", nil, http.StatusOK, `{"state":"done","answer":"42"}`},
		{http.MethodGet, "", reply.ErrNoAside, http.StatusConflict, "no side question"},
		{http.MethodPost, `{"question":"why?"}`, nil, http.StatusNoContent, ""},
		{http.MethodPost, "x", nil, http.StatusBadRequest, "not a question"},
		{http.MethodPost, `{}`, reply.ErrInvalid, http.StatusBadRequest, "invalid"},
		{http.MethodDelete, "", nil, http.StatusNoContent, ""},
	} {
		rec := httptest.NewRecorder()
		API(Deps{Reply: fakeReplier{tt.err}}).ServeHTTP(rec, httptest.NewRequest(tt.method, "/api/sessions/abc/aside", strings.NewReader(tt.body)))
		if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.want) {
			t.Errorf("%s %q: status %d, body %s", tt.method, tt.body, rec.Code, rec.Body)
		}
	}
}
