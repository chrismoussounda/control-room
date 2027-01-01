package reply

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/chrismoussounda/control-room/internal/session"
)

const (
	closeAside   = "\x18x"
	pageUp       = "\x1b[5~"
	pageDown     = "\x1b[6~"
	longestAside = 2000
	mostPages    = 200
	pageSettles  = time.Second
	// Claude Code 2.1.358 cuts the answer at 71 letters in a box of 80.
	asideMargins = 9
	// In a lower terminal it draws something else than the box.
	asideCols, asideRows = 80, 40
)

var (
	ErrNoAside  = errors.New("this session has no side question open")
	asideEdge   = regexp.MustCompile(`^\s*╭─{10,}`)
	asideEnd    = regexp.MustCompile(`^\s*╰─{10,}`)
	asideRule   = regexp.MustCompile(`^─{10,}$`)
	asideScroll = regexp.MustCompile(`^(?:↑ (\d+) more)?(?: · )?(?:↓ (\d+) more)?$`)
)

type AsideState string

const (
	AsideAnswering AsideState = "answering"
	AsideDone      AsideState = "done"
	AsideStopped   AsideState = "stopped"
)

type Aside struct {
	State  AsideState `json:"state"`
	Answer string     `json:"answer"`
}

type asideBox struct {
	rows         []string
	above, below int
	width        int
	answering    bool
}

func asideOn(screen []string) (asideBox, bool) {
	top, end := -1, -1
	for i, line := range screen {
		switch {
		case asideEdge.MatchString(line):
			top, end = i, -1
		case top >= 0 && asideEnd.MatchString(line):
			end = i
		}
	}
	if top < 0 || end < 0 {
		return asideBox{}, false
	}
	var box asideBox
	for _, line := range screen[top+1 : end] {
		line = strings.TrimSpace(line)
		box.width = max(box.width, utf8.RuneCountInString(line)-asideMargins)
		line = strings.TrimRight(strings.TrimSuffix(strings.TrimPrefix(line, "│"), "│"), " ")
		if asideRule.MatchString(strings.TrimSpace(line)) {
			if last := len(box.rows) - 1; last >= 0 {
				if found := asideScroll.FindStringSubmatch(strings.TrimSpace(box.rows[last])); found != nil && found[0] != "" {
					box.above, _ = strconv.Atoi(found[1])
					box.below, _ = strconv.Atoi(found[2])
					box.rows = box.rows[:last]
				}
			}
			for _, row := range box.rows {
				box.answering = box.answering || strings.HasSuffix(row, "Answering…")
			}
			return box, true
		}
		box.rows = append(box.rows, line)
	}
	return asideBox{}, false
}

func (s *Service) Ask(ctx context.Context, sessionID, question string) error {
	question = strings.Join(strings.Fields(typed(question)), " ")
	if question == "" || len(question) > longestAside {
		return ErrInvalid
	}
	held, err := s.held(ctx, sessionID)
	if err != nil {
		return err
	}
	if err := s.Grow(held.TerminalID, asideCols, asideRows); err != nil {
		return err
	}
	return s.Send(ctx, sessionID, Request{Text: "/btw " + question})
}

func (s *Service) CloseAside(ctx context.Context, sessionID string) error {
	d, err := s.take(ctx, sessionID)
	if err != nil {
		return err
	}
	defer d.leave()
	held, err := s.held(ctx, sessionID)
	if err != nil {
		return err
	}
	return s.leaveAside(ctx, held)
}

// An open box takes what is typed for another side question.
func (s *Service) leaveAside(ctx context.Context, held session.Original) error {
	if s.Screen == nil {
		return nil
	}
	screen, err := s.Screen(held.TerminalID)
	if err != nil {
		return err
	}
	if _, open := asideOn(screen); !open {
		return nil
	}
	if err := s.Type(held.TerminalID, []byte(closeAside)); err != nil {
		return err
	}
	_, err = s.settles(ctx, held.TerminalID, func(screen []string) bool {
		_, open := asideOn(screen)
		return !open
	})
	return err
}

func (s *Service) Aside(ctx context.Context, sessionID string) (Aside, error) {
	ctx, cancel := context.WithTimeout(ctx, s.patience())
	defer cancel()
	d, err := s.take(ctx, sessionID)
	if err != nil {
		return Aside{}, err
	}
	defer d.leave()
	held, err := s.held(ctx, sessionID)
	if err != nil {
		return Aside{}, err
	}
	screen, err := s.Screen(held.TerminalID)
	if err != nil {
		return Aside{}, err
	}
	box, open := asideOn(screen)
	if !open {
		return Aside{}, ErrNoAside
	}
	if box.answering {
		return Aside{State: AsideAnswering}, nil
	}
	for page := 0; page < mostPages && box.above > 0; page++ {
		if box, err = s.turnPage(ctx, held.TerminalID, pageUp, box); err != nil {
			return Aside{}, err
		}
	}
	rows := slices.Clone(box.rows)
	for page := 0; page < mostPages && box.below > 0; page++ {
		if box, err = s.turnPage(ctx, held.TerminalID, pageDown, box); err != nil {
			return Aside{}, err
		}
		if box.above > len(rows) {
			return Aside{}, ErrNoAside
		}
		rows = append(rows[:box.above], box.rows...)
	}
	return read(rows, box.width), nil
}

func (s *Service) turnPage(ctx context.Context, terminalID, key string, from asideBox) (asideBox, error) {
	if err := s.Type(terminalID, []byte(key)); err != nil {
		return asideBox{}, err
	}
	screen, err := s.settles(ctx, terminalID, func(screen []string) bool {
		next, open := asideOn(screen)
		return !open || next.above != from.above
	})
	if err != nil {
		return asideBox{}, err
	}
	box, open := asideOn(screen)
	if !open {
		return asideBox{}, ErrNoAside
	}
	return box, nil
}

func (s *Service) settles(ctx context.Context, terminalID string, done func(screen []string) bool) ([]string, error) {
	for deadline := time.Now().Add(pageSettles); ; {
		screen, err := s.Screen(terminalID)
		if err != nil || done(screen) {
			return screen, err
		}
		if time.Now().After(deadline) {
			return nil, ErrStuck
		}
		select {
		case <-ctx.Done():
			return nil, ErrStuck
		case <-time.After(modeEvery):
		}
	}
}

// The question comes first, up to an empty line; the answer is cut to the width of the box.
func read(rows []string, width int) Aside {
	var lines []string
	begun := false
	for _, row := range rows {
		if !begun {
			begun = strings.TrimSpace(row) == ""
			continue
		}
		lines = append(lines, strings.TrimPrefix(strings.TrimPrefix(row, " ● "), "   "))
	}
	text := strings.TrimSpace(strings.Join(unwrapped(lines, width), "\n"))
	if text == "Stopped this answer." {
		return Aside{State: AsideStopped}
	}
	return Aside{State: AsideDone, Answer: text}
}

func unwrapped(lines []string, width int) []string {
	var whole []string
	before := ""
	for _, line := range lines {
		first, _, _ := strings.Cut(strings.TrimSpace(line), " ")
		last := len(whole) - 1
		cut := last >= 0 && strings.TrimSpace(whole[last]) != "" && utf8.RuneCountInString(before)+1+utf8.RuneCountInString(first) > width
		if cut && first != "" && !listed.MatchString(line) {
			whole[last] += " " + strings.TrimSpace(line)
		} else {
			whole = append(whole, line)
		}
		before = line
	}
	return whole
}

var listed = regexp.MustCompile(`^\s*([-*•]|\d+\.)\s`)
