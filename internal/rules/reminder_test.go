package rules

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chrismoussounda/control-room/internal/busy"
)

func remind(t *testing.T, repository string, files map[string]string) (string, error) {
	t.Helper()
	folder := t.TempDir()
	for name, text := range files {
		path := filepath.Join(folder, "reminders", filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	book := &Book{Path: filepath.Join(folder, "rules.json"), Repository: func(string) string { return repository }}
	answer, failed := book.Remind(busy.Event{Name: "SessionStart", Cwd: folder})
	if answer == nil {
		return "", failed
	}
	content, err := json.Marshal(answer)
	if err != nil {
		t.Fatal(err)
	}
	var read struct {
		Output struct {
			Name string `json:"hookEventName"`
			Text string `json:"additionalContext"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal(content, &read); err != nil || read.Output.Name != "SessionStart" {
		t.Fatalf("answer %s: %v", content, err)
	}
	return read.Output.Text, failed
}

func TestASessionGetsTheRulesOfItsProjectFirst(t *testing.T) {
	files := map[string]string{"everywhere.md": "\ufeffShort answers.\n", "me/app.md": "No back arrow.", "me/other.md": "Never here."}
	text, err := remind(t, "Me/App", files)
	project, everywhere := strings.Index(text, "No back arrow."), strings.Index(text, "Short answers.")
	if err != nil || project < 0 || everywhere < project || strings.Contains(text, "Never here.") || strings.Contains(text, "\ufeff") {
		t.Errorf("text %q, error %v", text, err)
	}
	for _, repository := range []string{"", "me/unknown"} {
		text, err := remind(t, repository, files)
		if err != nil || !strings.Contains(text, "Short answers.") || strings.Contains(text, "This project") {
			t.Errorf("repository %q: text %q, error %v", repository, text, err)
		}
	}
}

func TestNothingToRemind(t *testing.T) {
	if text, err := remind(t, "me/app", nil); text != "" || err != nil {
		t.Errorf("text %q, error %v", text, err)
	}
	if text, err := remind(t, "me/app", map[string]string{"me/app.md": " \n"}); text != "" || err != nil {
		t.Errorf("empty file: text %q, error %v", text, err)
	}
}

func TestAReminderThatCannotBePassedOnIsReported(t *testing.T) {
	if text, err := remind(t, "me/app", map[string]string{"everywhere.md": strings.Repeat("é", reminderLimit)}); text != "" || err == nil {
		t.Errorf("too long: %d bytes, error %v", len(text), err)
	}
	if text, err := remind(t, "me/app", map[string]string{"everywhere.md": strings.Repeat("é", reminderLimit-500)}); text == "" || err != nil {
		t.Errorf("accents count once: %d bytes, error %v", len(text), err)
	}
	text, err := remind(t, "../../secret", map[string]string{"everywhere.md": "Short answers."})
	if err == nil || !strings.Contains(text, "Short answers.") {
		t.Errorf("outside the folder: text %q, error %v", text, err)
	}
}
