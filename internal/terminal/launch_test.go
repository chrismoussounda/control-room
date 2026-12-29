package terminal

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"
)

func testLauncher(home string, environ ...string) Launcher {
	return Launcher{
		Home:     home,
		Profiles: func() ([]string, error) { return []string{"claude", "claude-profile2"}, nil },
		Environ:  func() []string { return environ },
		Shell:    []string{"myshell", "-NoLogo"},
	}
}

func TestSpecForAShell(t *testing.T) {
	home := t.TempDir()
	spec, err := testLauncher(home, "PATH=/bin").Spec(Request{Kind: KindShell, Cols: 100, Rows: 30})
	if err != nil {
		t.Fatal(err)
	}

	if spec.Command != "myshell" || !slices.Equal(spec.Args, []string{"-NoLogo"}) {
		t.Errorf("command %q %q", spec.Command, spec.Args)
	}
	if spec.Dir != home || spec.Cols != 100 || spec.Rows != 30 {
		t.Errorf("spec = %+v, want the home folder and the asked size", spec)
	}
	if !slices.Equal(spec.Env, []string{"PATH=/bin"}) {
		t.Errorf("env = %q", spec.Env)
	}
}

func TestSpecForAShellDropsTheVariablesOfASurroundingSession(t *testing.T) {
	spec, err := testLauncher(t.TempDir(), "PATH=/bin", "NO_COLOR=1", "CLAUDECODE=1", "CLAUDE_CODE_SESSION_ID=abc", "CLAUDE_CODE_MESSAGING_TOKEN=t", "CLAUDE_CODE_ENTRYPOINT=cli", "CLAUDE_PID=7",
		"CLAUDE_CONFIG_DIR=/mine", "CLAUDE_CODE_GIT_BASH_PATH=/bash").
		Spec(Request{Kind: KindShell})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"PATH=/bin", "CLAUDE_CONFIG_DIR=/mine", "CLAUDE_CODE_GIT_BASH_PATH=/bash"}; !slices.Equal(spec.Env, want) {
		t.Errorf("env = %q, want %q", spec.Env, want)
	}
}

func TestSpecForClaudeSetsTheProfileFolder(t *testing.T) {
	home := t.TempDir()
	spec, err := testLauncher(home, "PATH=/bin", "NO_COLOR=1", "CLAUDE_CONFIG_DIR=/elsewhere", "CLAUDE_CODE_USE_X=1").
		Spec(Request{Kind: KindClaude, Profile: "claude-profile2", Cwd: home})
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"PATH=/bin", "NO_COLOR=1", "CLAUDE_CODE_USE_X=1", "CLAUDE_CONFIG_DIR=" + filepath.Join(home, ".claude-profile2")}
	if spec.Command != "claude" || !slices.Equal(spec.Env, want) {
		t.Errorf("command %q env %q, want claude with %q", spec.Command, spec.Env, want)
	}
}

func TestSpecForTheDefaultProfileSetsNoFolderAndDropsTheVariablesOfASurroundingSession(t *testing.T) {
	home := t.TempDir()
	spec, err := testLauncher(home, "PATH=/bin", "CLAUDECODE=1", "CLAUDE_CODE_CHILD_SESSION=1", "CLAUDE_PID=7", "Claude_Effort=high", "CLAUDE_CONFIG_DIR=/elsewhere").
		Spec(Request{Kind: KindClaude, Profile: "claude"})
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"PATH=/bin"}
	if !slices.Equal(spec.Env, want) {
		t.Errorf("env = %q, want %q", spec.Env, want)
	}
}

func TestSpecRejectsBadRequests(t *testing.T) {
	home := t.TempDir()
	requests := []Request{
		{Kind: "ssh"},
		{Kind: KindClaude, Profile: "claude-profile9"},
		{Kind: KindClaude, Profile: "../claude"},
		{Kind: KindShell, Cwd: filepath.Join(home, "missing")},
		{Kind: KindShell, Cwd: "relative"},
	}
	for _, req := range requests {
		if _, err := testLauncher(home).Spec(req); !errors.Is(err, ErrInvalidRequest) {
			t.Errorf("Spec(%+v) = %v, want ErrInvalidRequest", req, err)
		}
	}
}

func TestSpecGoesOnWithASession(t *testing.T) {
	for prompt, want := range map[string][]string{"": {"--resume", "abc"}, "go on": {"--resume", "abc", "go on"}} {
		spec, err := testLauncher(t.TempDir()).Spec(Request{Kind: KindClaude, Profile: "claude", Resume: "abc", Prompt: prompt})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(spec.Args, want) {
			t.Errorf("args %q, want %q", spec.Args, want)
		}
	}
}
