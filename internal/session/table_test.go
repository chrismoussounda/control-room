package session

import (
	"strings"
	"testing"
	"time"
)

func TestWriteTable(t *testing.T) {
	now := time.UnixMilli(100 * 60 * 60 * 1000)
	sessions := []Session{
		{Profile: "claude-profile2", PID: 100, Name: "bank", Cwd: "/work/bank", Status: StatusIdle,
			StatusSince: now.Add(-30 * time.Second)},
		{Profile: "claude-profile3", PID: 200, Name: "shop", Cwd: "/work/shop", Status: StatusBusy,
			StatusSince: now.Add(-12 * time.Minute), ContextTokens: 176709},
		{Profile: "claude-profile3", PID: 300, Name: "site", Cwd: "/work/site", Status: StatusShell,
			StatusSince: now.Add(-(3*time.Hour + 5*time.Minute)), ContextTokens: 9400},
		{Profile: "claude-profile4", PID: 400, Name: "old", Cwd: "/work/old", Status: StatusIdle,
			StatusSince: now.Add(-50 * time.Hour)},
		{Profile: "claude-profile4", PID: 500, Name: "new", Cwd: "/work/new", Status: StatusBusy,
			StatusSince: time.UnixMilli(0)},
	}

	var out strings.Builder
	if err := WriteTable(&out, sessions, now); err != nil {
		t.Fatal(err)
	}

	want := strings.Join([]string{
		"PROFILE          STATUS  SINCE  CONTEXT  NAME  FOLDER      PID",
		"claude-profile2  idle    now    -        bank  /work/bank  100",
		"claude-profile3  busy    12m    177k     shop  /work/shop  200",
		"claude-profile3  shell   3h05m  9k       site  /work/site  300",
		"claude-profile4  idle    2d     -        old   /work/old   400",
		"claude-profile4  busy    -      -        new   /work/new   500",
		"",
	}, "\n")
	if out.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", out.String(), want)
	}
}

func TestWaitingFirstKeepsTheOrderOtherwise(t *testing.T) {
	sessions := []Session{
		{Name: "a", Status: StatusBusy},
		{Name: "b", Status: StatusWaiting},
		{Name: "c", Status: StatusIdle},
		{Name: "d", Status: StatusWaiting},
	}

	var names string
	for _, s := range WaitingFirst(sessions) {
		names += s.Name
	}

	if names != "bdac" {
		t.Errorf("order %q, want %q", names, "bdac")
	}
	if sessions[0].Name != "a" {
		t.Error("the given list was reordered")
	}
}
