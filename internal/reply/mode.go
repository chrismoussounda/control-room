package reply

import (
	"context"
	"regexp"
	"slices"
	"time"
)

// Mode is how Claude Code asks for permissions; empty when its screen does not show it.
type Mode string

const (
	modeKey     = "\x1b[Z" // Shift+Tab
	modeRows    = 6
	modeSettles = 2 * time.Second
	modeEvery   = 50 * time.Millisecond
)

// Claude Code writes a new mode in the transcript with the next message only.
var modeLine = regexp.MustCompile(`(manual mode|accept edits|plan mode|auto mode|bypass permissions) on\b`)

var modes = map[string]Mode{
	"manual mode": "manual", "accept edits": "edits", "plan mode": "plan", "auto mode": "auto", "bypass permissions": "bypass",
}

func modeOn(screen []string) Mode {
	read := 0
	for _, line := range slices.Backward(screen) {
		if line == "" {
			continue
		}
		if found := modeLine.FindStringSubmatch(line); found != nil {
			return modes[found[1]]
		}
		if read++; read == modeRows {
			break
		}
	}
	return ""
}

func (s *Service) Mode(ctx context.Context, sessionID string) (Mode, error) {
	held, err := s.held(ctx, sessionID)
	if err != nil {
		return "", err
	}
	screen, err := s.Screen(held.TerminalID)
	return modeOn(screen), err
}

// NextMode moves the session on to its next mode, and tells which.
func (s *Service) NextMode(ctx context.Context, sessionID string) (Mode, error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.patience())
	defer cancel()
	d, err := s.take(ctx, sessionID)
	if err != nil {
		return "", err
	}
	type outcome struct {
		mode Mode
		err  error
	}
	moved := make(chan outcome, 1)
	go func() {
		defer d.leave()
		mode, err := s.nextMode(ctx, sessionID)
		moved <- outcome{mode, err}
	}()
	select {
	case end := <-moved:
		return end.mode, end.err
	case <-ctx.Done():
		return "", ErrStuck
	}
}

func (s *Service) nextMode(ctx context.Context, sessionID string) (Mode, error) {
	// On a question the same key can accept it.
	held, err := s.quiet(ctx, sessionID)
	if err != nil {
		return "", err
	}
	before, err := s.Screen(held.TerminalID)
	if err != nil {
		return "", err
	}
	was := modeOn(before)
	if was == "" {
		return "", ErrNoMode
	}
	if err := s.Type(held.TerminalID, []byte(modeKey)); err != nil {
		return "", err
	}
	for deadline := time.Now().Add(modeSettles); time.Now().Before(deadline) && ctx.Err() == nil; {
		time.Sleep(modeEvery)
		screen, err := s.Screen(held.TerminalID)
		if err != nil {
			return "", err
		}
		if mode := modeOn(screen); mode != "" && mode != was {
			return mode, nil
		}
	}
	return was, nil
}
