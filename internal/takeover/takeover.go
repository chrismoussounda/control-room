// Package takeover moves a session opened by hand into a terminal of the agent.
package takeover

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/chrismoussounda/control-room/internal/session"
	"github.com/chrismoussounda/control-room/internal/terminal"
)

const endLimit = 5 * time.Second

// Claude Code resumes a session that was cut at rest, without a word about what it was doing.
const (
	goOn     = "This session was moved to another terminal, which cut what you were doing. Check whether the last step took effect, then go on from there."
	askAgain = "This session was moved to another terminal, which dropped the question or the permission you were waiting on. Ask it again now."
)

// ErrAtWork tells that taking over would cut what the session is doing, or the question it waits on.
var ErrAtWork = errors.New("the session is at work or waits for an answer")

type Service struct {
	Find     func(ctx context.Context, sessionID string) (session.Original, error)
	End      func(ctx context.Context, pid int, procStart string) error
	Launcher interface {
		Spec(req terminal.Request) (terminal.Spec, error)
	}
	Terminals *terminal.Manager

	mu sync.Mutex
}

type Request struct {
	// Confirmed says that the user accepts to cut what the session is doing.
	Confirmed bool `json:"confirmed"`
	Cols      int  `json:"cols"`
	Rows      int  `json:"rows"`
}

// Take returns the terminal the session runs in from now on; moved is false when it already ran there.
func (s *Service) Take(ctx context.Context, sessionID string, req Request) (info terminal.Info, moved bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	original, err := s.Find(ctx, sessionID)
	if err != nil {
		return terminal.Info{}, false, err
	}
	if original.TerminalID != "" {
		held, err := s.Terminals.Get(original.TerminalID)
		if err != nil {
			return terminal.Info{}, false, err
		}
		return held.Info(), false, nil
	}
	if !req.Confirmed && original.Status != session.StatusIdle {
		return terminal.Info{}, false, ErrAtWork
	}

	// Whatever can be refused is refused before the session is ended.
	spec, err := s.Launcher.Spec(terminal.Request{
		Kind: terminal.KindClaude, Profile: original.Profile, Cwd: original.ResumeDir,
		Resume: sessionID, Prompt: afterCut(original.Status), Cols: req.Cols, Rows: req.Rows,
	})
	if err != nil {
		return terminal.Info{}, false, err
	}
	started, err := s.Terminals.StartAfter(spec, func() error {
		// A client that hangs up must not leave the session ended and not started again.
		ending, cancel := context.WithTimeout(context.WithoutCancel(ctx), endLimit)
		defer cancel()
		return s.End(ending, original.PID, original.ProcStart)
	})
	if err != nil {
		return terminal.Info{}, false, err
	}
	return started.Info(), true, nil
}

func afterCut(status session.Status) string {
	switch status {
	case session.StatusBusy, session.StatusShell:
		return goOn
	case session.StatusWaiting:
		return askAgain
	default:
		return ""
	}
}
