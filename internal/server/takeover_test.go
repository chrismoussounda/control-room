package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chrismoussounda/control-room/internal/session"
	"github.com/chrismoussounda/control-room/internal/takeover"
	"github.com/chrismoussounda/control-room/internal/terminal"
)

type fakeTaker struct {
	moved bool
	err   error
}

func (f fakeTaker) Take(_ context.Context, id string, _ takeover.Request) (terminal.Info, bool, error) {
	return terminal.Info{ID: "t-" + id}, f.moved, f.err
}

func TestTakeoverEndpoint(t *testing.T) {
	tests := []struct {
		name, body string
		taker      fakeTaker
		status     int
		want       string
	}{
		{"moved", `{}`, fakeTaker{moved: true}, http.StatusCreated, `"id":"t-abc"`},
		{"already in a terminal", `{}`, fakeTaker{}, http.StatusOK, `"id":"t-abc"`},
		{"not json", `x`, fakeTaker{}, http.StatusBadRequest, "not a takeover"},
		{"closed", `{}`, fakeTaker{err: session.ErrNotOpen}, http.StatusNotFound, "no longer open"},
		{"at work", `{}`, fakeTaker{err: takeover.ErrAtWork}, http.StatusConflict, "at work"},
		{"nothing to resume", `{}`, fakeTaker{err: session.ErrNotResumable}, http.StatusUnprocessableEntity, "cannot be resumed"},
		{"no room", `{}`, fakeTaker{err: terminal.ErrTooMany}, http.StatusTooManyRequests, "too many"},
		{"folder gone", `{}`, fakeTaker{err: terminal.ErrInvalidRequest}, http.StatusBadRequest, "invalid"},
		{"refused by the system", `{}`, fakeTaker{err: errors.New("access denied")}, http.StatusInternalServerError, "could not take over"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/api/sessions/abc/takeover", strings.NewReader(tt.body))
			API(Deps{Takeover: tt.taker}).ServeHTTP(rec, req)
			if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.want) {
				t.Errorf("status %d, body %s", rec.Code, rec.Body)
			}
		})
	}
}
