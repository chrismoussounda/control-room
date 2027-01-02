package takeover

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/chrismoussounda/control-room/internal/session"
	"github.com/chrismoussounda/control-room/internal/terminal"
)

const (
	endLimit = 5 * time.Second
	settling = 30 * time.Second
)

// Claude Code resumes a session that was cut at rest, without a word about what it was doing.
const (
	goOn     = "This session was moved to another terminal, which cut what you were doing. Check whether the last step took effect, then go on from there."
	askAgain = "This session was moved to another terminal, which dropped the question or the permission you were waiting on. Ask it again now."
)

var ErrAtWork = errors.New("the session is at work or waits for an answer")

type Service struct {
	Find     func(ctx context.Context, sessionID string) (session.Original, error)
	End      func(ctx context.Context, pid int, procStart string) error
	Launcher interface {
		Spec(req terminal.Request) (terminal.Spec, error)
	}
	Terminals *terminal.Manager
	Past      func(ctx context.Context, folder, sessionID string) (session.Past, error)
	// The sessions that Claude Code lists in a terminal.
	ListedIn func(ctx context.Context, terminalID string) ([]string, error)

	// How long a terminal may list only the sessions of others, such as one that a hook starts.
	Settling time.Duration

	mu      sync.Mutex
	resumed map[string]string
}

type Request struct {
	Confirmed bool `json:"confirmed"`
	Cols      int  `json:"cols"`
	Rows      int  `json:"rows"`
}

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
	s.keep(sessionID, started)
	return started.Info(), true, nil
}

func (s *Service) keep(sessionID string, started *terminal.Terminal) {
	if s.resumed == nil {
		s.resumed = map[string]string{}
	}
	s.resumed[sessionID] = started.Info().ID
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
