package reply

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/chrismoussounda/control-room/internal/session"
)

var since = time.UnixMilli(1500).UTC()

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
			if strings.Trim(string(input), clearKey+forwardKey) != "" {
				*typed = append(*typed, string(input))
			}
			return nil
		},
	}
}

func TestSend(t *testing.T) {
	idle := session.Original{Status: session.StatusIdle, TerminalID: "t1"}
	busy := session.Original{Status: session.StatusBusy, StatusSince: since, TerminalID: "t1"}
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
		{"a question that opens under the text", []session.Original{idle, idle, waiting}, Request{Text: "go"}, []string{"\x1b[200~go\x1b[201~"}, ErrTyped},
		{"a question that opens before the text", []session.Original{idle, waiting}, Request{Text: "go"}, nil, ErrWaiting},
		{"a text while the session starts", []session.Original{{TerminalID: "t1"}}, Request{Text: "go"}, nil, ErrStarting},
		{"an interrupt", []session.Original{busy}, Request{Choice: interrupt, Since: since}, []string{"\x1b"}, nil},
		{"the waiting messages at once", []session.Original{busy}, Request{Choice: now, Since: since}, []string{"\x18\x13"}, nil},
		{"the waiting messages at rest", []session.Original{idle}, Request{Choice: now, Since: since}, nil, ErrNotAtWork},
		{"a command sent to the background", []session.Original{busy}, Request{Choice: "background", Since: since}, []string{"\x02"}, nil},
		{"nothing to send to the background", []session.Original{idle}, Request{Choice: "background", Since: since}, nil, ErrNotAtWork},
		{"an interrupt of earlier work", []session.Original{busy}, Request{Choice: interrupt, Since: since.Add(-time.Second)}, nil, ErrNotAtWork},
		{"an interrupt at rest", []session.Original{idle}, Request{Choice: interrupt, Since: since}, nil, ErrNotAtWork},
		{"an interrupt under a question", []session.Original{waiting}, Request{Choice: interrupt, Since: since}, nil, ErrNotAtWork},
		{"the fourth choice", []session.Original{waiting}, Request{Choice: "4", Since: since}, []string{"4"}, nil},
		{"a text that ends with a backslash", []session.Original{idle}, Request{Text: `C:\`}, []string{"\x1b[200~C:\\ \x1b[201~", "\r"}, nil},
		{"a session opened by hand", []session.Original{byHand}, Request{Text: "go"}, nil, ErrNoTerminal},
		{"a choice", []session.Original{waiting}, Request{Choice: "2", Since: since}, []string{"2"}, nil},
		{"enter", []session.Original{waiting}, Request{Choice: "enter", Since: since}, []string{"\r"}, nil},
		{"a choice for an earlier question", []session.Original{waiting}, Request{Choice: "2", Since: since.Add(-time.Second)}, nil, ErrAnswered},
		{"a choice for a permission", []session.Original{permission}, Request{Choice: "1", Since: since}, nil, ErrAnswered},
		{"a choice without a question", []session.Original{idle}, Request{Choice: "2", Since: since}, nil, ErrAnswered},
		{"a free answer", []session.Original{waiting}, Request{Text: "Purple", Free: 4, Since: since}, []string{"4", "\x1b[200~Purple\x1b[201~", "\r"}, nil},
		{"a free answer for an earlier question", []session.Original{waiting}, Request{Text: "Purple", Free: 4, Since: since.Add(-time.Second)}, nil, ErrAnswered},
		{"a free answer to a question that closes", []session.Original{waiting, idle}, Request{Text: "Purple", Free: 4, Since: since}, []string{"4"}, ErrAnswered},
		{"a free answer that is typed as the question closes", []session.Original{waiting, waiting, idle}, Request{Text: "Purple", Free: 4, Since: since}, []string{"4", "\x1b[200~Purple\x1b[201~"}, ErrTyped},
		{"a free answer without a text", []session.Original{waiting}, Request{Choice: "4", Free: 4, Since: since}, nil, ErrInvalid},
		{"an unknown free answer", []session.Original{waiting}, Request{Text: "Purple", Free: 10, Since: since}, nil, ErrInvalid},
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

func TestASessionWithoutATerminalIsReachedByItsInbox(t *testing.T) {
	waiting := session.Original{Status: session.StatusWaiting, WaitingFor: session.WaitingForInput, StatusSince: since}
	tests := []struct {
		name  string
		state session.Original
		find  error
		req   Request
		said  []string
		err   error
	}{
		{"at rest", session.Original{Status: session.StatusIdle}, nil, Request{Text: " go\r\non\x1b "}, []string{"abc go\non"}, nil},
		{"at work", session.Original{Status: session.StatusBusy}, nil, Request{Text: "go"}, []string{"abc go"}, nil},
		{"of an unknown account", session.Original{Status: session.StatusIdle}, session.ErrNotResumable, Request{Text: "go"}, []string{"abc go"}, nil},
		{"under a question", waiting, nil, Request{Text: "go"}, nil, ErrWaiting},
		{"under a question, of an unknown account", waiting, session.ErrNotResumable, Request{Text: "go"}, nil, ErrWaiting},
		{"closed", session.Original{}, session.ErrNotOpen, Request{Text: "go"}, nil, session.ErrNotOpen},
		{"a choice", waiting, nil, Request{Choice: "1", Since: since}, nil, ErrNoTerminal},
		{"a free answer", waiting, nil, Request{Text: "go", Free: 3, Since: since}, nil, ErrNoTerminal},
		{"in a terminal", session.Original{Status: session.StatusIdle, TerminalID: "t1"}, nil, Request{Text: "go"}, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var typed, said []string
			s := service(&typed)
			s.Find = func(context.Context, string) (session.Original, error) { return tt.state, tt.find }
			s.Inbox = func(_ context.Context, id, text string) error {
				said = append(said, id+" "+text)
				return nil
			}
			err := s.Send(t.Context(), "abc", tt.req)
			if !errors.Is(err, tt.err) || !slices.Equal(said, tt.said) || (len(typed) > 0) != (tt.state.TerminalID != "") {
				t.Errorf("Send = %v, said %q, typed %q", err, said, typed)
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
			if strings.Trim(string(input), clearKey+forwardKey) != "" {
				typed <- id + string(input)
			}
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
	select {
	case late := <-typed:
		t.Errorf("typed %q after the failure was reported", late)
	case <-time.After(2 * pasteSettles):
	}
}

func TestASecondKeyForTheSameQuestionIsRefused(t *testing.T) {
	waiting := session.Original{Status: session.StatusWaiting, WaitingFor: session.WaitingForInput, StatusSince: since, TerminalID: "t1"}
	var typed []string
	s := service(&typed, waiting)
	req := Request{Choice: "1", Since: since}
	if err := s.Send(t.Context(), "abc", req); err != nil {
		t.Fatal(err)
	}
	if err := s.Send(t.Context(), "abc", req); !errors.Is(err, ErrAnswered) {
		t.Errorf("second key = %v", err)
	}
	if !slices.Equal(typed, []string{"1"}) {
		t.Errorf("typed %q", typed)
	}
}

func TestTheFieldIsClearedOfTheMessagesBefore(t *testing.T) {
	keys := 0
	status := session.StatusIdle
	s := &Service{
		Find: func(context.Context, string) (session.Original, error) {
			return session.Original{Status: status, TerminalID: "t1"}, nil
		},
		Type: func(_ string, input []byte) error {
			burst := strings.Count(string(input), clearKey)
			if burst > clearBurst {
				t.Errorf("%d keys at once", burst)
			}
			keys += burst
			return nil
		},
	}
	long := strings.Repeat("a\n", 200) + "b"
	for _, tt := range []struct {
		status session.Status
		text   string
		least  int
		most   int
	}{
		{session.StatusIdle, long, leastClear, leastClear},
		{session.StatusBusy, "also this", 400, 500},
		{session.StatusIdle, "go", 400, 500},
		{session.StatusIdle, strings.Repeat("a\n", 5000) + "b", leastClear, leastClear},
		{session.StatusIdle, "go", mostClear, mostClear},
		{session.StatusIdle, "go", leastClear, leastClear},
	} {
		keys, status = 0, tt.status
		if err := s.Send(t.Context(), "abc", Request{Text: tt.text}); err != nil {
			t.Fatal(err)
		}
		if keys < tt.least || keys > tt.most {
			t.Errorf("%d keys before %.10q, want %d to %d", keys, tt.text, tt.least, tt.most)
		}
	}
}

func TestAFreeAnswerSentAgainClearsTheOneBefore(t *testing.T) {
	keys, lookups := 0, 0
	s := &Service{
		Find: func(context.Context, string) (session.Original, error) {
			lookups++
			// The first answer is typed, then not entered: the question seems closed for a moment.
			if lookups == 3 {
				return session.Original{Status: session.StatusIdle, TerminalID: "t1"}, nil
			}
			return session.Original{Status: session.StatusWaiting, WaitingFor: session.WaitingForInput, StatusSince: since, TerminalID: "t1"}, nil
		},
		Type: func(_ string, input []byte) error {
			keys += strings.Count(string(input), clearKey)
			return nil
		},
	}
	answer := Request{Text: strings.Repeat("a\n", 200) + "b", Free: 3, Since: since}
	if err := s.Send(t.Context(), "abc", answer); !errors.Is(err, ErrTyped) {
		t.Fatalf("the first answer = %v", err)
	}
	time.Sleep(keySettles)
	keys = 0
	if err := s.Send(t.Context(), "abc", answer); err != nil || keys < 400 {
		t.Errorf("the second answer = %v after %d keys, want at least 400", err, keys)
	}
}
