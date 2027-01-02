package git

import (
	"path/filepath"
	"testing"
)

func TestABranchHoldsTheLastCommitOfItsBase(t *testing.T) {
	root := t.TempDir()
	origin, mine, other := filepath.Join(root, "origin"), filepath.Join(root, "mine"), filepath.Join(root, "other")
	run := func(folder string, args ...string) {
		t.Helper()
		args = append([]string{"-c", "user.name=a", "-c", "user.email=a@b.c", "-c", "commit.gpgsign=false"}, args...)
		if _, err := Output(t.Context(), folder, args...); err != nil {
			t.Fatal(err)
		}
	}
	// Two commits alike, made in the same second, are one and the same.
	commit := func(folder, message string) { t.Helper(); run(folder, "commit", "-q", "--allow-empty", "-m", message) }
	holds := func(branch, base string, want bool) {
		t.Helper()
		if got, err := Holds(t.Context(), mine, branch, base); err != nil || got != want {
			t.Errorf("%s on %q: %v, %v", branch, base, got, err)
		}
	}
	run(root, "init", "-q", "--bare", "-b", "main", origin)
	run(root, "clone", "-q", origin, other)
	run(other, "checkout", "-q", "-B", "main")
	commit(other, "first")
	run(other, "push", "-q", "origin", "main")
	run(root, "clone", "-q", origin, mine)
	run(mine, "checkout", "-q", "-b", "feat/x")
	commit(mine, "mine")
	holds("HEAD", "main", true)
	holds("feat/x", "main", true)

	commit(other, "second")
	run(other, "push", "-q", "origin", "main")
	holds("HEAD", "main", false)
	run(mine, "fetch", "-q")
	holds("HEAD", "main", false)
	run(mine, "merge", "-q", "origin/main")
	holds("HEAD", "main", true)

	if _, err := Holds(t.Context(), mine, "HEAD", "none"); err == nil {
		t.Error("a base that does not exist")
	}
	if _, err := Holds(t.Context(), mine, "none", "main"); err == nil {
		t.Error("a branch that does not exist")
	}
}
