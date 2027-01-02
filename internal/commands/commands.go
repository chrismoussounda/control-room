package commands

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/chrismoussounda/control-room/internal/git"
	"github.com/chrismoussounda/control-room/internal/proc"
	"github.com/chrismoussounda/control-room/internal/session"
	"github.com/chrismoussounda/control-room/internal/terminal"
)

const (
	// Shorter than the patience of the hub.
	askLimit   = 12 * time.Second
	kept       = 10 * time.Minute
	longest    = 160
	answerSize = 4 << 20
	// Claude Code answers it without a request to the model.
	question = `{"type":"control_request","request_id":"commands","request":{"subtype":"initialize"}}` + "\n"
)

type Command struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Arguments   string `json:"arguments,omitempty"`
}

type Book struct {
	Sessions func(ctx context.Context) ([]session.Session, error)
	Spec     func(req terminal.Request) (terminal.Spec, error)
	Ask      func(ctx context.Context, spec terminal.Spec) (io.Reader, error)

	mu   sync.Mutex
	held map[string]*answer
}

type answer struct {
	mu   sync.Mutex
	at   time.Time
	list []Command
}

func (b *Book) Of(ctx context.Context, sessionID string) ([]Command, error) {
	sessions, err := b.Sessions(ctx)
	if err != nil {
		return nil, err
	}
	found, err := session.Named(sessions, sessionID)
	if err != nil {
		return nil, err
	}
	had := b.heldFor(found.Profile + "\n" + found.Cwd)
	// Several questions at once would each start a Claude Code.
	had.mu.Lock()
	defer had.mu.Unlock()
	if time.Since(had.at) < kept {
		return had.list, nil
	}
	spec, err := b.Spec(terminal.Request{Kind: terminal.KindClaude, Profile: found.Profile, Cwd: found.Cwd})
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, askLimit)
	defer cancel()
	output, err := b.Ask(ctx, spec)
	if err != nil {
		return nil, fmt.Errorf("ask Claude Code for its commands: %w", err)
	}
	list, err := read(output)
	if err != nil {
		return nil, err
	}
	had.at, had.list = time.Now(), list
	return list, nil
}

func (b *Book) heldFor(key string) *answer {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.held == nil {
		b.held = map[string]*answer{}
	}
	if b.held[key] == nil {
		b.held[key] = &answer{}
	}
	return b.held[key]
}

func read(output io.Reader) ([]Command, error) {
	lines := bufio.NewScanner(output)
	lines.Buffer(nil, answerSize)
	for lines.Scan() {
		var line struct {
			Type     string `json:"type"`
			Response struct {
				Response struct {
					Commands []struct{ Name, Description, ArgumentHint string } `json:"commands"`
				} `json:"response"`
			} `json:"response"`
		}
		if json.Unmarshal(lines.Bytes(), &line) != nil || line.Type != "control_response" {
			continue
		}
		list := []Command{}
		for _, c := range line.Response.Response.Commands {
			// Claude Code's own, not meant to be typed.
			if strings.HasPrefix(c.Name, "__") {
				continue
			}
			list = append(list, Command{Name: c.Name, Description: short(c.Description), Arguments: c.ArgumentHint})
		}
		return list, nil
	}
	return nil, errors.Join(errors.New("no list of commands in the answer of Claude Code"), lines.Err())
}

func short(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if letters := []rune(text); len(letters) > longest {
		return strings.TrimSpace(string(letters[:longest-1])) + "…"
	}
	return text
}

func AskClaude(ctx context.Context, spec terminal.Spec) (io.Reader, error) {
	command, err := exec.LookPath(spec.Command)
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, command, "-p", "--verbose", "--input-format", "stream-json", "--output-format", "stream-json", "--no-session-persistence") //nolint:gosec // the command of the launcher
	git.WithoutWindow(cmd)
	cmd.Dir, cmd.Env, cmd.Stdin = spec.Dir, spec.Env, strings.NewReader(question)
	var output strings.Builder
	cmd.Stdout = &output
	// What Claude Code started can outlive it and hold its output.
	proc.EndTree(cmd)
	cmd.WaitDelay = time.Second
	if err := cmd.Run(); err != nil && output.Len() == 0 {
		return nil, err
	}
	return strings.NewReader(output.String()), nil
}
