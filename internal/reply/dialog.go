package reply

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/chrismoussounda/control-room/internal/session"
)

var ErrNoDialog = errors.New("the screen of this session shows no dialog with choices")

type Dialog struct {
	Text    string    `json:"text"`
	Options []Option  `json:"options"`
	Since   time.Time `json:"since"`
}

type Option struct {
	Label string `json:"label"`
	About string `json:"about,omitempty"`
}

var (
	dialogEdge   = regexp.MustCompile(`^\s*─{20,}`)
	dialogOption = regexp.MustCompile(`^\s*(?:❯\s*)?(\d)\.\s+(.+)$`)
	columns      = regexp.MustCompile(`\s{2,}`)
)

func dialogOn(screen []string) (Dialog, bool) {
	top := -1
	for i, line := range screen {
		if dialogEdge.MatchString(line) {
			top = i
		}
	}
	if top < 0 {
		return Dialog{}, false
	}
	var d Dialog
	var text []string
	ended := false
	for _, line := range screen[top+1:] {
		found := dialogOption.FindStringSubmatch(line)
		switch {
		case found != nil:
			if found[1] != strconv.Itoa(len(d.Options)+1) {
				return Dialog{}, false
			}
			parts := columns.Split(strings.TrimSpace(found[2]), 2)
			d.Options = append(d.Options, Option{Label: parts[0], About: strings.Join(parts[1:], "")})
			ended = false
		case strings.TrimSpace(line) == "":
			ended = len(d.Options) > 0
		case len(d.Options) == 0:
			text = append(text, strings.TrimSpace(line))
		case !ended:
			last := &d.Options[len(d.Options)-1]
			last.About = strings.TrimSpace(last.About + " " + strings.TrimSpace(line))
		}
	}
	d.Text = strings.Join(text, "\n")
	return d, len(d.Options) > 0
}

func (s *Service) Dialog(ctx context.Context, sessionID string) (Dialog, error) {
	held, err := s.held(ctx, sessionID)
	if err != nil {
		return Dialog{}, err
	}
	return s.dialogOf(held)
}

func (s *Service) dialogOf(held session.Original) (Dialog, error) {
	if held.Status != session.StatusWaiting || held.WaitingFor != session.WaitingForDialog {
		return Dialog{}, ErrNoDialog
	}
	screen, err := s.Screen(held.TerminalID)
	if err != nil {
		return Dialog{}, err
	}
	d, shown := dialogOn(screen)
	if !shown {
		return Dialog{}, ErrNoDialog
	}
	d.Since = held.StatusSince
	return d, nil
}

func (s *Service) accepts(held session.Original, choice string) bool {
	if held.Status != session.StatusWaiting {
		return false
	}
	if held.WaitingFor == session.WaitingForInput {
		return true
	}
	d, err := s.dialogOf(held)
	number, notNumber := strconv.Atoi(choice)
	return err == nil && notNumber == nil && number >= 1 && number <= len(d.Options)
}
