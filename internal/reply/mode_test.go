package reply

import (
	"context"
	"errors"
	"testing"

	"github.com/chrismoussounda/control-room/internal/session"
)

func TestModeOn(t *testing.T) {
	for _, tt := range []struct {
		name   string
		screen []string
		want   Mode
	}{
		{"manual", []string{"❯", "  ⏸ manual mode on · ← for agents"}, "manual"},
		{"edits", []string{"  ⏵⏵ accept edits on (shift+tab to cycle)", ""}, "edits"},
		{"bypass", []string{"  ⏵⏵ bypass permissions on (shift+tab to cycle)"}, "bypass"},
		{"only told in the conversation", []string{"plan mode on", "1", "2", "3", "4", "5", "6"}, ""},
		{"a menu over it", []string{"❯ /", "  /model"}, ""},
	} {
		if got := modeOn(tt.screen); got != tt.want {
			t.Errorf("%s: %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestNextMode(t *testing.T) {
	status, shown, typed := session.StatusBusy, "plan mode on", ""
	s := &Service{
		Find: func(context.Context, string) (session.Original, error) {
			return session.Original{Status: status, TerminalID: "t1"}, nil
		},
		Type: func(_ string, input []byte) error {
			typed += string(input)
			shown = "auto mode on"
			return nil
		},
		Screen: func(string) ([]string, error) { return []string{shown}, nil },
	}
	if mode, err := s.NextMode(t.Context(), "s1"); mode != "auto" || err != nil || typed != modeKey {
		t.Errorf("%q, %v, typed %q", mode, err, typed)
	}
	if mode, err := s.Mode(t.Context(), "s1"); mode != "auto" || err != nil {
		t.Errorf("%q, %v", mode, err)
	}

	typed, status = "", session.StatusWaiting
	if _, err := s.NextMode(t.Context(), "s1"); !errors.Is(err, ErrWaiting) || typed != "" {
		t.Errorf("under a question: %v, typed %q", err, typed)
	}
	status, shown = session.StatusIdle, "❯ /"
	if _, err := s.NextMode(t.Context(), "s1"); !errors.Is(err, ErrNoMode) || typed != "" {
		t.Errorf("without a mode on the screen: %v, typed %q", err, typed)
	}
}
