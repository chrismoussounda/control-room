package rules

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/chrismoussounda/control-room/internal/approvals"
	"github.com/chrismoussounda/control-room/internal/busy"
	"github.com/chrismoussounda/control-room/internal/git"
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
		Commit: func(_ context.Context, _, ref string) (string, error) {
			if strings.HasPrefix(ref, "$") || ref == "refs/heads/v1" {
				return "", errors.New("no such commit")
			}
			return "commit-" + ref, nil
		},
		Branch:   func(context.Context, string) (string, error) { return "feat/now", nil },
		PullHead: func(_ context.Context, _, _, pull string) (Head, error) { return Head{"pull-" + pull, "main"}, nil },
		ByName:   func(context.Context, string) (bool, error) { return true, nil },
		Remote: func(_ context.Context, _, branch string) (git.Remote, error) {
			if branch == "feat/local" {
				return git.Remote{Main: "main"}, nil
			}
			return git.Remote{Main: "main", Commit: "origin-" + branch}, nil
		},
		HasYes: func(action approvals.Action, commit, branch, base string) (bool, error) {
			return slices.Contains([]string{
				"push commit-HEAD feat/now ", "push commit-feat/yes feat/yes ", "pr origin-feat/now feat/now main", "pr origin-feat/yes feat/yes main",
				"merge pull-7  main", "merge pull-https://github.com/me/app/pull/7  main",
			}, string(action)+" "+commit+" "+branch+" "+base), nil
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
		`cd "$(git rev-parse --show-toplevel)" && gh pr create`:                OnePull,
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

func TestWhatNeedsTheYesOfTheUser(t *testing.T) {
	book, folder := newBook(t, `{"rules":["user-yes"]}`)
	for command, missing := range map[string]bool{
		"git push -u origin feat/yes": false, "git push -qu origin HEAD": false, "git push origin feat/yes:refs/heads/feat/yes": false,
		"git push": true, "git push origin": true, "git push elsewhere feat/yes": true, "git push https://github.com/me/other feat/yes": true,
		"git push origin feat/other": true, "git push origin feat/yes feat/other": true, "git push -o ci.skip origin feat/other": true,
		"git push origin +feat/other": true, "git push origin feat/yes:main": true, "git push origin HEAD:main": true,
		"git push --all origin": true, "git push --mirror": true, "git push --tags": true, "git push --prune origin feat/yes": true,
		"git push origin --delete feat/yes": true, "git push -qd origin feat/yes": true, "git push origin :feat/yes": true,
		`B=feat/yes; git push origin "$B"`: true, "T='origin main'; git push $T": true, "git push origin $(cat b)": true, "git push origin `cat b`": true,
		"git -c push.default=upstream push origin feat/yes": true, "git config push.default upstream && git push origin feat/yes": true,
		"git push origin v1": true, "git push origin refs/tags/v1": true,
		`cd "$(git rev-parse --show-toplevel)" && git push origin feat/yes`: true, `cd "$HOME" && git status && git push origin main`: false,
		"git push --dry-run origin feat/other": false, "git push -n": false,
		"git commit -m x && git push origin HEAD": true, "git branch -f feat/yes x && git push origin feat/yes": true, "git fetch origin a:b; git push origin HEAD": true,
		"gh pr checkout 9 && git push origin HEAD": true, "gh pr checkout https://github.com/up/app/pull/9 && git push origin HEAD": true,
		"git status && git add . && git push origin HEAD": false, "cd / && git pull; cd '" + folder + "' && git push origin HEAD": false,
		"git commit -m x": false, "git stash push": false,
		"gh pr create --fill": false, "gh pr create --head me:feat/yes": false, "gh pr create --head feat/other": true, "gh pr create -Hfeat/other --fill": true,
		"gh pr create --head you:feat/yes": true, "gh pr create --head feat/local": true, `gh pr create --head "$(cat b)"`: true, `gh pr create --base "$B"`: true,
		"gh pr create -B main --fill": false, "gh pr create --base production --fill": true, "git push origin HEAD && gh pr create --fill": true,
		"cd / && gh pr create -R me/app --head feat/yes": true,
		"gh pr create -t 'x -H y' --fill":                false, "gh pr edit 8 --title x": false,
		"gh pr merge 7 --merge": false, "gh pr merge --squash 8": true, "gh pr merge --body 7 8": true, "gh pr merge -sb text 7": false, "gh pr merge -sb text 8": true,
		"gh pr merge --squash": true, `gh pr merge "$(cat next)" --squash`: true, "gh pr merge 7 --auto --squash": true,
		"gh pr merge 7 --squash --delete-branch && git push origin HEAD": true, "gh pr edit 7 --base production && gh pr merge 7": true,
		"git checkout main && git pull && gh pr merge 7": false, "git push origin HEAD && gh pr merge 7": true,
		"cd / && gh pr merge https://github.com/Me/App/pull/8": true, "gh pr merge https://github.com/me/app/pull/7": false, "gh pr view 8": false,
	} {
		verdict, err := book.Judge(t.Context(), event(folder, command))
		if err != nil {
			t.Fatal(err)
		}
		if got := len(verdict.Broken) > 0; got != missing {
			t.Errorf("%q: %v", command, verdict.Broken)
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
