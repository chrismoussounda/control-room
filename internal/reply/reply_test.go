package reply

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/chrismoussounda/control-room/internal/session"
)

var since = time.UnixMilli(1500).UTC()

// service shows the session in each state in turn, then stays on the last one.
func service(typed *[]string, states ...session.Original) *Service {
	return &Service{
		Find: func(context.Context, string) (session.Original, error) {
			state := states[0]
			if len(states) > 1 {
				states = states[1:]
			}
			return state, nil
		},
		Type: func(_ string, input []byte) error {
			*typed = append(*typed, string(input))
			return nil
		},
	}
}

func TestSend(t *testing.T) {
	idle := session.Original{Status: session.StatusIdle, TerminalID: "t1"}
	waiting := session.Original{Status: session.StatusWaiting, WaitingFor: session.WaitingForInput, StatusSince: since, TerminalID: "t1"}
	permission := session.Original{Status: session.StatusWaiting, WaitingFor: "permission prompt", StatusSince: since, TerminalID: "t1"}
	byHand := session.Original{Status: session.StatusIdle}
	tests := []struct {
		name   string
		states []session.Original
		req    Request
		typed  []string
		err    error
	}{
		{"a text", []session.Original{idle}, Request{Text: "go\r\non\n"}, []string{"\x1b[200~go\non\x1b[201~", "\r"}, nil},
		{"a text that tries to press keys", []session.Original{idle}, Request{Text: "a\x1b[201~\x03b"}, []string{"\x1b[200~a[201~b\x1b[201~", "\r"}, nil},
		{"a text while a question is open", []session.Original{waiting}, Request{Text: "go"}, nil, ErrWaiting},
		{"a question that opens under the text", []session.Original{idle, waiting}, Request{Text: "go"}, []string{"\x1b[200~go\x1b[201~"}, ErrTyped},
		{"a text that ends with a backslash", []session.Original{idle}, Request{Text: `C:\`}, []string{"\x1b[200~C:\\ \x1b[201~", "\r"}, nil},
		{"a session opened by hand", []session.Original{byHand}, Request{Text: "go"}, nil, ErrNoTerminal},
		{"a choice", []session.Original{waiting}, Request{Choice: "2", Since: since}, []string{"2"}, nil},
		{"enter", []session.Original{waiting}, Request{Choice: "enter", Since: since}, []string{"\r"}, nil},
		{"a choice for an earlier question", []session.Original{waiting}, Request{Choice: "2", Since: since.Add(-time.Second)}, nil, ErrAnswered},
		{"a choice for a permission", []session.Original{permission}, Request{Choice: "1", Since: since}, nil, ErrAnswered},
		{"a choice without a question", []session.Original{idle}, Request{Choice: "2", Since: since}, nil, ErrAnswered},
		{"an unknown choice", []session.Original{waiting}, Request{Choice: "9", Since: since}, nil, ErrInvalid},
		{"blank", []session.Original{idle}, Request{Text: " \n"}, nil, ErrInvalid},
		{"both", []session.Original{waiting}, Request{Text: "go", Choice: "1", Since: since}, nil, ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var typed []string
			err := service(&typed, tt.states...).Send(t.Context(), "abc", tt.req)
			if !errors.Is(err, tt.err) || !slices.Equal(typed, tt.typed) {
				t.Errorf("Send = %v, typed %q", err, typed)
			}
		})
	}
}

func TestAStuckTerminalHoldsUpOnlyItsOwnSession(t *testing.T) {
	release := make(chan struct{})
	typed := make(chan string, 4)
	s := &Service{
		Patience: 700 * time.Millisecond,
		Find: func(_ context.Context, id string) (session.Original, error) {
			return session.Original{Status: session.StatusIdle, TerminalID: id}, nil
		},
		Type: func(id string, input []byte) error {
			if id == "stuck" {
				<-release
			}
			typed <- id + string(input)
			return nil
		},
	}
	for range 2 {
		if err := s.Send(t.Context(), "stuck", Request{Text: "go"}); !errors.Is(err, ErrStuck) {
			t.Fatalf("Send to a stuck terminal = %v", err)
		}
	}
	if err := s.Send(t.Context(), "other", Request{Text: "go"}); err != nil {
		t.Fatalf("Send to another session = %v", err)
	}
	<-typed
	<-typed

	close(release)
	if got := <-typed; got != "stuck\x1b[200~go\x1b[201~" {
		t.Fatalf("typed %q", got)
	}
	select {
	case late := <-typed:
		t.Errorf("typed %q after the failure was reported", late)
	case <-time.After(2 * pasteSettles):
	}
}
