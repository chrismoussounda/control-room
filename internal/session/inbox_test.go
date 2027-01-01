package session

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInboxHasTheKeyOfItsOwnProcess(t *testing.T) {
	home := t.TempDir()
	write := func(name, content string) { writeSessionFile(t, home, ".claude-profile2", name, content) }
	write("7.json", `{"pid":7,"sessionId":"s7","procStart":"200","messagingSocketPath":"box7"}`)
	write("7.aa.key", `{"peerToken":"old","procStartFt":"100"}`)
	write("7.bb.key", `{"peerToken":"mine","procStartFt":"200"}`)
	write("70.cc.key", `{"peerToken":"other","procStartFt":"200"}`)
	write("8.json", `{"pid":8,"sessionId":"s8"}`)
	write("9.json", `{"pid":9,"sessionId":"s9","messagingSocketPath":"box9"}`)
	lister := Lister{Home: home, Alive: func(int, string) bool { return true }}

	for _, c := range []struct {
		id   string
		want Inbox
		err  error
	}{
		{"s7", Inbox{Path: "box7", Key: "mine"}, nil},
		{"s8", Inbox{}, ErrNoInbox},
		{"s9", Inbox{Path: "box9"}, nil},
		{"gone", Inbox{}, ErrNotOpen},
	} {
		if got, err := lister.Inbox(t.Context(), c.id); got != c.want || !errors.Is(err, c.err) {
			t.Errorf("%s: got %v %v, want %v %v", c.id, got, err, c.want, c.err)
		}
	}
}

func TestNamed(t *testing.T) {
	sessions := []Session{{ID: "a", Name: "api"}, {ID: "b", Name: "web"}, {ID: "c", Name: "Web"}, {ID: "d"}}
	for asked, want := range map[string]string{"API": "a", "b": "b"} {
		if got, err := Named(sessions, asked); err != nil || got.ID != want {
			t.Errorf("%q: got %q %v", asked, got.ID, err)
		}
	}
	if _, err := Named(sessions, "web"); err == nil || !strings.Contains(err.Error(), "b, c") {
		t.Errorf("two of the same name: %v", err)
	}
	for _, asked := range []string{"", "other"} {
		if _, err := Named(sessions, asked); !errors.Is(err, ErrNotOpen) {
			t.Errorf("%q: %v", asked, err)
		}
	}
}

func TestBypassesFollowsTheLastMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.jsonl")
	bypass, auto := `{"type":"permission-mode","permissionMode":"bypassPermissions"}`, `{"type":"permission-mode","permissionMode":"auto"}`
	quoted := `{"type":"user","message":{"content":"{\"type\":\"permission-mode\"}"},"about":"permission-mode"}`
	for content, want := range map[string]bool{auto + "\n" + bypass + "\n" + quoted: true, bypass + "\n" + auto: false, "": false} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := Bypasses(path); got != want {
			t.Errorf("%q: got %v", content, got)
		}
	}
}
