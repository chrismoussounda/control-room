package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chrismoussounda/control-room/internal/aside"
	"github.com/chrismoussounda/control-room/internal/session"
)

type fakeAside struct{ err error }

func (f fakeAside) Ask(context.Context, string, string) (aside.Exchange, error) {
	return aside.Exchange{ID: "x", State: aside.Answering}, f.err
}

func (f fakeAside) All(string) []aside.Exchange {
	return []aside.Exchange{{ID: "x", Question: "why?", State: aside.Done, Answer: "42"}}
}

func TestAsideEndpoints(t *testing.T) {
	for _, tt := range []struct {
		method, body string
		err          error
		status       int
		want         string
	}{
		{http.MethodGet, "", nil, http.StatusOK, `{"exchanges":[{"id":"x","question":"why?","state":"done","answer":"42"}]}`},
		{http.MethodPost, `{}`, aside.ErrStillOne, http.StatusConflict, "not answered yet"},
		{http.MethodPost, `{"question":"why?"}`, nil, http.StatusOK, `"state":"answering"`},
		{http.MethodPost, "x", nil, http.StatusBadRequest, "not a question"},
		{http.MethodPost, `{}`, aside.ErrInvalid, http.StatusBadRequest, "one short text"},
		{http.MethodPost, `{}`, session.ErrNotOpen, http.StatusNotFound, "no longer open"},
		{http.MethodPost, `{}`, errors.New("C:/private"), http.StatusInternalServerError, "could not ask"},
	} {
		rec := httptest.NewRecorder()
		API(Deps{Aside: fakeAside{tt.err}}).ServeHTTP(rec, httptest.NewRequest(tt.method, "/api/sessions/abc/aside", strings.NewReader(tt.body)))
		if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.want) {
			t.Errorf("%s %q: status %d, body %s", tt.method, tt.body, rec.Code, rec.Body)
		}
	}
}
