package reply

import (
	"context"
	"strings"
	"testing"

	"github.com/chrismoussounda/control-room/internal/session"
)

// As Claude Code 2.1.358 draws it in 80 columns.
func box() []string {
	line := func(text string) string { return "│" + text + strings.Repeat(" ", 78-len([]rune(text))) + "│" }
	return []string{
		"● before", "╭" + strings.Repeat("─", 78) + "╮", line(" ❯ What is it?"), line(""), line(" ● A lighthouse"),
		line(" " + strings.Repeat("─", 76)), line(" ❯ Ask a side question ⏎"), "╰" + strings.Repeat("─", 78) + "╯", "  ⏵⏵ auto mode on",
	}
}

func TestAnOpenBoxIsClosedBeforeTyping(t *testing.T) {
	typed, open := "", true
	s := &Service{
		Type: func(_ string, input []byte) error {
			typed += string(input)
			open = false
			return nil
		},
		Screen: func(string) ([]string, error) {
			if open {
				return box(), nil
			}
			return []string{"  ⏵⏵ auto mode on"}, nil
		},
	}
	for range 2 {
		if err := s.leaveAside(context.Background(), session.Original{TerminalID: "t1"}); err != nil {
			t.Fatal(err)
		}
	}
	if typed != closeAside {
		t.Errorf("typed %q", typed)
	}
	if other := []string{"╭" + strings.Repeat("─", 78) + "╮", "│ text │", "╰" + strings.Repeat("─", 78) + "╯"}; asideOn(other) {
		t.Error("another box is taken for a side question")
	}
}
