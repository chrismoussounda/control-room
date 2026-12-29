// Package reply types what the user answers from the conversation into the terminal of its session.
package reply

import (
	"cmp"
	"context"
	"errors"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/chrismoussounda/control-room/internal/session"
)

var (
	ErrInvalid = errors.New("invalid reply")
	// ErrNoTerminal tells that the session was opened by hand: nothing can be typed into it.
	ErrNoTerminal = errors.New("this session does not run in a terminal of the agent")
	// ErrWaiting tells that a question is open: a text would answer it.
	ErrWaiting = errors.New("the session waits for the answer to a question")
	// ErrAnswered tells that the question the choice was meant for is no longer the one shown.
	ErrAnswered = errors.New("this question is no longer open")
	// ErrTyped tells that the text is in the terminal but was not entered: sent again, it would be there twice.
	ErrTyped = errors.New("the message is typed in the terminal but not sent")
	// ErrStuck tells that the terminal does not take its input.
	ErrStuck = errors.New("the terminal of this session does not respond")
)

// Claude Code takes an Enter that comes with a paste as part of the pasted text.
const pasteSettles = 300 * time.Millisecond

// Shorter than the time the hub waits for an answer.
const defaultPatience = 10 * time.Second

const enter = "\r"

var choices = map[string]string{"1": "1", "2": "2", "3": "3", "enter": enter}

type Service struct {
	Find func(ctx context.Context, sessionID string) (session.Original, error)
	Type func(terminalID string, input []byte) error

	// Patience is how long a reply may take; zero means the default.
	Patience time.Duration

	turns sync.Map
}

// Request is either a text or a choice.
type Request struct {
	Text   string `json:"text"`
	Choice string `json:"choice"`
	// Since is when the session began to wait on the question that the choice answers.
	Since time.Time `json:"since"`
}

func (s *Service) Send(ctx context.Context, sessionID string, req Request) error {
	text := typed(req.Text)
	choice, known := choices[req.Choice]
	if (text == "") == (req.Choice == "") || req.Choice != "" && !known {
		return ErrInvalid
	}
	// A client that hangs up must not leave its text typed and not sent.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cmp.Or(s.Patience, defaultPatience))
	defer cancel()
	held, _ := s.turns.LoadOrStore(sessionID, make(chan struct{}, 1))
	turn := held.(chan struct{})
	select {
	case turn <- struct{}{}:
	case <-ctx.Done():
		return ErrStuck
	}
	sent := make(chan error, 1)
	// A write blocks for as long as the program reads nothing: only this session then waits for it.
	go func() {
		defer func() { <-turn }()
		if req.Choice != "" {
			sent <- s.choose(ctx, sessionID, choice, req.Since)
			return
		}
		sent <- s.say(ctx, sessionID, text)
	}()
	select {
	case err := <-sent:
		return err
	case <-ctx.Done():
		return ErrStuck
	}
}

func (s *Service) choose(ctx context.Context, sessionID, choice string, since time.Time) error {
	held, err := s.held(ctx, sessionID)
	if err != nil {
		return err
	}
	if held.Status != session.StatusWaiting || held.WaitingFor != session.WaitingForInput || !held.StatusSince.Equal(since) {
		return ErrAnswered
	}
	return s.Type(held.TerminalID, []byte(choice))
}

func (s *Service) say(ctx context.Context, sessionID, text string) error {
	held, err := s.quiet(ctx, sessionID)
	if err != nil {
		return err
	}
	if err := s.Type(held.TerminalID, []byte("\x1b[200~"+text+"\x1b[201~")); err != nil {
		return err
	}
	time.Sleep(pasteSettles)
	if err := ctx.Err(); err != nil {
		return errors.Join(ErrTyped, err)
	}
	// An Enter would accept a question that opened meanwhile.
	if _, err = s.quiet(ctx, sessionID); err != nil {
		return errors.Join(ErrTyped, err)
	}
	if err := s.Type(held.TerminalID, []byte(enter)); err != nil {
		return errors.Join(ErrTyped, err)
	}
	return nil
}

func (s *Service) quiet(ctx context.Context, sessionID string) (session.Original, error) {
	held, err := s.held(ctx, sessionID)
	if err == nil && held.Status == session.StatusWaiting {
		err = ErrWaiting
	}
	return held, err
}

func (s *Service) held(ctx context.Context, sessionID string) (session.Original, error) {
	found, err := s.Find(ctx, sessionID)
	if err == nil && found.TerminalID == "" {
		err = ErrNoTerminal
	}
	return found, err
}

// typed drops the control characters: an escape sequence in the text could end the paste early and
// press keys.
func typed(text string) string {
	text = strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(text)
	text = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, text))
	// Claude Code takes an Enter right after a backslash as a new line.
	if strings.HasSuffix(text, `\`) {
		text += " "
	}
	return text
}
