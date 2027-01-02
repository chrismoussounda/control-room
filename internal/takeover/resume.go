package takeover

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/chrismoussounda/control-room/internal/terminal"
)

// The page of a project shows the section titled "Open now".
const handOver = "This conversation is long, so it is only open again to hand its work over to a new session. Do not go on with the work. " +
	"Bring the handoff file of this project up to date, the one it already has or else HANDOFF.md at its top: " +
	"first a section titled \"Open now\" with what is left to do, in order, then what is done and what a new session must know. Then stop."

type ResumeRequest struct {
	Profile  string `json:"profile"`
	HandOver bool   `json:"handOver"`
	Cols     int    `json:"cols"`
	Rows     int    `json:"rows"`
}

func (s *Service) Resume(ctx context.Context, folder, sessionID string, req ResumeRequest) (info terminal.Info, started bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Claude Code takes a few seconds to list a session it has resumed, and can go on to another one with /clear.
	if held, err := s.Terminals.Get(s.resumed[sessionID]); err == nil && !held.Info().Exited {
		listed, err := s.ListedIn(ctx, held.Info().ID)
		if err != nil {
			return terminal.Info{}, false, err
		}
		recent := time.Since(held.Info().StartedAt) < cmp.Or(s.Settling, settling)
		if recent || len(listed) == 0 || slices.Contains(listed, sessionID) {
			return held.Info(), false, nil
		}
	}
	past, err := s.Past(ctx, folder, sessionID)
	if err != nil {
		return terminal.Info{}, false, err
	}
	if !slices.Contains(past.Profiles, req.Profile) {
		return terminal.Info{}, false, fmt.Errorf("%w: profile %q does not hold this conversation", terminal.ErrInvalidRequest, req.Profile)
	}
	prompt := ""
	if req.HandOver {
		prompt = handOver
	}
	spec, err := s.Launcher.Spec(terminal.Request{
		Kind: terminal.KindClaude, Profile: req.Profile, Cwd: past.Dir, Resume: sessionID, Prompt: prompt, Cols: req.Cols, Rows: req.Rows,
	})
	if err != nil {
		return terminal.Info{}, false, err
	}
	term, err := s.Terminals.Start(spec)
	if err != nil {
		return terminal.Info{}, false, err
	}
	s.keep(sessionID, term)
	return term.Info(), true, nil
}
