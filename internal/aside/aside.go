package aside

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/chrismoussounda/control-room/internal/git"
	"github.com/chrismoussounda/control-room/internal/proc"
	"github.com/chrismoussounda/control-room/internal/session"
	"github.com/chrismoussounda/control-room/internal/terminal"
)

const (
	longest     = 2000
	answerLimit = 3 * time.Minute
	remembered  = 10
)

var (
	ErrInvalid  = errors.New("a side question is one short text")
	ErrStillOne = errors.New("the side question before this one is not answered yet")
)

type State string

const (
	Answering State = "answering"
	Done      State = "done"
	Failed    State = "failed"
)

type Exchange struct {
	ID       string `json:"id"`
	Question string `json:"question"`
	State    State  `json:"state"`
	Answer   string `json:"answer"`
}

// Book asks a copy of the conversation: the session itself never knows.
type Book struct {
	Source func(ctx context.Context, sessionID string) (session.Resumable, error)
	Spec   func(req terminal.Request) (terminal.Spec, error)
	Run    func(ctx context.Context, spec terminal.Spec, sessionID, prompt string) (string, error)

	mu   sync.Mutex
	held map[string][]Exchange
}

func (b *Book) Ask(ctx context.Context, sessionID, question string) (Exchange, error) {
	question = strings.TrimSpace(question)
	if question == "" || len(question) > longest {
		return Exchange{}, ErrInvalid
	}
	source, err := b.Source(ctx, sessionID)
	if err != nil {
		return Exchange{}, err
	}
	spec, err := b.Spec(terminal.Request{Kind: terminal.KindClaude, Profile: source.Profile, Cwd: source.Dir})
	if err != nil {
		return Exchange{}, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.held == nil {
		b.held = map[string][]Exchange{}
	}
	before := b.held[sessionID]
	if last := len(before) - 1; last >= 0 && before[last].State == Answering {
		return Exchange{}, ErrStillOne
	}
	before = before[max(0, len(before)-remembered):]
	asked := Exchange{ID: rand.Text(), Question: question, State: Answering}
	b.held[sessionID] = append(slices.Clone(before), asked)
	running, stop := context.WithTimeout(context.WithoutCancel(ctx), answerLimit)
	go func() {
		defer stop()
		answer, err := b.Run(running, spec, sessionID, promptFor(before, question))
		end := asked
		if end.State, end.Answer = Done, answer; err != nil {
			slog.Warn("answer a side question", "error", err)
			end.State, end.Answer = Failed, ""
		}
		b.mu.Lock()
		defer b.mu.Unlock()
		held := b.held[sessionID]
		held[len(held)-1] = end
	}()
	return asked, nil
}

func (b *Book) All(sessionID string) []Exchange {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]Exchange{}, b.held[sessionID]...)
}

func promptFor(before []Exchange, question string) string {
	var text strings.Builder
	text.WriteString("This is a side question of the user, apart from the work under way. Answer it alone, in a few sentences, in the language of the question, from everything said and read in this conversation: you cannot use any tool here. Do not go on with the work, and leave aside any notice about the context or a handoff.\n\n")
	for _, one := range before {
		if one.State == Done {
			fmt.Fprintf(&text, "Side question before: %s\nYour answer: %s\n\n", one.Question, one.Answer)
		}
	}
	text.WriteString("Side question: " + question)
	return text.String()
}

// Marker tells the hooks of Régie that they run for a copy, which is not at work.
const Marker = "REGIE_ASIDE"

// The tools stay in the list, so that the copy is read from the cache of the session, and the hook refuses each of them.
func withoutTools(refusal string) ([]byte, error) {
	hook := map[string]any{"matcher": "*", "hooks": []map[string]string{{"type": "command", "command": refusal}}}
	return json.Marshal(map[string]any{"disableAllHooks": false, "hooks": map[string]any{"PreToolUse": []any{hook}}})
}

// Refusal is what the refusal hook prints.
func Refusal() map[string]any {
	return map[string]any{"hookSpecificOutput": map[string]string{
		"hookEventName": "PreToolUse", "permissionDecision": "deny",
		"permissionDecisionReason": "No tool can be used for a side question. Answer from the conversation.",
	}}
}

// Claude runs a copy; refusal is the command that prints Refusal.
type Claude struct{ Refusal []string }

func (c Claude) Run(ctx context.Context, spec terminal.Spec, sessionID, prompt string) (string, error) {
	command, err := exec.LookPath(spec.Command)
	if err != nil {
		return "", err
	}
	folder, err := os.MkdirTemp("", "regie-aside-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(folder) //nolint:errcheck // a folder of our own
	// Claude Code lets a tool run when its hook cannot start.
	if err := c.refuses(ctx); err != nil {
		return "", err
	}
	rules, err := withoutTools(strings.Join(quoted(c.Refusal), " "))
	if err != nil {
		return "", err
	}
	// A file, as claude.cmd would spoil the quotes.
	settings := filepath.Join(folder, "settings.json")
	if err := os.WriteFile(settings, rules, 0o600); err != nil {
		return "", err
	}
	//nolint:gosec // the command of the launcher, and the id of a session that is open
	cmd := exec.CommandContext(ctx, command, "-p", "--resume", sessionID, "--fork-session", "--no-session-persistence",
		"--max-turns", "6", "--permission-mode", "default", "--output-format", "json", "--settings", settings)
	git.WithoutWindow(cmd)
	cmd.Dir, cmd.Env, cmd.Stdin = spec.Dir, append(slices.Clone(spec.Env), Marker+"=1"), strings.NewReader(prompt)
	proc.EndTree(cmd)
	cmd.WaitDelay = time.Second
	var output, problem bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &problem
	failed := cmd.Run()
	answer, err := read(output.Bytes())
	if err != nil {
		return "", errors.Join(err, failed, errors.New(strings.TrimSpace(problem.String())))
	}
	return answer, nil
}

func (c Claude) refuses(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, c.Refusal[0], c.Refusal[1:]...) //nolint:gosec // our own program
	git.WithoutWindow(cmd)
	cmd.Env, cmd.Stdin = append(os.Environ(), Marker+"=1"), strings.NewReader("{}")
	answer, err := cmd.Output()
	if err != nil || !bytes.Contains(answer, []byte(`"permissionDecision":"deny"`)) {
		return errors.Join(errors.New("nothing would keep a side question from using tools"), err)
	}
	return nil
}

func quoted(words []string) []string {
	quoted := make([]string, len(words))
	for i, word := range words {
		quoted[i] = fmt.Sprintf("%q", word)
	}
	return quoted
}

// Claude Code gives the result alone, or after every event when its settings ask for more.
func read(output []byte) (string, error) {
	type event struct {
		Type    string `json:"type"`
		IsError bool   `json:"is_error"`
		Result  string `json:"result"`
	}
	var events []event
	if json.Unmarshal(output, &events) != nil {
		var one event
		if err := json.Unmarshal(output, &one); err != nil {
			return "", fmt.Errorf("read the answer of Claude Code: %w", err)
		}
		events = []event{one}
	}
	for _, e := range events {
		if e.Type == "result" && !e.IsError && strings.TrimSpace(e.Result) != "" {
			return strings.TrimSpace(e.Result), nil
		}
	}
	return "", errors.New("no answer from Claude Code")
}
