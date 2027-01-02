package takeover

import (
	"context"
	"fmt"
	"slices"

	"github.com/chrismoussounda/control-room/internal/terminal"
)

type ResumeRequest struct {
	Profile string `json:"profile"`
	Cols    int    `json:"cols"`
	Rows    int    `json:"rows"`
}

func (s *Service) Resume(ctx context.Context, folder, sessionID string, req ResumeRequest) (info terminal.Info, started bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Claude Code takes a few seconds to list a session it has resumed.
	if held, err := s.Terminals.Get(s.resumed[sessionID]); err == nil && !held.Info().Exited {
		return held.Info(), false, nil
	}
	past, err := s.Past(ctx, folder, sessionID)
	if err != nil {
		return terminal.Info{}, false, err
	}
	if !slices.Contains(past.Profiles, req.Profile) {
		return terminal.Info{}, false, fmt.Errorf("%w: profile %q does not hold this conversation", terminal.ErrInvalidRequest, req.Profile)
	}
	spec, err := s.Launcher.Spec(terminal.Request{
		Kind: terminal.KindClaude, Profile: req.Profile, Cwd: past.Dir, Resume: sessionID, Cols: req.Cols, Rows: req.Rows,
	})
	if err != nil {
		return terminal.Info{}, false, err
	}
	term, err := s.Terminals.Start(spec)
	if err != nil {
		return terminal.Info{}, false, err
	}
	if s.resumed == nil {
		s.resumed = map[string]string{}
	}
	s.resumed[sessionID] = term.Info().ID
	return term.Info(), true, nil
}
