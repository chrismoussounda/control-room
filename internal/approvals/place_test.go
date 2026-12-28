package approvals

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chrismoussounda/control-room/internal/git"
)

func run(t *testing.T, folder string, args ...string) string {
	t.Helper()
	output, err := git.Output(t.Context(), folder, args...)
	if err != nil {
		t.Fatal(err)
	}
	return output
}

func commit(t *testing.T, folder, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(folder, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	run(t, folder, "add", ".")
	run(t, folder, "-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "add "+name)
}

func testRepository(t *testing.T) string {
	t.Helper()
	folder, remote := t.TempDir(), t.TempDir()
	run(t, remote, "init", "-q", "--bare")
	run(t, folder, "init", "-q", "-b", "main")
	run(t, folder, "remote", "add", "origin", remote)
	commit(t, folder, "one.txt", "one\n")
	run(t, folder, "push", "-q", "origin", "main")
	run(t, folder, "switch", "-qc", "feat/two")
	commit(t, folder, "two.txt", "two\n")
	return folder
}

func TestWhatAPushIsComparedWith(t *testing.T) {
	folder := testRepository(t)
	place, err := Look(t.Context(), folder, Push, "")
	if err != nil || place.Branch != "feat/two" || place.Base != "origin/main" {
		t.Fatalf("a new branch: %+v, %v", place, err)
	}
	run(t, folder, "push", "-q", "origin", "feat/two")
	commit(t, folder, "three.txt", "three\n")
	for action, want := range map[Action]struct {
		base    string
		commits int
	}{Push: {"origin/feat/two", 1}, PullRequest: {"origin/main", 2}} {
		place, err := Look(t.Context(), folder, action, "")
		if err != nil || place.Base != want.base {
			t.Fatalf("%s: %+v, %v", action, place, err)
		}
		commits, err := place.Commits(t.Context())
		if err != nil || len(commits) != want.commits || commits[0].Subject != "add three.txt" {
			t.Fatalf("%s: %+v, %v", action, commits, err)
		}
	}
	if _, err := Look(t.Context(), folder, Push, "--all"); err == nil {
		t.Fatal("an option was taken for a base")
	}
}

func TestADiffIsCutAtAWholeLine(t *testing.T) {
	folder := testRepository(t)
	place, err := Look(t.Context(), folder, PullRequest, "")
	if err != nil {
		t.Fatal(err)
	}
	diff, err := place.Diff(t.Context())
	if err != nil || diff.Cut || !strings.HasSuffix(diff.Text, "+two\n") {
		t.Fatalf("%+v, %v", diff, err)
	}
	commit(t, folder, "long.txt", strings.Repeat("a long line\n", diffLimit/10))
	if place, err = Look(t.Context(), folder, PullRequest, ""); err != nil {
		t.Fatal(err)
	}
	diff, err = place.Diff(t.Context())
	if err != nil || !diff.Cut || len(diff.Text) > diffLimit || !strings.HasSuffix(diff.Text, "\n") {
		t.Fatalf("cut %t, %d bytes, %v", diff.Cut, len(diff.Text), err)
	}
}

func TestAPushThatRewritesHistoryTellsWhatIsLost(t *testing.T) {
	folder := testRepository(t)
	run(t, folder, "push", "-q", "origin", "feat/two")
	run(t, folder, "tag", "feat/two")
	run(t, folder, "reset", "-q", "--hard", "HEAD~1")
	commit(t, folder, "\u00e9t\u00e9.txt", "sun\n")
	place, err := Look(t.Context(), folder, Push, "")
	if err != nil || place.Branch != "feat/two" {
		t.Fatalf("%+v, %v", place, err)
	}
	counts, err := place.Counts(t.Context())
	if err != nil || counts != (Counts{Commits: 1, Files: 1, Replaces: 1}) {
		t.Fatalf("%+v, %v", counts, err)
	}
	if diff, err := place.Diff(t.Context()); err != nil || !strings.HasPrefix(diff.Text, "diff --git a/\u00e9t\u00e9.txt b/\u00e9t\u00e9.txt\n") {
		t.Fatalf("%+v, %v", diff, err)
	}
}

func TestWhatCannotBeCompared(t *testing.T) {
	folder := testRepository(t)
	if head, err := Head(t.Context(), folder, "gone"); head != "" || err != nil {
		t.Fatalf("a branch that is gone: %q, %v", head, err)
	}
	_, err := Head(t.Context(), t.TempDir(), "main")
	var ended *exec.ExitError
	if err == nil || errors.As(err, &ended) {
		t.Fatalf("outside a repository: %v", err)
	}
	run(t, folder, "switch", "-q", "--orphan", "alone")
	if _, err := Look(t.Context(), folder, Push, ""); err == nil || !strings.Contains(err.Error(), "no commit yet") {
		t.Fatalf("a branch without a commit: %v", err)
	}
	commit(t, folder, "alone.txt", "alone\n")
	if _, err := Look(t.Context(), folder, Push, ""); err == nil || !strings.Contains(err.Error(), "no history in common") {
		t.Fatalf("a branch of its own: %v", err)
	}
}
