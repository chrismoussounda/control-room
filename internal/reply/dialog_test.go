package reply

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/chrismoussounda/control-room/internal/session"
)

// As Claude Code 2.1.358 draws it in 80 columns.
var oldConversation = strings.Split(`● step 14 of 14
  1. a list of the conversation
────────────────────────────────────────────────────────────────────────────────
  Resume this conversation?
  This conversation has been inactive for 7d 3h 42m and is 420.2k tokens long.

  Resuming it will use about 4% of your 5-hour usage limit.

  ❯ 1. Resume
    2. Start a new conversation  Claude can look this one up if you refer to
                                 it later

  enter to confirm · esc to resume`, "\n")

func TestDialogOn(t *testing.T) {
	got, shown := dialogOn(oldConversation)
	want := Dialog{
		Text: "Resume this conversation?\nThis conversation has been inactive for 7d 3h 42m and is 420.2k tokens long.\n" +
			"Resuming it will use about 4% of your 5-hour usage limit.",
		Options: []Option{{Label: "Resume"}, {Label: "Start a new conversation", About: "Claude can look this one up if you refer to it later"}},
	}
	if !shown || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
	for name, screen := range map[string][]string{
		"no edge":          oldConversation[3:],
		"no choice":        oldConversation[:6],
		"not from the top": append(oldConversation[:3:3], "  3. Third"),
	} {
		if d, shown := dialogOn(screen); shown {
			t.Errorf("%s: %+v", name, d)
		}
	}
}

func TestOnlyAShownChoiceIsPressed(t *testing.T) {
	since, typed := time.Now(), ""
	waitingFor := session.WaitingForDialog
	s := &Service{
		Find: func(context.Context, string) (session.Original, error) {
			return session.Original{Status: session.StatusWaiting, WaitingFor: waitingFor, StatusSince: since, TerminalID: "t1"}, nil
		},
		Type:   func(_ string, input []byte) error { typed += string(input); return nil },
		Screen: func(string) ([]string, error) { return oldConversation, nil },
	}
	for _, req := range []Request{{Choice: "3", Since: since}, {Choice: "enter", Since: since}, {Choice: "1", Since: since.Add(-time.Second)}} {
		if err := s.Send(t.Context(), "s1", req); !errors.Is(err, ErrAnswered) || typed != "" {
			t.Errorf("%+v: %v, typed %q", req, err, typed)
		}
	}
	if err := s.Send(t.Context(), "s1", Request{Choice: "2", Since: since}); err != nil || typed != "2" {
		t.Errorf("%v, typed %q", err, typed)
	}
	waitingFor = "permission prompt"
	if _, err := s.Dialog(t.Context(), "s1"); !errors.Is(err, ErrNoDialog) {
		t.Errorf("a permission: %v", err)
	}
}
