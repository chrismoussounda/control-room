//go:build !windows

package terminal

import (
	"slices"
	"testing"
)

func TestTheTerminalTypeIsThatOfThePage(t *testing.T) {
	got := terminalEnviron([]string{"TERM=dumb", "HOME=/home/me", "COLORTERM=24bit"})

	want := []string{"HOME=/home/me", "TERM=xterm-256color", "COLORTERM=truecolor"}
	if !slices.Equal(got, want) {
		t.Errorf("environment = %q, want %q", got, want)
	}
}

func TestTheTerminalTypeIsSetWhenTheAgentEnvironmentIsKept(t *testing.T) {
	if got := terminalEnviron(nil); !slices.Contains(got, "TERM=xterm-256color") {
		t.Errorf("environment %q has no terminal type", got)
	}
}
