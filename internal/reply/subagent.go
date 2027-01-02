package reply

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/chrismoussounda/control-room/internal/session"
)

var (
	ErrNoSubagent = errors.New("no such subagent in this session")
	ErrNoPanel    = errors.New("the terminal of this session does not show this subagent: it may be too small")
	ErrAlike      = errors.New("another subagent at work has the same description, and the terminal does not tell them apart")
)

const (
	down         = "\x1b[B"
	up           = "\x1b[A"
	panelSettles = 1500 * time.Millisecond
	cutMark      = "…"
	mainRow      = 0
	noRow        = -1
)

const passOn = "Send the message below to your subagent %ID% with the SendMessage tool, word for word, " +
	"then go on with what you were doing.\n\n"

var (
	panelRow = regexp.MustCompile(`^\s*(❯)?\s*([●◯])\s+(.+)$`)
	// The row of a subagent that was stopped stays for a while.
	stoppedRow = regexp.MustCompile(`\bstopped · `)
	// A terminal too small for the panel can still have a subagent's view open.
	subagentField = regexp.MustCompile(`^\s*❯\s+Message @\S`)
	viewEdge      = regexp.MustCompile(`─{3,} (.+?) ─+\s*$`)
)

// The list that Claude Code draws under its input field while subagents work.
type panel struct {
	rows   []string
	viewed int
	cursor int
	edge   string
}

func panelOn(screen []string) (panel, bool) {
	p := panel{viewed: noRow, cursor: noRow}
	first := noRow
	for i, line := range slices.Backward(screen) {
		row := panelRow.FindStringSubmatch(line)
		if row == nil {
			if len(p.rows) > 0 || line != "" {
				break
			}
			continue
		}
		p.rows = append(p.rows, row[3])
		first = i
	}
	slices.Reverse(p.rows)
	if len(p.rows) < 2 || p.rows[mainRow] != "main" {
		return panel{}, false
	}
	for i := range p.rows {
		row := panelRow.FindStringSubmatch(screen[first+i])
		if row[1] != "" {
			p.cursor = i
		}
		if row[2] == "●" {
			p.viewed = i
		}
	}
	edges := 0
	for _, line := range slices.Backward(screen[:first]) {
		if !strings.Contains(line, "───") {
			continue
		}
		// The field has one edge below it and one above, which holds the title.
		if edges++; edges == 2 {
			if title := viewEdge.FindStringSubmatch(line); title != nil {
				p.edge = title[1]
			}
			break
		}
	}
	return p, p.viewed != noRow
}

// With the cursor on another row, the keys go to the panel and x stops a subagent.
func (p panel) typing() bool { return p.cursor == noRow || p.cursor == p.viewed }

type target struct {
	description string
	others      []string
}

func (p panel) shows(to target) bool {
	if p.viewed == mainRow || p.edge == "" || stoppedRow.MatchString(p.rows[p.viewed]) {
		return false
	}
	start, cut := strings.CutSuffix(p.edge, cutMark)
	if !cut {
		return p.edge == to.description
	}
	start = strings.TrimSpace(start)
	return strings.HasPrefix(to.description, start) &&
		!slices.ContainsFunc(to.others, func(other string) bool { return strings.HasPrefix(other, start) })
}

func (s *Service) toSubagent(ctx context.Context, d *desk, sessionID, subagentID, text string) error {
	known, err := s.Subagents(ctx, sessionID)
	if err != nil {
		return err
	}
	at := slices.IndexFunc(known, func(r session.SubagentReport) bool { return r.ID == subagentID })
	if at < 0 {
		return ErrNoSubagent
	}
	wanted := known[at]
	found, err := s.Find(ctx, sessionID)
	if err != nil && !errors.Is(err, session.ErrNotResumable) {
		return err
	}
	if found.TerminalID == "" || wanted.State != session.SubagentRunning || wanted.Description == "" {
		return s.passOn(ctx, d, found, sessionID, subagentID, text)
	}
	to := target{description: wanted.Description}
	for _, other := range known {
		if other.ID == wanted.ID || other.State != session.SubagentRunning {
			continue
		}
		if other.Description == wanted.Description {
			return ErrAlike
		}
		to.others = append(to.others, other.Description)
	}
	return s.sayTo(ctx, d, sessionID, to, text)
}

func (s *Service) passOn(ctx context.Context, d *desk, found session.Original, sessionID, subagentID, text string) error {
	text = strings.Replace(passOn, "%ID%", subagentID, 1) + text
	if found.TerminalID != "" {
		return s.say(ctx, d, sessionID, text)
	}
	if found.Status == session.StatusWaiting {
		return ErrWaiting
	}
	if s.Inbox == nil {
		return ErrNoTerminal
	}
	return s.Inbox(ctx, sessionID, text)
}

