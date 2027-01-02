package reply

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/chrismoussounda/control-room/internal/session"
)

// What Claude Code 2.1.358 does with the keys of its panel.
type terminalPanel struct {
	rows, titles []string
	viewed       int
	cursor       int
	small        bool
	// Nothing is at work: the panel is only there while a view is open.
	quiet   bool
	onPaste func(*terminalPanel)
	onSent  func(*terminalPanel)
	said    []string
	field   string
}

func (p *terminalPanel) screen(string) ([]string, error) {
	rule := strings.Repeat("─", 30)
	top := rule
	if p.viewed > 0 {
		top = rule + " " + p.titles[p.viewed] + " ─"
	}
	lines := []string{"● main", "● an answer", "", top, "❯ " + p.field, rule, "  ⏵⏵ auto mode on", ""}
	if p.viewed > 0 && p.field == "" {
		lines[4] = "❯ Message @general-purpose…"
	}
	if p.small || p.quiet && p.viewed == 0 {
		return lines, nil
	}
	for i, row := range p.rows {
		mark, dot := " ", "◯"
		if i == p.cursor {
			mark = "❯"
		}
		if i == p.viewed {
			dot = "●"
		}
		lines = append(lines, mark+" "+dot+" "+row)
	}
	return lines, nil
}

func (p *terminalPanel) press(_ string, input []byte) error {
	switch key := string(input); {
	case strings.Trim(key, clearKey) == "":
		p.field = strings.TrimPrefix(p.field, before(p.field))
	case strings.Trim(key, forwardKey) == "":
		p.field = before(p.field)
	case (key == down || key == up) && strings.Contains(p.field, "\n") && (p.cursor < 0 || p.cursor == p.viewed):
	case key == down && p.cursor < len(p.rows)-1:
		p.cursor++
	case key == up && p.cursor < 1:
		return errors.New("up leaves the panel")
	case key == up:
		p.cursor--
	case key == escape || p.cursor >= 0 && p.cursor != p.viewed && key != enter:
		return errors.New("a key that stops a subagent")
	case key == enter && p.cursor >= 0 && p.cursor != p.viewed:
		p.viewed = p.cursor
	case key == enter:
		p.said, p.field = append(p.said, p.titles[p.viewed]+": "+p.field), ""
		if p.onSent != nil {
			p.onSent(p)
		}
	case strings.HasPrefix(key, "\x1b[200~"):
		p.field = strings.TrimSuffix(strings.TrimPrefix(key, "\x1b[200~"), "\x1b[201~")
		if p.onPaste != nil {
			p.onPaste(p)
		}
	}
	return nil
}

// The cursor stands at the bar, if there is one.
func before(field string) string {
	start, _, _ := strings.Cut(field, "|")
	return start
}

func subagent(id, description string, state session.SubagentState) session.SubagentReport {
	return session.SubagentReport{Subagent: session.Subagent{ID: id, Description: description}, State: state}
}

