package reply

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/chrismoussounda/control-room/internal/session"
)

const boxRows = 5

// box draws the side question as Claude Code 2.1.358 does in 80 columns.
func box(rows []string, above int) []string {
	line := func(text string) string { return "│" + text + strings.Repeat(" ", 78-len([]rune(text))) + "│" }
	screen := []string{"● before", "╭" + strings.Repeat("─", 78) + "╮"}
	shown := rows[above:min(above+boxRows, len(rows))]
	for _, row := range shown {
		screen = append(screen, line(row))
	}
	var more []string
	if above > 0 {
		more = append(more, fmt.Sprintf("↑ %d more", above))
	}
	if below := len(rows) - above - len(shown); below > 0 {
		more = append(more, fmt.Sprintf("↓ %d more", below))
	}
	if len(more) > 0 {
		screen = append(screen, line(" "+strings.Join(more, " · ")))
	}
	return append(screen, line(" "+strings.Repeat("─", 76)), line(" ❯ Ask a side question ⏎"), "╰"+strings.Repeat("─", 78)+"╯", "  ⏵⏵ auto mode on")
}

func asideService(rows []string, above int) (*Service, *string) {
	typed, open := "", true
	return &Service{
		Grow: func(string, int, int) error { return nil },
		Find: func(context.Context, string) (session.Original, error) {
			return session.Original{Status: session.StatusIdle, TerminalID: "t1"}, nil
		},
		Type: func(_ string, input []byte) error {
			typed += string(input)
			switch string(input) {
			case pageDown:
				above = min(above+boxRows, len(rows)-boxRows)
			case pageUp:
				above = max(above-boxRows, 0)
			case closeAside:
				open = false
			}
			return nil
		},
		Screen: func(string) ([]string, error) {
			if !open {
				return []string{"  ⏵⏵ auto mode on"}, nil
			}
			return box(rows, above), nil
		},
	}, &typed
}

func TestAsideIsReadWhole(t *testing.T) {
	rows := []string{" ❯ What is it?", ""}
	rows = append(rows,
		" ● A lighthouse is a tower that stands on a coast and shows a light which",
		"   guides ships.", "", "   1. one", "   2. two", "   - three", "   short", "   line", "   end")
	want := "A lighthouse is a tower that stands on a coast and shows a light which guides ships.\n\n1. one\n2. two\n- three\nshort\nline\nend"
	for _, above := range []int{0, 3, len(rows) - boxRows} {
		s, _ := asideService(rows, above)
		if got, err := s.Aside(t.Context(), "s1"); err != nil || got != (Aside{AsideDone, want}) {
			t.Errorf("from %d: %v, %q", above, err, got.Answer)
		}
	}
}

func TestAsideStates(t *testing.T) {
	for state, row := range map[AsideState]string{AsideAnswering: " ✽ Answering…", AsideStopped: "   Stopped this answer."} {
		s, typed := asideService([]string{" ❯ Why?", "", row}, 0)
		if got, err := s.Aside(t.Context(), "s1"); err != nil || got != (Aside{State: state}) || *typed != "" {
			t.Errorf("%s: %+v, %v, typed %q", state, got, err, *typed)
		}
	}
	s, _ := asideService([]string{" ❯ Why?", "", " ● So."}, 0)
	if err := s.CloseAside(t.Context(), "s1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Aside(t.Context(), "s1"); !errors.Is(err, ErrNoAside) {
		t.Errorf("closed: %v", err)
	}
}

func TestAnOpenBoxIsClosedBeforeAMessage(t *testing.T) {
	for name, send := range map[string]func(*Service) error{
		"message":  func(s *Service) error { return s.Send(t.Context(), "s1", Request{Text: "hello"}) },
		"question": func(s *Service) error { return s.Ask(t.Context(), "s1", "why\n so?") },
	} {
		s, typed := asideService([]string{" ❯ Why?", "", " ● So."}, 0)
		if err := send(s); err != nil || !strings.HasPrefix(*typed, closeAside) {
			t.Errorf("%s: %v, typed %q", name, err, *typed)
		}
		if name == "question" && !strings.Contains(*typed, "/btw why so?") {
			t.Errorf("typed %q", *typed)
		}
	}
	if err := (&Service{}).Ask(t.Context(), "s1", " \n"); !errors.Is(err, ErrInvalid) {
		t.Errorf("no question: %v", err)
	}
}
