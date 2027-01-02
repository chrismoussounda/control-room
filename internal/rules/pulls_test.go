package rules

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestTheTextOfAPullRequest(t *testing.T) {
	book, folder := newBook(t, `{"rules":["pull-request-text"],"headings":["### SUMMARY","### TESTS"]}`)
	for name, text := range map[string]string{
		"marked.md": "\ufeff### SUMMARY\n### TESTS", "good.md": "### SUMMARY\r\n\r\nx\r\n\r\n### TESTS\r\n", "short.md": "### SUMMARY\n\nsee ### TESTS",
		"left.md": "### SUMMARY\n### TESTS\n@@RESULTS@@",
	} {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for command, wrong := range map[string]bool{
		"gh pr create -t x --body-file good.md": false, "gh pr new -Fgood.md": false, "gh pr create -F marked.md": false, "gh pr create --body '### SUMMARY\nx $(date)\n### TESTS'": false, `gh pr create --body "$BODY"`: true, "gh pr create --body '### SUMMARY\n### TESTS'": false,
		"gh pr create --body-file short.md": true, "gh pr create --body-file left.md": true, "gh pr create --body-file none.md": true,
		"gh pr create --fill": true, "gh pr create --body x": true, "gh pr create --body-file - < good.md": true,
		`gh pr create --body "$(cat good.md)"`: true, `gh pr create --body-file "$F"`: true,
		"gh pr edit 7 --title x": false, "gh pr edit 7 --body-file good.md": false, "gh pr edit 7 --body-file left.md": true, "gh pr edit 7 --body ''": true,
		"gh pr merge 7 --body x": false, "gh pr create -R other/app --fill": false,
	} {
		verdict, err := book.Judge(t.Context(), event(folder, command))
		if err != nil {
			t.Fatal(err)
		}
		if got := len(verdict.Broken) > 0; got != wrong {
			t.Errorf("%q: %v", command, verdict.Broken)
		}
	}
}

func TestABranchBehindItsBase(t *testing.T) {
	book, folder := newBook(t, `{"rules":["up-to-date"]}`)
	book.Holds = func(_ context.Context, _, commit, base string) (bool, error) {
		if commit == "origin-feat/far" {
			return false, errors.New("no such commit")
		}
		return commit+" on "+base == "origin-feat/now on main" || commit+" on "+base == "origin-feat/x on develop", nil
	}
	for command, wrong := range map[string]bool{
		"gh pr create --fill": false, "gh pr create -B develop --head me:feat/x": false, "gh pr create --base develop": true,
		"gh pr create -H feat/far": true, "gh pr create -H feat/local": true, "cd / && gh pr create -R me/app": true,
		"git fetch && git merge origin/main && gh pr create --fill": true, "git switch feat/old && gh pr create --fill": true,
		"gh pr edit 7 --base develop": false, "git push": false,
	} {
		verdict, err := book.Judge(t.Context(), event(folder, command))
		if err != nil {
			t.Fatal(err)
		}
		if got := len(verdict.Broken) > 0; got != wrong {
			t.Errorf("%q: %v", command, verdict.Broken)
		}
	}
}