func (s *Service) sayTo(ctx context.Context, d *desk, sessionID string, to target, text string) (err error) {
	held, err := s.quiet(ctx, sessionID)
	if err != nil {
		return err
	}
	if err := s.leaveAside(ctx, held); err != nil {
		return err
	}
	// Told as a failure, a view that stays open would have the message sent twice. The next one leaves it first.
	defer func() { _, _ = s.leaveSubagent(ctx, held) }()
	if err := s.clearMain(ctx, held.TerminalID, d.owed); err != nil {
		return err
	}
	if err := s.view(ctx, held.TerminalID, to); err != nil {
		return err
	}
	if err := s.clear(ctx, held.TerminalID, 0); err != nil {
		return err
	}
	if err := s.stillViewed(ctx, sessionID, to); err != nil {
		return err
	}
	// The text stays in the field of the main chat when the subagent ends under it.
	d.owed += keysToClear(text)
	if err := s.Type(held.TerminalID, []byte("\x1b[200~"+text+"\x1b[201~")); err != nil {
		return err
	}
	time.Sleep(pasteSettles)
	if err := s.stillViewed(ctx, sessionID, to); err != nil {
		return errors.Join(ErrTyped, err)
	}
	if err := s.Type(held.TerminalID, []byte(enter)); err != nil {
		return errors.Join(ErrTyped, err)
	}
	time.Sleep(pasteSettles)
	return nil
}

func (s *Service) stillViewed(ctx context.Context, sessionID string, to target) error {
	held, err := s.quiet(ctx, sessionID)
	if err != nil {
		return err
	}
	screen, err := s.Screen(held.TerminalID)
	if err != nil {
		return err
	}
	if p, shown := panelOn(screen); !shown || !p.shows(to) || !p.typing() {
		return ErrNoPanel
	}
	return ctx.Err()
}

func (s *Service) clearMain(ctx context.Context, terminalID string, owed int) error {
	screen, err := s.Screen(terminalID)
	if err != nil {
		return err
	}
	if p, shown := panelOn(screen); !shown || p.viewed != mainRow || !p.typing() {
		return nil
	}
	return s.clear(ctx, terminalID, owed)
}

func (s *Service) view(ctx context.Context, terminalID string, to target) error {
	screen, err := s.Screen(terminalID)
	if err != nil {
		return err
	}
	p, shown := panelOn(screen)
	if !shown {
		return ErrNoPanel
	}
	rows := p.candidates(to.description)
	if p.shows(to) {
		rows = []int{p.viewed}
	}
	for _, row := range rows {
		p, err := s.open(ctx, terminalID, row)
		if err != nil {
			return err
		}
		if p.shows(to) {
			return nil
		}
	}
	return ErrNoPanel
}

// A row shows the description until its subagent has something newer to tell.
func (p panel) candidates(description string) []int {
	var likely, others []int
	for i, row := range p.rows {
		switch {
		case i == mainRow || stoppedRow.MatchString(row):
		case strings.Contains(row, description):
			likely = append(likely, i)
		default:
			others = append(others, i)
		}
	}
	return append(likely, others...)
}

// In a subagent's view Escape stops it, and in the field Up recalls the last prompt: only Down enters
// the panel, and Enter is pressed on a row that was just read.
func (s *Service) open(ctx context.Context, terminalID string, row int) (panel, error) {
	p, err := s.panelWhen(ctx, terminalID, func(panel) bool { return true })
	if err != nil {
		return panel{}, err
	}
	// An Enter would send what is in the field.
	if p.viewed == row && p.typing() {
		return p, nil
	}
	// In a draft of several lines, the arrows move from line to line.
	if p.typing() {
		if err := s.clear(ctx, terminalID, 0); err != nil {
			return panel{}, err
		}
	}
	for p.cursor != row {
		if row >= len(p.rows) {
			return panel{}, ErrNoPanel
		}
		key, was := down, p.cursor
		if was > row {
			key = up
		}
		if err := s.Type(terminalID, []byte(key)); err != nil {
			return panel{}, err
		}
		if p, err = s.panelWhen(ctx, terminalID, func(p panel) bool { return p.cursor != was }); err != nil {
			return panel{}, err
		}
		if p.cursor == noRow {
			return panel{}, ErrStuck
		}
	}
	if p.viewed != row {
		if err := s.Type(terminalID, []byte(enter)); err != nil {
			return panel{}, err
		}
	}
	return s.panelWhen(ctx, terminalID, func(p panel) bool {
		return p.typing() && p.viewed == row && (row == mainRow || p.edge != "")
	})
}

func (s *Service) panelWhen(ctx context.Context, terminalID string, ready func(panel) bool) (panel, error) {
	for deadline := time.Now().Add(panelSettles); ; {
		screen, err := s.Screen(terminalID)
		if err != nil {
			return panel{}, err
		}
		p, shown := panelOn(screen)
		if shown && ready(p) {
			return p, nil
		}
		if time.Now().After(deadline) {
			if !shown {
				return panel{}, ErrNoPanel
			}
			return panel{}, ErrStuck
		}
		select {
		case <-ctx.Done():
			return panel{}, ErrStuck
		case <-time.After(modeEvery):
		}
	}
}

// What is typed for the main chat would go to the subagent whose view is open, or press a key of the panel.
func (s *Service) leaveSubagent(ctx context.Context, held session.Original) (moved bool, err error) {
	if s.Screen == nil {
		return false, nil
	}
	screen, err := s.Screen(held.TerminalID)
	if err != nil {
		return false, err
	}
	p, shown := panelOn(screen)
	if !shown && slices.ContainsFunc(screen, subagentField.MatchString) {
		return false, ErrNoPanel
	}
	if !shown || p.viewed == mainRow && p.typing() {
		return false, nil
	}
	_, err = s.open(ctx, held.TerminalID, mainRow)
	// The panel goes with the view of the last subagent, once none is at work.
	if errors.Is(err, ErrNoPanel) {
		if screen, err = s.Screen(held.TerminalID); err == nil && slices.ContainsFunc(screen, subagentField.MatchString) {
			err = ErrNoPanel
		}
	}
	return true, err
}
