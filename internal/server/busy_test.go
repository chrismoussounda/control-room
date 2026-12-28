package server

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chrismoussounda/control-room/internal/busy"
	"github.com/chrismoussounda/control-room/internal/session"
	"github.com/chrismoussounda/control-room/internal/terminal"
)

func TestBusyStateIsReadAndChanged(t *testing.T) {
	srv := httptest.NewServer(New(Deps{
		Sessions:  fakeLister{},
		Feed:      session.NewFeed(),
		Terminals: terminal.NewManager(),
		Busy:      busy.Beside(filepath.Join(t.TempDir(), "agent.json")),
	}))
	defer srv.Close()

	steps := []struct {
		method, body string
		status       int
		want         string
	}{
		{http.MethodGet, "", http.StatusOK, `{"busy":false}`},
		{http.MethodPut, `{"busy":true}`, http.StatusOK, `{"busy":true,"since":"`},
		{http.MethodPut, `{}`, http.StatusBadRequest, `{"error":`},
		{http.MethodGet, "", http.StatusOK, `{"busy":true,"since":"`},
		{http.MethodPut, `{"busy":false}`, http.StatusOK, `{"busy":false}`},
	}
	for _, step := range steps {
		status, body := do(t, step.method, srv.URL+"/api/busy", step.body, nil)
		if status != step.status || !strings.HasPrefix(string(body), step.want) {
			t.Errorf("%s %s = %d %s, want %d %s", step.method, step.body, status, body, step.status, step.want)
		}
	}
}

func TestAbsenceJournalIsGiven(t *testing.T) {
	keeper := busy.Beside(filepath.Join(t.TempDir(), "agent.json"))
	srv := httptest.NewServer(New(Deps{Sessions: fakeLister{}, Feed: session.NewFeed(), Terminals: terminal.NewManager(), Busy: keeper}))
	defer srv.Close()

	if status, body := do(t, http.MethodGet, srv.URL+"/api/absence", "", nil); status != http.StatusOK || strings.TrimSpace(string(body)) != `{"entries":[]}` {
		t.Fatalf("before any entry: %d %s", status, body)
	}
	if err := keeper.Record(busy.Entry{Kind: busy.KindHeld, Session: "s1", Detail: "git push"}); err != nil {
		t.Fatal(err)
	}
	if status, body := do(t, http.MethodGet, srv.URL+"/api/absence", "", nil); status != http.StatusOK || !strings.Contains(string(body), `"kind":"held","session":"s1"`) {
		t.Fatalf("after one: %d %s", status, body)
	}
}
