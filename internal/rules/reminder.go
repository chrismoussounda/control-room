package rules

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"

	"github.com/chrismoussounda/control-room/internal/busy"
)

// Above 10,000 characters Claude Code shows a session only the start of the text: https://code.claude.com/docs/en/hooks
const reminderLimit = 10_000

const reminderIntro = "Rules of the user, kept on this machine. What the user asks in this session comes first, " +
	"then the rules of the project, then those for every project.\n\n"

// Remind gives a session the rules of its project, then those for every project.
func (b *Book) Remind(event busy.Event) (any, error) {
	if event.Name != "SessionStart" {
		return nil, nil
	}
	folder := filepath.Join(filepath.Dir(b.Path), "reminders")
	project, failedProject := readReminder(folder, b.Repository(event.Cwd))
	everywhere, failedEverywhere := readReminder(folder, "everywhere")
	failed := errors.Join(failedProject, failedEverywhere)
	var parts []string
	if project != "" {
		parts = append(parts, "# This project\n\n"+project)
	}
	if everywhere != "" {
		parts = append(parts, "# Every project\n\n"+everywhere)
	}
	if len(parts) == 0 {
		return nil, failed
	}
	text := reminderIntro + strings.Join(parts, "\n\n")
	if size := len(utf16.Encode([]rune(text))); size > reminderLimit {
		return nil, errors.Join(failed, fmt.Errorf("the reminder has %d characters, over the %d that Claude Code passes on: shorten it", size, reminderLimit))
	}
	return map[string]any{"hookSpecificOutput": map[string]string{
		"hookEventName": "SessionStart", "additionalContext": text,
	}}, failed
}

func readReminder(folder, name string) (string, error) {
	name = filepath.FromSlash(strings.ToLower(name))
	if name == "" {
		return "", nil
	}
	if !filepath.IsLocal(name) {
		return "", fmt.Errorf("no reminder can be called %q", name)
	}
	content, err := os.ReadFile(filepath.Join(folder, name+".md")) //nolint:gosec // the name was checked to stay in the folder
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read a reminder: %w", err)
	}
	return strings.TrimSpace(strings.TrimPrefix(string(content), "\ufeff")), nil
}
