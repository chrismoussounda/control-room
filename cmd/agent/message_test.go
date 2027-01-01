package main

import (
	"errors"
	"flag"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chrismoussounda/control-room/internal/agent"
	"github.com/chrismoussounda/control-room/internal/message"
)

func TestAMessageLeavesByTheHubThatKnowsTheMachine(t *testing.T) {
	config := func(token, answer string, status int) string {
		hub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer "+token || r.URL.Path != "/api/agents/messages/the cloud" {
				status, answer = http.StatusTeapot, `{"error":"wrong request"}`
			}
			w.WriteHeader(status)
			_, _ = w.Write([]byte(answer))
		}))
		t.Cleanup(hub.Close)
		path := filepath.Join(t.TempDir(), "agent.json")
		if err := agent.Save(path, agent.Config{Hub: hub.URL, MachineID: "1", Token: token}); err != nil {
			t.Fatal(err)
		}
		return path
	}
	none := filepath.Join(t.TempDir(), "agent.json")
	stranger := config("a", `{"error":"unknown machine"}`, http.StatusNotFound)
	takes := config("b", "", http.StatusNoContent)
	refuses := config("c", `{"error":"closed"}`, http.StatusForbidden)

	send := func(configs ...string) error { return sendFar(t.Context(), configs, "the cloud", message.Incoming{}) }
	if err := send(none, stranger, takes); err != nil {
		t.Errorf("the second hub knows it: %v", err)
	}
	if err := send(refuses, takes); err == nil || err.Error() != "closed" {
		t.Errorf("a refusal is not asked again elsewhere: %v", err)
	}
	away := filepath.Join(t.TempDir(), "agent.json")
	if err := agent.Save(away, agent.Config{Hub: "http://127.0.0.1:1", MachineID: "1", Token: "d"}); err != nil {
		t.Fatal(err)
	}
	old := config("e", "404 page not found", http.StatusNotFound)
	if err := send(away, old, takes); err != nil {
		t.Errorf("the first hubs do not answer: %v", err)
	}
	broken := config("f", "<html>", http.StatusBadGateway)
	if err := send(broken, takes); err == nil {
		t.Error("a message that may have arrived was sent again")
	}
	if err := send(away, stranger); !errors.Is(err, errHubAway) {
		t.Errorf("one hub is away: %v", err)
	}
	if err := send(none, stranger); !errors.Is(err, message.ErrUnknownMachine) {
		t.Errorf("nobody knows it: %v", err)
	}
	if err := send(none); !errors.Is(err, agent.ErrNotEnrolled) {
		t.Errorf("no hub: %v", err)
	}
}

func TestProjectsOfAnEmptyListAreNotAllShown(t *testing.T) {
	for args, want := range map[string]int{"": 0, "-only=": 1, "-only= ,": 1, "-only=shop": 1} {
		flags := flag.NewFlagSet("x", flag.ContinueOnError)
		finder := projectFlags(flags)
		if err := flags.Parse(strings.Split(args, "|")[:min(1, len(args))]); err != nil {
			t.Fatal(err)
		}
		if got := finder().Only; len(got) != want {
			t.Errorf("%q: %q", args, got)
		}
	}
}
