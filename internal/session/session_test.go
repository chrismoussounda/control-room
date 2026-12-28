package session

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

func everyProcessAlive(int, string) bool { return true }

func writeSessionFile(t *testing.T, home, profileDir, name, content string) {
	t.Helper()
	dir := filepath.Join(home, profileDir, "sessions")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func linkDir(t *testing.T, target, link string) {
	t.Helper()
	err := os.Symlink(target, link)
	if err == nil {
		return
	}
	if runtime.GOOS != "windows" {
		t.Fatal(err)
	}
	// Windows refuses symlinks without a privilege, but junctions need none.
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput(); err != nil {
		t.Fatalf("mklink /J: %v: %s", err, out)
	}
}

func TestListReadsEveryProfile(t *testing.T) {
	home := t.TempDir()
	writeSessionFile(t, home, ".claude-profile3", "200.json",
		`{"pid":200,"sessionId":"b","cwd":"/work/shop","name":"shop","status":"busy","startedAt":2000,"statusUpdatedAt":2500,"procStart":"p200"}`)
	writeSessionFile(t, home, ".claude-profile3", "100.json",
		`{"pid":100,"sessionId":"a","cwd":"/work/bank","name":"bank","status":"idle","startedAt":1000,"statusUpdatedAt":1500,"procStart":"p100"}`)
	writeSessionFile(t, home, ".claude", "300.json",
		`{"pid":300,"sessionId":"c","cwd":"/work/site","name":"site","status":"waiting","waitingFor":"input needed","startedAt":3000,"statusUpdatedAt":3500,"procStart":"p300"}`)
	if err := os.WriteFile(filepath.Join(home, ".claude.json"), []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(home, "notes", "sessions"), 0o750); err != nil {
		t.Fatal(err)
	}

	got, err := Lister{Home: home, Alive: everyProcessAlive, TerminalOf: func(pid int) string {
		if pid == 200 {
			return "t1"
		}
		return ""
	}, Asks: func() map[int][]Ask { return map[int][]Ask{100: {{ID: "r1"}}} }}.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	want := []Session{
		{Profile: "claude", PID: 300, ID: "c", Name: "site", Cwd: "/work/site", Status: StatusWaiting, WaitingFor: "input needed",
			StartedAt: time.UnixMilli(3000).UTC(), StatusSince: time.UnixMilli(3500).UTC()},
		{Profile: "claude-profile3", PID: 100, ID: "a", Name: "bank", Cwd: "/work/bank", Status: StatusIdle,
			StartedAt: time.UnixMilli(1000).UTC(), StatusSince: time.UnixMilli(1500).UTC(), Asks: []Ask{{ID: "r1"}}},
		{Profile: "claude-profile3", PID: 200, ID: "b", Name: "shop", Cwd: "/work/shop", Status: StatusBusy,
			StartedAt: time.UnixMilli(2000).UTC(), StatusSince: time.UnixMilli(2500).UTC(), TerminalID: "t1"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d sessions, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if !reflect.DeepEqual(got[i], want[i]) {
			t.Errorf("session %d:\n got %+v\nwant %+v", i, got[i], want[i])
		}
	}
}

func TestListReadsTheContextSize(t *testing.T) {
	home := t.TempDir()
	writeSessionFile(t, home, ".claude-profile3", "100.json", `{"pid":100,"sessionId":"a"}`)
	writeTranscript(t, filepath.Join(home, ".claude-profile3"), "C--work-bank", "a",
		`{"type":"assistant","message":{"usage":{"input_tokens":7,"cache_read_input_tokens":50000}}}`)

	got, err := Lister{Home: home, Alive: everyProcessAlive}.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || got[0].ContextTokens != 50007 {
		t.Fatalf("got %+v, want one session with 50007 context tokens", got)
	}
}

func TestListCountsLinkedSessionFoldersOnce(t *testing.T) {
	home := t.TempDir()
	writeSessionFile(t, home, ".claude", "100.json", `{"pid":100,"sessionId":"a"}`)
	if err := os.Mkdir(filepath.Join(home, ".claude-profile2"), 0o750); err != nil {
		t.Fatal(err)
	}
	linkDir(t, filepath.Join(home, ".claude", "sessions"), filepath.Join(home, ".claude-profile2", "sessions"))

	got, err := Lister{Home: home, Alive: everyProcessAlive}.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || got[0].Profile != "claude" {
		t.Fatalf("got %+v, want session a once, under the claude profile", got)
	}
}

func TestWorkingCountsForTheOwnerOrForAllThatShareTheFolder(t *testing.T) {
	home := t.TempDir()
	for name, content := range map[string]string{
		"1.json": `{"pid":1,"sessionId":"a","status":"busy"}`,
		"2.json": `{"pid":2,"sessionId":"b","status":"shell"}`,
		"3.json": `{"pid":3,"sessionId":"c","status":"waiting"}`,
		"4.json": `{"pid":4,"sessionId":"d","status":"idle"}`,
	} {
		writeSessionFile(t, home, ".claude", name, content)
	}
	writeSessionFile(t, home, ".claude-profile3", "5.json", `{"pid":5,"sessionId":"e","status":"busy"}`)
	if err := os.Mkdir(filepath.Join(home, ".claude-profile2"), 0o750); err != nil {
		t.Fatal(err)
	}
	linkDir(t, filepath.Join(home, ".claude", "sessions"), filepath.Join(home, ".claude-profile2", "sessions"))

	check := func(first, second int) {
		t.Helper()
		got, err := Lister{Home: home, Alive: everyProcessAlive}.Working(t.Context())
		if err != nil || got["claude"] != first || got["claude-profile2"] != second || got["claude-profile3"] != 1 {
			t.Errorf("got %v, %v, want %d and %d", got, err, first, second)
		}
	}
	check(2, 2)
	writeTranscript(t, filepath.Join(home, ".claude-profile2"), "C--work", "a", `{}`)
	check(1, 2)
}

func TestListSkipsDeadProcessesAndUnreadableFiles(t *testing.T) {
	home := t.TempDir()
	writeSessionFile(t, home, ".claude-profile2", "100.json",
		`{"pid":100,"sessionId":"a","procStart":"p100"}`)
	writeSessionFile(t, home, ".claude-profile2", "200.json",
		`{"pid":200,"sessionId":"b","procStart":"p200"}`)
	writeSessionFile(t, home, ".claude-profile2", "300.json", `{"pid":300,"sess`)
	writeSessionFile(t, home, ".claude-profile2", "400.json", `{"pid":400}`)
	writeSessionFile(t, home, ".claude-profile2", "100.abc.key", `secret`)

	alive := func(pid int, procStart string) bool { return pid == 200 && procStart == "p200" }
	got, err := Lister{Home: home, Alive: alive}.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || got[0].ID != "b" {
		t.Fatalf("got %+v, want only session b", got)
	}
}

func TestListWithoutProfilesIsEmptyNotNil(t *testing.T) {
	got, err := Lister{Home: t.TempDir(), Alive: everyProcessAlive}.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || len(got) != 0 {
		t.Fatalf("got %#v, want an empty, non-nil list", got)
	}
}

func TestListStopsWhenTheContextIsCancelled(t *testing.T) {
	home := t.TempDir()
	writeSessionFile(t, home, ".claude", "100.json", `{"pid":100,"sessionId":"a"}`)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := Lister{Home: home, Alive: everyProcessAlive}.List(ctx)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
}

func TestListFailsWhenTheHomeFolderIsMissing(t *testing.T) {
	_, err := Lister{Home: filepath.Join(t.TempDir(), "gone"), Alive: everyProcessAlive}.List(t.Context())
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("got %v, want a not-exist error", err)
	}
}

func TestProfilesIncludeOnesWithoutSessionsAndSkipOtherFolders(t *testing.T) {
	home := t.TempDir()
	for _, path := range []string{
		filepath.Join(".claude", "sessions"),
		filepath.Join(".claude-profile2", "sessions"),
		".claude-profile5",
		".claude-server-commander",
		"projects",
	} {
		if err := os.MkdirAll(filepath.Join(home, path), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{filepath.Join(".claude-profile5", ".credentials.json"), ".claude.json"} {
		if err := os.WriteFile(filepath.Join(home, path), []byte("{}"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	profiles, err := Lister{Home: home}.Profiles()
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"claude", "claude-profile2", "claude-profile5"}
	if !slices.Equal(profiles, want) {
		t.Errorf("profiles = %q, want %q", profiles, want)
	}
}
