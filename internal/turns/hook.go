package turns

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	eventLimit = 8 << 20
	whatLimit  = 80
	dropTries  = 3
)

// Event is what Claude Code hands to a hook, as far as it is of use here: https://code.claude.com/docs/en/hooks
type Event struct {
	Name  string `json:"hook_event_name"`
	Tool  string `json:"tool_name"`
	Call  string `json:"tool_use_id"`
	Cwd   string `json:"cwd"`
	Input struct {
		Command    string `json:"command"`
		Background bool   `json:"run_in_background"`
	} `json:"tool_input"`
	// Response has another shape for each tool, and is a text when the call failed.
	Response json.RawMessage `json:"tool_response"`
}

// goesOn tells whether the command still runs after its call: it was started in the background, or moved
// there later.
func (e Event) goesOn() bool {
	var response struct {
		Task string `json:"backgroundTaskId"`
	}
	if e.Name == "PostToolUseFailure" {
		return false
	}
	return e.Input.Background || json.Unmarshal(e.Response, &response) == nil && response.Task != ""
}

func (e Event) escape() rune {
	if e.Tool == "PowerShell" {
		return '`'
	}
	return '\\'
}

func ReadEvent(input io.Reader) (Event, error) {
	var event Event
	if err := json.NewDecoder(io.LimitReader(input, eventLimit)).Decode(&event); err != nil {
		return Event{}, fmt.Errorf("read the hook event: %w", err)
	}
	return event, nil
}

// Handle makes a heavy command wait before it starts, and gives its place back once it has ended. It never
// stops a command: past the limit, it goes. The message, if any, is for the user.
func (b *Book) Handle(ctx context.Context, event Event, waiting, session Process, limit time.Duration) (message string, err error) {
	switch event.Name {
	case "PreToolUse":
		return b.hold(ctx, event, waiting, session, limit)
	case "PostToolUse", "PostToolUseFailure":
		return "", b.changeIf(ctx, func(job Job) bool { return job.ID == event.Call }, event.goesOn())
	case "Stop", "UserPromptSubmit":
		// The end of a call is not told when the user refuses the command or stops it.
		return "", b.changeIf(ctx, func(job Job) bool { return job.Brief && !job.GoesOn && job.Process == session }, false)
	}
	return "", nil
}

// changeIf drops the jobs that are over, or marks them as going on. Most commands are light: the list is not
// locked for them.
func (b *Book) changeIf(ctx context.Context, over func(Job) bool, goesOn bool) error {
	jobs, err := b.Jobs()
	if err != nil || !slices.ContainsFunc(jobs, over) {
		return err
	}
	// Nothing else tells the end of the command, so a file that another program keeps is tried again.
	for range dropTries {
		if err = b.change(ctx, func(jobs []Job) []Job {
			if !goesOn {
				return slices.DeleteFunc(jobs, over)
			}
			for i := range jobs {
				jobs[i].GoesOn = jobs[i].GoesOn || over(jobs[i])
			}
			return jobs
		}); err == nil {
			return nil
		}
	}
	return err
}

func (b *Book) hold(ctx context.Context, event Event, waiting, session Process, limit time.Duration) (message string, err error) {
	memory, err := heavyMemory(event.Cwd, event.Input.Command, event.escape())
	if err != nil || memory == 0 {
		return "", err
	}
	job := Job{ID: event.Call, What: label(event), Memory: memory, Process: waiting, Session: session, Brief: true}
	reason := ""
	err = b.Wait(ctx, job, session, limit, func(why string) { reason = why })
	if errors.Is(err, ErrWaitedTooLong) {
		return fmt.Sprintf("%s started without room after %s: %s", job.What, limit, reason), b.Start(ctx, job, session, time.Now())
	}
	if errors.Is(err, ErrNeverFits) {
		return fmt.Sprintf("%s started all the same: %v", job.What, err), b.Start(ctx, job, session, time.Now())
	}
	return "", err
}

func label(event Event) string {
	return filepath.Base(event.Cwd) + ": " + Short(event.Input.Command)
}

// Short puts what a job is on one line.
func Short(what string) string {
	line := []rune(strings.Join(strings.Fields(what), " "))
	if len(line) > whatLimit {
		line = append(line[:whatLimit], '…')
	}
	return string(line)
}
