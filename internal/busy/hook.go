package busy

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"
)

const inputLimit = 8 << 20

const (
	chooseYourself = "The user is busy and cannot answer. Do not take the recommended choice on trust: " +
		"say why it is recommended, check it in the application and its code, compare it to the others, then choose. " +
		"Write the choice, its reason and its proof in the project's handoff file, and go on."
	leaveForUser = "The user is busy: pushes, pull requests, merges, deletions and deployments wait for their return. " +
		"This command has not been run. Do not try another way: write it in the project's handoff file " +
		"among what waits for a yes, and go on with the local work."
	goOn = "The user is busy and cannot answer what you just asked. If it is a choice, check the options in the " +
		"application and its code, compare them, choose, and write the choice, its reason and its proof in the " +
		"project's handoff file. If it asks for a push, a pull request, a merge, a deletion or a deployment, that " +
		"waits for their return: write it there, and go on with the local work that is left. If you asked nothing and nothing is left, just stop. What the user asked not to do stays undone."
)

// Event is what Claude Code hands to a hook, as far as it is of use here: https://code.claude.com/docs/en/hooks
type Event struct {
	Name    string `json:"hook_event_name"`
	Tool    string `json:"tool_name"`
	Session string `json:"session_id"`
	Cwd     string `json:"cwd"`
	Input   struct {
		Command   string `json:"command"`
		Questions []struct {
			Text    string `json:"question"`
			Options []struct {
				Label string `json:"label"`
			} `json:"options"`
		} `json:"questions"`
	} `json:"tool_input"`
	Relaunched  bool   `json:"stop_hook_active"`
	LastMessage string `json:"last_assistant_message"`
}

func ReadEvent(input io.Reader) (Event, error) {
	var event Event
	if err := json.NewDecoder(io.LimitReader(input, inputLimit)).Decode(&event); err != nil {
		return Event{}, fmt.Errorf("read the hook event: %w", err)
	}
	return event, nil
}

// Handle gives what the hook prints while the user is busy, nil to let the session go its way, and keeps
// what it did for their return. An answer can come with an error: it stands even if its trace is lost.
func (k *Keeper) Handle(event Event, now time.Time) (answer any, err error) {
	record := func(kind Kind, detail string) error {
		return k.Record(Entry{At: now.UTC(), Kind: kind, Session: event.Session, Cwd: event.Cwd, Detail: detail})
	}
	switch {
	case event.Name == "PreToolUse" && event.Tool == "AskUserQuestion":
		return deny(chooseYourself), record(KindQuestion, event.questions())
	case event.Name == "PreToolUse" && reservedForUser(event.Input.Command, event.Tool == "PowerShell"):
		return deny(leaveForUser), record(KindHeld, event.Input.Command)
	case event.Name != "Stop":
		return nil, nil
	}
	if event.Relaunched {
		// The flag is also set when another hook sent the session on, so the journal has the last word.
		sent, err := k.sentOn(event.Session)
		if err != nil {
			return nil, err
		}
		if sent {
			return nil, record(KindOutcome, event.LastMessage)
		}
	}
	if !asks(event.LastMessage) {
		return nil, nil
	}
	// Without its trace, the next stop could not be told from this one and the session would never end.
	if err := record(KindRelaunch, event.LastMessage); err != nil {
		return nil, err
	}
	return map[string]string{"decision": "block", "reason": goOn}, nil
}

func (e Event) questions() string {
	var lines []string
	for _, question := range e.Input.Questions {
		lines = append(lines, question.Text)
		for _, option := range question.Options {
			lines = append(lines, "- "+option.Label)
		}
	}
	return strings.Join(lines, "\n")
}

func deny(reason string) any {
	return map[string]any{"hookSpecificOutput": map[string]string{
		"hookEventName":            "PreToolUse",
		"permissionDecision":       "deny",
		"permissionDecisionReason": reason,
	}}
}

var notProse = regexp.MustCompile("(?s)```.*?```|`[^`\n]*`|https?://\\S*[^\\s?.,;:!)*_\"'”’»\\]>]")

// asks looks at the whole message, since a recommendation often follows the question: one turn too many
// costs less than a session that waits until the user is back.
func asks(message string) bool {
	return strings.Contains(notProse.ReplaceAllString(message, ""), "?")
}
