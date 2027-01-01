// Package reply types what the user answers from the conversation into the terminal of its session.
package reply

import (
	"cmp"
	"context"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/chrismoussounda/control-room/internal/session"
)

var (
	ErrInvalid = errors.New("invalid reply")
	// ErrNoTerminal tells that the session was opened by hand: nothing can be typed into it.
	ErrNoTerminal = errors.New("this session does not run in a terminal of the agent")
	// ErrWaiting tells that a question is open: a text would answer it.
	ErrWaiting = errors.New("the session waits for the answer to a question")
	// ErrStarting tells that Claude Code does not take a message yet.
	ErrStarting = errors.New("the session is still starting")
	// ErrNotAtWork tells that the work to interrupt is over.
	ErrNotAtWork = errors.New("this work is over")
	// ErrAnswered tells that the question the choice was meant for is no longer the one shown.
	ErrAnswered = errors.New("this question is no longer open")
	// ErrTyped tells that the text is in the terminal but was not entered: sent again, it would be there twice.
	ErrTyped = errors.New("the message is typed in the terminal but not sent")
	// ErrNoMode tells that something covers the line of the mode, a menu for one.
	ErrNoMode = errors.New("the session does not show its mode")
	// ErrStuck tells that the terminal does not take its input.
	ErrStuck = errors.New("the terminal of this session does not respond")
)

// Claude Code takes an Enter that comes with a paste as part of the pasted text.
const pasteSettles = 300 * time.Millisecond

// Shorter than the time the hub waits for an answer.
const defaultPatience = 10 * time.Second

const enter = "\r"

const (
	escape    = "\x1b"
	interrupt = "interrupt"
	now       = "now"
	// Ctrl+X Ctrl+S: Ctrl+Enter reaches a program in few terminals.
	sendNow = "\x18\x13"
)

var choices = map[string]string{"1": "1", "2": "2", "3": "3", "4": "4", "enter": enter, interrupt: escape, now: sendNow}

const (
	// Ctrl+U takes one line, then the line break before it.
	clearKey    = "\x15"
	keysPerLine = 2
	leastClear  = 100
	// Cleared well within the time a reply may take.
	mostClear    = 4000
	narrowScreen = 20
	// Claude Code drops a burst of a hundred, taking it for a paste.
	clearBurst = 20
	clearGap   = 20 * time.Millisecond
)

// Claude Code takes a moment to tell that a key has moved it on.
const keySettles = 2 * time.Second

type Service struct {
	Find func(ctx context.Context, sessionID string) (session.Original, error)
	Type func(terminalID string, input []byte) error
	// Screen gives the lines a terminal shows.
	Screen func(terminalID string) ([]string, error)

	// Patience is how long a reply may take; zero means the default.
	Patience time.Duration

	desks sync.Map
}

// desk is held by one reply at a time.
type desk struct {
	turn chan struct{}
	// owed is how many keys clear what was typed since the session was last at rest: an interrupt puts
	// back the messages that waited, too.
	owed int
	// The last key was pressed at pressedAt, on what the session had shown since pressedFor.
	pressedAt, pressedFor time.Time
}

// Request is a text, a choice, or a text for the free answer of a question.
type Request struct {
	Text   string `json:"text"`
	Choice string `json:"choice"`
	// Free is the number of the option of a question that takes a text of the user's own.
	Free int `json:"free"`
	// Since is when the session began to wait on the question that is answered, or the work that is interrupted.
	Since time.Time `json:"since"`
}

const (
	leastFree = 2
	mostFree  = 9
)

func (s *Service) Send(ctx context.Context, sessionID string, req Request) error {
	text := typed(req.Text)
	choice, known := choices[req.Choice]
	if (text == "") == (req.Choice == "") || req.Choice != "" && !known {
		return ErrInvalid
	}
	if req.Free != 0 && (text == "" || req.Free < leastFree || req.Free > mostFree) {
		return ErrInvalid
	}
	// A client that hangs up must not leave its text typed and not sent.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.patience())
	defer cancel()
	d, err := s.take(ctx, sessionID)
	if err != nil {
		return err
	}
	sent := make(chan error, 1)
	// A write blocks for as long as the program reads nothing: only this session then waits for it.
	go func() {
		defer d.leave()
		if req.Choice != "" {
			sent <- s.choose(ctx, d, sessionID, choice, req.Since)
			return
		}
		if req.Free != 0 {
			sent <- s.answer(ctx, d, sessionID, req.Free, text, req.Since)
			return
		}
		sent <- s.say(ctx, d, sessionID, text)
	}()
	select {
	case err := <-sent:
		return err
	case <-ctx.Done():
		return ErrStuck
	}
}

