package autostart

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const said = "SYSTEMCTL_SAID"

// fakeSystemctl writes down what it is asked, so that the test leaves the units of this machine alone.
func fakeSystemctl(t *testing.T, script string) (asked func() string) {
	t.Helper()
	folder := t.TempDir()
	log := filepath.Join(folder, "asked")
	if err := os.WriteFile(filepath.Join(folder, "systemctl"), []byte("#!/bin/sh\n"+script+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", folder+":"+os.Getenv("PATH"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(folder, "settings"))
	t.Setenv(said, log)
	return func() string {
		text, _ := os.ReadFile(log)
		_ = os.Remove(log)
		return string(text)
	}
}

func TestOnAndOff(t *testing.T) {
	asked := fakeSystemctl(t, `echo "$@" >> "$`+said+`"`)
	path := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "systemd", "user", "regie-agent.service")
	p := Program{Name: "Regie agent", Exe: "/opt/my tools/agent", Args: []string{"connect", "-background=true"}}
	if err := Off(p.Name); err != nil || asked() != "" {
		t.Fatalf("off before anything is there: %v", err)
	}
	for range 2 {
		if err := On(p); err != nil {
			t.Fatal(err)
		}
		if got := asked(); got != "--user daemon-reload\n--user enable regie-agent.service\n" {
			t.Errorf("on asked %q", got)
		}
	}
	text, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(text), "\nExecStart=:\"/opt/my tools/agent\" \"connect\" \"-background=true\"\n") {
		t.Errorf("unit %s, %v", text, err)
	}
	if err := Off(p.Name); err != nil {
		t.Fatal(err)
	}
	if got := asked(); got != "--user disable regie-agent.service\n--user daemon-reload\n" {
		t.Errorf("off asked %q", got)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the unit is still there: %v", err)
	}
}

func TestWhatSystemctlSaysIsPassedOn(t *testing.T) {
	fakeSystemctl(t, "echo no bus here >&2; exit 1")
	if err := On(Program{Name: "Regie agent", Exe: "/opt/agent"}); err == nil || !strings.Contains(err.Error(), "no bus here") {
		t.Errorf("got %v", err)
	}
}

func TestSystemdReadsTheUnit(t *testing.T) {
	analyze, err := exec.LookPath("systemd-analyze")
	if err != nil {
		t.Skip("no systemd here")
	}
	exe := filepath.Join(t.TempDir(), "my 100% tools $HOME")
	if err := os.WriteFile(exe, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	text, err := unit(Program{Name: "Regie 100%", Exe: exe, Args: []string{`-config=a "b" \ $HOME`, "-hub=https://a.example/%20"}}, "/usr/bin:/home/me/.local/bin")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "regie-trial.service")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	// It checks that the program exists, so a word read wrongly shows.
	if output, err := exec.CommandContext(t.Context(), analyze, "verify", "--man=no", path).CombinedOutput(); err != nil || strings.Contains(string(output), "regie-trial") {
		t.Errorf("%v: %s\n%s", err, output, text)
	}
}

func TestWhatSystemdWouldNotReadIsRefused(t *testing.T) {
	for _, p := range []Program{
		{Name: "Regie agent", Exe: "/opt/agent\nExecStartPost=/bin/false"},
		{Name: "Regie agent", Exe: "/opt/agent", Args: []string{"-config=a\nb"}},
		{Name: "Regie agent", Exe: "/opt/\"my\" agent"},
	} {
		if text, err := unit(p, "/usr/bin"); !errors.Is(err, errUnwritable) {
			t.Errorf("%q %q: got %v, %s", p.Exe, p.Args, err, text)
		}
	}
}
