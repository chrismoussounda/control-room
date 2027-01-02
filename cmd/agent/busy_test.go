package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chrismoussounda/control-room/internal/agent"
)

func TestBusyIsSharedByTheAgentsOfAMachine(t *testing.T) {
	settings := t.TempDir()
	for _, name := range []string{"APPDATA", "XDG_CONFIG_HOME", "HOME"} {
		t.Setenv(name, settings)
	}
	first, err := agent.DefaultConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	second := filepath.Join(filepath.Dir(filepath.Dir(first)), "regie-vps", "agent.json")
	trial := filepath.Join(t.TempDir(), "agent.json")
	for _, config := range []string{first, second, trial} {
		if err := agent.Save(config, agent.Config{Hub: "https://hub.example", Token: "t"}); err != nil {
			t.Fatal(err)
		}
	}
	turn := func(config string, on bool) {
		t.Helper()
		keeper, err := openBusy(config)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := keeper.Set(on, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	held := func() bool {
		t.Helper()
		var output bytes.Buffer
		event := `{"hook_event_name":"PreToolUse","tool_name":"Bash","session_id":"s","cwd":"/work/shop","tool_input":{"command":"git push"}}`
		if err := busyHook(nil, strings.NewReader(event), &output); err != nil {
			t.Fatal(err)
		}
		return output.Len() > 0
	}

	turn(trial, true)
	if held() {
		t.Error("a trial makes the sessions of the user wait")
	}
	turn(second, true)
	if !held() {
		t.Error("busy on the page of the second hub does nothing")
	}
	keeper, err := openBusy(second)
	if err != nil {
		t.Fatal(err)
	}
	if entries, err := keeper.Entries(); err != nil || len(entries) != 1 || entries[0].Detail != "git push" {
		t.Errorf("the second page lists %+v, %v", entries, err)
	}
	turn(first, false)
	if held() {
		t.Error("still busy once back on the first page")
	}
}
