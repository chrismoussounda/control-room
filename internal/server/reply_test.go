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
