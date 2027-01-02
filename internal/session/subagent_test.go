package session

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeSubagent(t *testing.T, sessionDir, id, meta string, lines ...string) string {
	t.Helper()
	dir := filepath.Join(sessionDir, "subagents")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "agent-"+id+".jsonl")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "agent-"+id+".meta.json"), []byte(meta), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

const (
	toldToParent = `{"type":"attachment","isSidechain":true,"timestamp":"2027-01-02T09:00:00Z","attachment":{"type":"queued_command","prompt":"told to the parent","origin":{"kind":"unclassified"},"forwardedIntent":{"source":"typed"}}}`
	ownPrompt    = `{"type":"user","isSidechain":true,"timestamp":"2027-01-02T09:00:01Z","message":{"content":"count to ten"}}`
	ownAnswer    = `{"type":"assistant","isSidechain":true,"timestamp":"2027-01-02T09:00:02Z","message":{"content":[{"type":"text","text":"one"}]}}`
	saidByUser   = `{"type":"attachment","isSidechain":true,"attachment":{"type":"queued_command","prompt":"faster","origin":{"kind":"human"}}}`
	fromParent   = `{"type":"user","isSidechain":true,"isMeta":true,"origin":{"kind":"coordinator"},"message":{"content":"The coordinator sent a message while you were working:\nslower\n\nAddress this before completing your current task."}}`
	interrupted  = `{"type":"user","isSidechain":true,"message":{"content":[{"type":"text","text":"[Request interrupted by user for tool use]"}]}}`
	lastAnswer   = `{"type":"assistant","isSidechain":true,"message":{"stop_reason":"end_turn","content":[{"type":"text","text":"done"}]}}`
	fromUserMeta = `{"type":"user","isSidechain":true,"isMeta":true,"origin":{"kind":"human"},"message":{"content":"The user sent a new message while you were working:\nlouder\n\nThis is how Claude Code surfaces messages the user sends mid-turn — within the running turn."}}`
	request      = `{"type":"api-request"}`
)

func TestSubagents(t *testing.T) {
	home := t.TempDir()
	writeSessionFile(t, home, ".claude-1", "100.json", `{"pid":100,"sessionId":"abc","startedAt":1000}`)
	profileDir := filepath.Join(home, ".claude-1")
	writeTranscript(t, profileDir, "C--work-shop", "abc", typed("go"))
	dir := filepath.Join(profileDir, "projects", "C--work-shop", "abc")
	writeSubagent(t, dir, "a1", `{"description":"counts","agentType":"general-purpose","model":"m"}`, toldToParent, ownPrompt, ownAnswer, request)
	writeSubagent(t, dir, "a2", `{"description":"over","finished":true}`, ownPrompt)
	writeSubagent(t, dir, "a3", `{"description":"by hand","stoppedByUser":true}`, ownPrompt)
	writeSubagent(t, dir, "a4", `{"description":"by the session"}`, ownPrompt, interrupted, request)
	writeSubagent(t, dir, "a6", `{"description":"forgotten"}`, ownPrompt, lastAnswer, request)
	old := writeSubagent(t, dir, "a5", `{"description":"of a process that died"}`, ownPrompt)
	if err := os.Chtimes(old, time.UnixMilli(500), time.UnixMilli(500)); err != nil {
		t.Fatal(err)
	}

	lister := Lister{Home: home, Alive: everyProcessAlive}
	reports, err := lister.Subagents(t.Context(), "abc")
	if err != nil {
		t.Fatal(err)
	}
	states := map[string]SubagentState{}
	for _, r := range reports {
		states[r.ID] = r.State
	}
	want := map[string]SubagentState{"a1": SubagentRunning, "a2": SubagentFinished, "a3": SubagentStopped, "a4": SubagentStopped, "a5": SubagentStopped, "a6": SubagentFinished}
	for id, state := range want {
		if states[id] != state {
			t.Errorf("%s: %q, want %q", id, states[id], state)
		}
	}

	list, err := lister.List(t.Context())
	if err != nil || len(list) != 1 || len(list[0].Subagents) != 1 {
		t.Fatalf("list %+v, %v", list, err)
	}
	if got := list[0].Subagents[0]; got != (Subagent{ID: "a1", Description: "counts", Type: "general-purpose", Model: "m",
		StartedAt: time.Date(2027, 1, 2, 9, 0, 0, 0, time.UTC)}) {
		t.Errorf("got %+v", got)
	}

	lister.Alive = func(int, string) bool { return false }
	reports, err = lister.Subagents(t.Context(), "abc")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range reports {
		if r.State == SubagentRunning {
			t.Errorf("%s runs in a closed session", r.ID)
		}
	}
}

func TestSubagentsOfProfilesThatShareFolders(t *testing.T) {
	home := t.TempDir()
	writeSessionFile(t, home, ".claude-1", "100.json", `{"pid":100,"sessionId":"abc","startedAt":1000}`)
	one, two, three := filepath.Join(home, ".claude-1"), filepath.Join(home, ".claude-2"), filepath.Join(home, ".claude-3")
	writeTranscript(t, two, "C--work-shop", "abc", typed("go"))
	for _, dir := range []string{two, three} {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatal(err)
		}
		linkDir(t, filepath.Join(one, "sessions"), filepath.Join(dir, "sessions"))
	}
	linkDir(t, filepath.Join(two, "projects"), filepath.Join(three, "projects"))
	path := writeSubagent(t, filepath.Join(two, "projects", "C--work-shop", "abc"), "a1", `{}`, ownPrompt)

	lister := Lister{Home: home, Alive: everyProcessAlive}
	list, err := lister.List(t.Context())
	if err != nil || len(list) != 1 || len(list[0].Subagents) != 1 {
		t.Errorf("list %+v, %v", list, err)
	}
	dirs, err := lister.everyProfileDir()
	if err != nil {
		t.Fatal(err)
	}
	if files := subagentFiles(projectsDirs(dirs), "abc"); len(files) != 1 || files[0].path != path {
		t.Errorf("got %+v, want the one path %s", files, path)
	}
}

func TestSubagentMessages(t *testing.T) {
	lister, path := listerWith(t, typed("in the main chat"))
	dir := strings.TrimSuffix(path, ".jsonl")
	writeSubagent(t, dir, "a1", `{}`, toldToParent, toldToParent, ownPrompt, ownAnswer, saidByUser, toldToParent, fromParent, fromUserMeta)
	page := must(t)(lister.LatestMessages(Conversation{Session: "abc", Subagent: "a1"}))
	var got []string
	for _, m := range page.Messages {
		got = append(got, string(m.Kind)+":"+m.Text)
	}
	if want := "peer:count to ten|assistant:one|user:faster|peer:slower|user:louder"; strings.Join(got, "|") != want {
		t.Errorf("got %v", got)
	}
	if got := texts(must(t)(lister.LatestMessages(Conversation{Session: "abc"}))); got != "in the main chat" {
		t.Errorf("main chat: %q", got)
	}
	for _, id := range []string{"a2", "../a1", `..\a1`} {
		if _, err := lister.LatestMessages(Conversation{Session: "abc", Subagent: id}); !errors.Is(err, ErrNoTranscript) {
			t.Errorf("%s: %v", id, err)
		}
	}
}
