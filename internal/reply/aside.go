package reply

import (
	"context"
	"regexp"
	"time"

	"github.com/chrismoussounda/control-room/internal/session"
)

const (
	closeAside  = "\x18x"
	asideLeaves = time.Second
)

var (
	asideEdge = regexp.MustCompile(`^\s*╭─{10,}`)
	asideRule = regexp.MustCompile(`^\s*│\s*─{10,}\s*│\s*$`)
	asideEnd  = regexp.MustCompile(`^\s*╰─{10,}`)
)

func asideOn(screen []string) bool {
	edge, rule, open := false, false, false
	for _, line := range screen {
		switch {
		case asideEdge.MatchString(line):
			edge, rule, open = true, false, false
		case edge && asideRule.MatchString(line):
			rule = true
		case edge && asideEnd.MatchString(line):
			edge, open = false, rule
		}
	}
	return open
}

// The box that /btw opens in the terminal takes what is typed for another side question.
func (s *Service) leaveAside(ctx context.Context, held session.Original) error {
	if s.Screen == nil {
		return nil
	}
	screen, err := s.Screen(held.TerminalID)
	if err != nil || !asideOn(screen) {
		return err
	}
	if err := s.Type(held.TerminalID, []byte(closeAside)); err != nil {
		return err
	}
	for deadline := time.Now().Add(asideLeaves); ; {
		screen, err := s.Screen(held.TerminalID)
		if err != nil || !asideOn(screen) {
			return err
		}
		if time.Now().After(deadline) {
			return ErrStuck
		}
		select {
		case <-ctx.Done():
			return ErrStuck
		case <-time.After(modeEvery):
		}
	}
}