func (s *Service) patience() time.Duration { return cmp.Or(s.Patience, defaultPatience) }

func (s *Service) take(ctx context.Context, sessionID string) (*desk, error) {
	held, _ := s.desks.LoadOrStore(sessionID, &desk{turn: make(chan struct{}, 1)})
	d := held.(*desk)
	select {
	case d.turn <- struct{}{}:
		return d, nil
	case <-ctx.Done():
		return nil, ErrStuck
	}
}

func (d *desk) leave() { <-d.turn }

func (s *Service) choose(ctx context.Context, d *desk, sessionID, choice string, since time.Time) error {
	held, err := s.held(ctx, sessionID)
	if err != nil {
		return err
	}
	if choice == escape || choice == sendNow {
		// On a session at rest, Escape twice opens the rewind menu.
		if held.Status != session.StatusBusy || !held.StatusSince.Equal(since) {
			return ErrNotAtWork
		}
	} else if held.Status != session.StatusWaiting || held.WaitingFor != session.WaitingForInput || !held.StatusSince.Equal(since) {
		return ErrAnswered
	}
	if choice == sendNow {
		return s.Type(held.TerminalID, []byte(choice))
	}
	// A second key, from another page, would reach what comes after this one.
	if held.StatusSince.Equal(d.pressedFor) && time.Since(d.pressedAt) < keySettles {
		return ErrAnswered
	}
	if err := s.Type(held.TerminalID, []byte(choice)); err != nil {
		return err
	}
	d.pressedAt, d.pressedFor = time.Now(), held.StatusSince
	return nil
}

func (s *Service) answer(ctx context.Context, d *desk, sessionID string, free int, text string, since time.Time) error {
	if err := s.choose(ctx, d, sessionID, strconv.Itoa(free), since); err != nil {
		return err
	}
	held, err := s.stillAsked(ctx, sessionID, since)
	if err != nil {
		return err
	}
	// The field was already open if the user had begun in the terminal: it then holds the number too.
	if err := s.clear(ctx, held.TerminalID, d.owed); err != nil {
		return err
	}
	d.owed += keysToClear(text)
	if err := s.Type(held.TerminalID, []byte("\x1b[200~"+text+"\x1b[201~")); err != nil {
		return err
	}
	if _, err := s.stillAsked(ctx, sessionID, since); err != nil {
		return errors.Join(ErrTyped, err)
	}
	if err := s.Type(held.TerminalID, []byte(enter)); err != nil {
		return errors.Join(ErrTyped, err)
	}
	return nil
}

// stillAsked lets what was typed settle, then finds the session on the same question.
func (s *Service) stillAsked(ctx context.Context, sessionID string, since time.Time) (session.Original, error) {
	time.Sleep(pasteSettles)
	if err := ctx.Err(); err != nil {
		return session.Original{}, err
	}
	held, err := s.held(ctx, sessionID)
	if err == nil && (held.Status != session.StatusWaiting || !held.StatusSince.Equal(since)) {
		err = ErrAnswered
	}
	return held, err
}

func (s *Service) say(ctx context.Context, d *desk, sessionID, text string) error {
	held, err := s.quiet(ctx, sessionID)
	if err != nil {
		return err
	}
	if err := s.clear(ctx, held.TerminalID, d.owed); err != nil {
		return err
	}
	// A question that opened during a long clear would take the text for its answer.
	if _, err := s.quiet(ctx, sessionID); err != nil {
		return err
	}
	if held.Status == session.StatusIdle {
		d.owed = 0
	}
	d.owed += keysToClear(text)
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

func keysToClear(text string) int {
	return (strings.Count(text, "\n") + utf8.RuneCountInString(text)/narrowScreen + 1) * keysPerLine
}

// clear empties the field, where an early interrupt puts the message before back.
func (s *Service) clear(ctx context.Context, terminalID string, owed int) error {
	for left := min(max(leastClear, owed), mostClear); left > 0; left -= clearBurst {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := s.Type(terminalID, []byte(strings.Repeat(clearKey, clearBurst))); err != nil {
			return err
		}
		time.Sleep(clearGap)
	}
	return nil
}

func (s *Service) quiet(ctx context.Context, sessionID string) (session.Original, error) {
	held, err := s.held(ctx, sessionID)
	if err == nil && held.Status == session.StatusWaiting {
		err = ErrWaiting
	}
	if err == nil && held.Status == "" {
		err = ErrStarting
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