func TestWritingToASubagent(t *testing.T) {
	running := session.SubagentRunning
	known := []session.SubagentReport{
		subagent("a1", "counts", running), subagent("a2", "reads the long list", running), subagent("a3", "over", session.SubagentFinished),
		subagent("a4", "twin", running), subagent("a5", "twin", running), subagent("a6", "counts", session.SubagentStopped),
		subagent("a7", "writes the long list", running), subagent("a8", "", running), subagent("a9", "writes the long page", running),
	}
	passed := strings.Replace(passOn, "%ID%", "a3", 1)
	tests := []struct {
		name  string
		to    string
		start terminalPanel
		want  string
		err   error
	}{
		{"on its row", "a1", terminalPanel{cursor: -1}, "counts: go", nil},
		{"on a row that tells something else", "a2", terminalPanel{cursor: -1}, "reads the long…: go", nil},
		{"with its view open", "a1", terminalPanel{cursor: -1, viewed: 2}, "counts: go", nil},
		{"with the cursor left below", "a1", terminalPanel{cursor: 3}, "counts: go", nil},
		{"with a draft of several lines in the field", "a1", terminalPanel{cursor: -1, field: "a\n|b"}, "counts: go", nil},
		{"with the view of a stopped one open", "a1", terminalPanel{cursor: 1, viewed: 1}, "counts: go", nil},
		{"in a terminal that shrinks once it is sent", "a1", terminalPanel{cursor: -1, onSent: func(p *terminalPanel) { p.small = true }}, "counts: go", nil},
		{"with a title cut where another one starts the same", "a7", terminalPanel{cursor: -1}, "", ErrNoPanel},
		{"without a description", "a8", terminalPanel{cursor: -1}, "main: " + strings.Replace(passOn, "%ID%", "a8", 1) + "go", nil},
		{"over", "a3", terminalPanel{cursor: -1, viewed: 2}, "main: " + passed + "go", nil},
		{"over, with its view open", "a3", terminalPanel{cursor: 2, viewed: 2, quiet: true}, "main: " + passed + "go", nil},
		{"over, in a terminal too small to leave a view", "a3", terminalPanel{cursor: -1, viewed: 2, small: true}, "", ErrNoPanel},
		{"with the same description as another", "a4", terminalPanel{cursor: -1}, "", ErrAlike},
		{"unknown", "a0", terminalPanel{cursor: -1}, "", ErrNoSubagent},
		{"in a terminal too small", "a1", terminalPanel{cursor: -1, small: true}, "", ErrNoPanel},
		{"that ends under the text", "a1", terminalPanel{cursor: -1, onPaste: func(p *terminalPanel) { p.viewed = 0 }}, "", ErrTyped},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := tt.start
			p.rows = []string{"main", "general-purpose  counts  stopped · 20s", "general-purpose  counts  10s", "Explore  Reading a file  12s", "Explore  Writing  9s"}
			p.titles = []string{"main", "counts", "counts", "reads the long…", "writes the long…"}
			s := &Service{
				Find: func(context.Context, string) (session.Original, error) {
					return session.Original{Status: session.StatusBusy, TerminalID: "t1"}, nil
				},
				Type: p.press, Screen: p.screen,
				Subagents: func(context.Context, string) ([]session.SubagentReport, error) { return known, nil },
			}
			err := s.Send(t.Context(), "abc", Request{Text: "go", Subagent: tt.to})
			if !errors.Is(err, tt.err) || strings.Join(p.said, "|") != tt.want {
				t.Errorf("Send = %v, said %q", err, p.said)
			}
			if err == nil && !p.small && (p.viewed != 0 || p.cursor > 0) {
				t.Errorf("left on row %d, cursor %d", p.viewed, p.cursor)
			}
		})
	}
}

func TestTheMainChatIsBackBeforeItsKeys(t *testing.T) {
	for _, req := range []Request{{Text: "go"}, {Choice: interrupt, Since: since}} {
		p := terminalPanel{rows: []string{"main", "general-purpose  counts  10s"}, titles: []string{"main", "counts"}, viewed: 1, cursor: -1}
		pressedOn := -1
		s := &Service{
			Find: func(context.Context, string) (session.Original, error) {
				return session.Original{Status: session.StatusBusy, StatusSince: since, TerminalID: "t1"}, nil
			},
			Type: func(id string, input []byte) error {
				if string(input) == escape {
					pressedOn = p.viewed
					return nil
				}
				return p.press(id, input)
			},
			Screen: p.screen,
		}
		if err := s.Send(t.Context(), "abc", req); err != nil {
			t.Fatal(err)
		}
		if req.Text != "" && strings.Join(p.said, "|") != "main: go" || req.Choice != "" && pressedOn != 0 {
			t.Errorf("%+v: said %q, pressed on %d", req, p.said, pressedOn)
		}
	}
}

func TestASubagentOfASessionWithoutATerminalIsReachedThroughIt(t *testing.T) {
	var said string
	s := &Service{
		Find: func(context.Context, string) (session.Original, error) {
			return session.Original{Status: session.StatusBusy}, session.ErrNotResumable
		},
		Inbox: func(_ context.Context, sessionID, text string) error {
			said = sessionID + ": " + text
			return nil
		},
		Subagents: func(context.Context, string) ([]session.SubagentReport, error) {
			return []session.SubagentReport{subagent("a1", "counts", session.SubagentRunning)}, nil
		},
	}
	if err := s.Send(t.Context(), "abc", Request{Text: "go", Subagent: "a1"}); err != nil {
		t.Fatal(err)
	}
	if want := "abc: " + strings.Replace(passOn, "%ID%", "a1", 1) + "go"; said != want {
		t.Errorf("said %q", said)
	}
}
