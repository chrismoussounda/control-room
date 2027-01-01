package questions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/chrismoussounda/control-room/internal/sharedlist"
	"github.com/chrismoussounda/control-room/internal/turns"
)

const (
	inputLimit  = 4 << 20
	answerLimit = 4000
	lookEvery   = 300 * time.Millisecond
	startsBy    = 10 * time.Second
	movedLooks  = 4
	tool        = "AskUserQuestion"
	hookEvent   = "PermissionRequest"
)

var (
	ErrGone    = errors.New("this question no longer waits for an answer")
	ErrInvalid = errors.New("each question needs an answer")
)

type Option struct {
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
}

type Question struct {
	Question    string   `json:"question"`
	Header      string   `json:"header,omitempty"`
	Options     []Option `json:"options"`
	MultiSelect bool     `json:"multiSelect,omitempty"`
}

type Request struct {
	ID        string            `json:"id"`
	Session   string            `json:"session"`
	Questions []Question        `json:"questions"`
	AskedAt   time.Time         `json:"askedAt"`
	Answers   map[string]string `json:"answers,omitempty"`
	Process   turns.Process     `json:"process"`
}

type Book struct {
	file  sharedlist.File[Request]
	Alive func(pid int, procStart string) bool
	// Zero while the session does not wait for the user.
	Since func(ctx context.Context, session string) (time.Time, error)
}

func Beside(config string) *Book {
	return &Book{file: sharedlist.File[Request]{Path: config + ".questions"}}
}

func (b *Book) Of(session string) (Request, error) {
	list, err := b.file.Read()
	if err != nil {
		return Request{}, err
	}
	for _, request := range slices.Backward(b.current(list)) {
		if request.Session == session && request.Answers == nil {
			return request, nil
		}
	}
	return Request{}, ErrGone
}

func (b *Book) Answer(ctx context.Context, session, id string, answers map[string]string) error {
	outcome := ErrGone
	err := b.file.Change(ctx, func(list []Request) []Request {
		list = b.current(list)
		for i := range list {
			if list[i].ID != id || list[i].Session != session || list[i].Answers != nil {
				continue
			}
			if outcome = complete(list[i].Questions, answers); outcome == nil {
				list[i].Answers = answers
			}
		}
		return list
	})
	if err != nil {
		return err
	}
	return outcome
}

func complete(asked []Question, answers map[string]string) error {
	if len(answers) != len(asked) {
		return ErrInvalid
	}
	for _, question := range asked {
		if answer := answers[question.Question]; strings.TrimSpace(answer) == "" || len(answer) > answerLimit {
			return ErrInvalid
		}
	}
	return nil
}

// Hook waits beside the question shown in the terminal, and gives what answers it: the first of the two counts.
func (b *Book) Hook(ctx context.Context, event io.Reader, output io.Writer, id string, process turns.Process) error {
	var asked struct {
		Event   string          `json:"hook_event_name"`
		Tool    string          `json:"tool_name"`
		Session string          `json:"session_id"`
		Input   json.RawMessage `json:"tool_input"`
	}
	if err := json.NewDecoder(io.LimitReader(event, inputLimit)).Decode(&asked); err != nil {
		return fmt.Errorf("read the hook event: %w", err)
	}
	if asked.Event != hookEvent || asked.Tool != tool {
		return nil
	}
	// The session writes this input: nothing else in it may pass for the user's.
	var input struct {
		Questions []Question `json:"questions"`
	}
	whole := map[string]any{}
	if err := errors.Join(json.Unmarshal(asked.Input, &input), json.Unmarshal(asked.Input, &whole)); err != nil || len(input.Questions) == 0 {
		return errors.Join(errors.New("no question in the hook event"), err)
	}
	request := Request{ID: id, Session: asked.Session, Questions: input.Questions, AskedAt: time.Now().UTC(), Process: process}
	if err := b.file.Change(ctx, func(list []Request) []Request { return append(b.current(list), request) }); err != nil {
		return err
	}
	defer func() {
		_ = b.file.Change(context.WithoutCancel(ctx), func(list []Request) []Request {
			return slices.DeleteFunc(list, func(one Request) bool { return one.ID == id })
		})
	}()
	var waits time.Time
	moved := 0
	for {
		answers, err := b.answers(id)
		if err != nil {
			return err
		}
		if answers != nil {
			whole["answers"] = answers
			return json.NewEncoder(output).Encode(map[string]any{"hookSpecificOutput": map[string]any{
				"hookEventName": hookEvent, "decision": map[string]any{"behavior": "allow", "updatedInput": whole},
			}})
		}
		// Claude Code lets the hook run on after an answer in the terminal.
		if since, err := b.Since(ctx, request.Session); err == nil {
			if waits.IsZero() {
				waits = since
			}
			// Claude Code rewrites the file that tells it: one look can miss.
			if moved++; since.Equal(waits) {
				moved = 0
			}
			if moved >= movedLooks || waits.IsZero() && time.Since(request.AskedAt) > startsBy {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(lookEvery):
		}
	}
}

func (b *Book) answers(id string) (map[string]string, error) {
	list, err := b.file.Read()
	if err != nil {
		return nil, err
	}
	for _, request := range list {
		if request.ID == id {
			return request.Answers, nil
		}
	}
	return nil, ErrGone
}

func (b *Book) current(list []Request) []Request {
	return slices.DeleteFunc(list, func(request Request) bool { return !b.Alive(request.Process.PID, request.Process.Start) })
}
