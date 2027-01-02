package rules

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chrismoussounda/control-room/internal/busy"
)

func newBook(t *testing.T, project string) (*Book, string) {
	t.Helper()
	folder := t.TempDir()
	path := filepath.Join(folder, "rules.json")
	if err := os.WriteFile(path, []byte(`{"projects":{"Me/App":`+project+`}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	return &Book{
		Path: path,
		Repository: func(at string) string {
			if at == folder || filepath.Dir(at) == folder {
				return "me/app"
			}
			return "other/app"
		},
		Pulls: func(context.Context, string, string) ([]Pull, error) { return []Pull{{7, "feat: first"}}, nil },
	}, folder
}

func event(folder, command string) busy.Event {
	e := busy.Event{Name: "PreToolUse", Tool: "Bash", Cwd: folder}
	e.Input.Command = command
	return e
}

const all = `{"rules":["one-open-pull-request","no-force-push","no-ai-trailer"],"block":true}`

func TestWhatBreaksARule(t *testing.T) {
	book, folder := newBook(t, all)
	if err := os.WriteFile(filepath.Join(folder, "body.md"), []byte("x\n🤖 Generated with [Claude Code](y)"), 0o600); err != nil {
		t.Fatal(err)
	}
	temporary, err := os.CreateTemp("", "regie-rules-*.md")
	if err != nil {
		t.Fatal(err)
	}
	signedFile := filepath.Base(temporary.Name())
	t.Cleanup(func() { _ = os.Remove(temporary.Name()) })
	if _, err := temporary.WriteString("Generated with [Claude Code](y)"); errors.Join(err, temporary.Close()) != nil {
		t.Fatal(err)
	}
	for command, want := range map[string]Rule{
		"gh pr create --fill":                                                  OnePull,
		`cd web && bash -c "gh pr create --fill"`:                              OnePull,
		"gh -R me/app pr create":                                               OnePull,
		"git push --force-with-lease":                                          NoForcePush,
		"git push -uf origin x":                                                NoForcePush,
		"git push origin +main":                                                NoForcePush,
		"git commit -m \"a\n\nCo-Authored-By: Claude <x@y>\"":                  NoTrailer,
		"gh pr edit 7 --body-file body.md":                                     NoTrailer,
		"gh pr new --fill":                                                     OnePull,
		"gh pr -R Me/App create --fill":                                        OnePull,
		"cd / && gh pr create --repo=me/app":                                   OnePull,
		"cd / && git -C '" + folder + "' push -f":                              NoForcePush,
		"cd \"" + folder + "\" && git push -f":                                 NoForcePush,
		"gh pr edit 7 --body-file /tmp/" + signedFile:                          NoTrailer,
		"gh pr edit 7 --body-file - <<'E'\nGenerated with [Claude Code](x)\nE": NoTrailer,
		"cd / && git push -f":                                                  "",
		"gh pr create -R other/app":                                            "",
		"git log | grep -i 'co-authored-by: claude'; git commit -m 'fix: x'":   "",
		"git push":                            "",
		"git push -u origin feat/force":       "",
		"git commit -m 'feat: x'":             "",
		"gh pr view 7":                        "",
		"echo 'gh pr create'":                 "",
		"gh pr edit 7 --title x":              "",
		"grep -rn 'Co-Authored-By: Claude' .": "",
	} {
		verdict, err := book.Judge(t.Context(), event(folder, command))
		if err != nil {
			t.Fatal(err)
		}
		got := Rule("")
		if len(verdict.Broken) > 0 {
			got = verdict.Broken[0].Rule
		}
		if got != want || len(verdict.Broken) > 1 {
			t.Errorf("%q: %v, want %q", command, verdict.Broken, want)
		}
	}
}

func TestOnlyTheProjectsOfTheListAreWatched(t *testing.T) {
	book, folder := newBook(t, all)
	if verdict, err := book.Judge(t.Context(), event(t.TempDir(), "git push -f")); err != nil || len(verdict.Broken) > 0 {
		t.Errorf("another project: %v, %v", verdict, err)
	}
	book.Path = filepath.Join(folder, "none.json")
	if verdict, err := book.Judge(t.Context(), event(folder, "git push -f")); err != nil || len(verdict.Broken) > 0 {
		t.Errorf("no list: %v, %v", verdict, err)
	}
	book, folder = newBook(t, `{"rules":["no-ai-trailer"]}`)
	book.Pulls = func(context.Context, string, string) ([]Pull, error) { return nil, errors.New("asked for nothing") }
	if verdict, err := book.Judge(t.Context(), event(folder, "gh pr create && git push -f")); err != nil || len(verdict.Broken) > 0 {
		t.Errorf("rules that are not on: %v, %v", verdict, err)
	}
}

func TestAMessageThatCannotBeReadIsReported(t *testing.T) {
	book, folder := newBook(t, all)
	if _, err := book.Judge(t.Context(), event(folder, "git commit -F none.md")); err == nil {
		t.Error("nothing was said")
	}
}

func TestAnswerWarnsThenBlocks(t *testing.T) {
	broken := []Broken{{NoForcePush, "why"}}
	for block, want := range map[bool]string{false: `"additionalContext"`, true: `"permissionDecision":"deny"`} {
		text, _ := json.Marshal(Verdict{Broken: broken, Block: block}.Answer())
		if !strings.Contains(string(text), want) || strings.Contains(string(text), "deny") != block {
			t.Errorf("block %v: %s", block, text)
		}
	}
	if (Verdict{Block: true}).Answer() != nil {
		t.Error("an answer to nothing")
	}
}
