package projects

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chrismoussounda/control-room/internal/git"
)

func runGit(t *testing.T, folder string, args ...string) {
	t.Helper()
	args = append([]string{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false", "-c", "core.autocrlf=false"}, args...)
	if _, err := git.Output(t.Context(), folder, args...); err != nil {
		t.Fatal(err)
	}
}

func put(t *testing.T, folder string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		file := filepath.Join(folder, filepath.FromSlash(name))
		if err := errors.Join(os.MkdirAll(filepath.Dir(file), 0o700), os.WriteFile(file, []byte(text), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTheChangesOfAProjectAndItsWorktrees(t *testing.T) {
	root := t.TempDir()
	shop, tree := filepath.Join(root, "shop"), filepath.Join(t.TempDir(), "tree")
	put(t, shop, map[string]string{"HANDOFF.md": "# x\n", "a b.txt": "one\n", "gone.txt": "old\n", ".env": "KEY=1\n", "key.txt": "x\n"})
	runGit(t, shop, "init", "-q", "-b", "main")
	runGit(t, shop, "add", ".")
	runGit(t, shop, "commit", "-qm", "x")
	runGit(t, shop, "worktree", "add", "-q", "-b", "feat/x", tree)
	runGit(t, shop, "worktree", "add", "-q", "-b", "feat/clean", filepath.Join(t.TempDir(), "clean"))
	finder := Finder{Root: root}
	if places, checkouts, err := finder.Changes(t.Context(), "shop"); err != nil || len(places) != 0 || checkouts != 3 {
		t.Fatalf("nothing changed: %+v, %v", places, err)
	}

	secret := "-----BEGIN PRIVATE KEY-----\n" + strings.Repeat("A", 64) + "\n"
	put(t, shop, map[string]string{"a b.txt": "two\n", ".env": "KEY=2\n", "web/é.ts": "let a;\nlet b;", "new.pem": "x", "notes.md": secret, "key.txt": "x\n" + secret, "photo.png": "\x00", "nested/file": "x"})
	runGit(t, filepath.Join(shop, "nested"), "init", "-q")
	if err := os.Remove(filepath.Join(shop, "gone.txt")); err != nil {
		t.Fatal(err)
	}
	put(t, tree, map[string]string{"a b.txt": "three\n"})
	runGit(t, tree, "add", ".")

	places, _, err := finder.Changes(t.Context(), "shop")
	if err != nil || len(places) != 2 || places[0].Files != 8 || places[0].Branch != "main" || places[1].Files != 1 || places[1].Branch != "feat/x" {
		t.Fatalf("places: %+v, %v", places, err)
	}
	diff, err := finder.ChangesDiff(t.Context(), "shop", places[0].Folder)
	if err != nil || diff.Hidden != 4 || diff.Cut {
		t.Errorf("hidden %d, cut %v, %v", diff.Hidden, diff.Cut, err)
	}
	for _, want := range []string{"-one\n+two\n", "-old\n", "b/web/é.ts\nnew file\n@@ -0,0 +1,2 @@\n+let a;\n+let b;\n", "b/photo.png\nnew file\nBinary file\n"} {
		if !strings.Contains(diff.Text, want) {
			t.Errorf("%q is missing from %s", want, diff.Text)
		}
	}
	for _, secret := range []string{"KEY=", "PRIVATE", "new.pem", "nested"} {
		if strings.Contains(diff.Text, secret) {
			t.Errorf("%q is shown", secret)
		}
	}
	if diff, err = finder.ChangesDiff(t.Context(), "shop", places[1].Folder); err != nil || !strings.Contains(diff.Text, "+three\n") {
		t.Errorf("worktree: %+v, %v", diff, err)
	}
	for _, folder := range []string{"", root, filepath.Join(shop, "web")} {
		if _, err := finder.ChangesDiff(t.Context(), "shop", folder); !errors.Is(err, ErrNoFile) {
			t.Errorf("%q: %v", folder, err)
		}
	}
	if err := os.WriteFile(filepath.Join(shop, ".git", "worktrees", "tree", "index"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if places, _, err = finder.Changes(t.Context(), "shop"); err != nil || len(places) != 2 || places[0].Unread || !places[1].Unread {
		t.Errorf("one that cannot be read: %+v, %v", places, err)
	}
	if _, _, err := finder.Changes(t.Context(), "none"); !errors.Is(err, ErrUnknown) {
		t.Errorf("unknown project: %v", err)
	}
}

func TestChangesBeforeTheFirstCommitAndTooLong(t *testing.T) {
	root := t.TempDir()
	shop := filepath.Join(root, "shop")
	put(t, shop, map[string]string{"HANDOFF.md": "# x\n", "long.txt": strings.Repeat("x\n", newFileLimit)})
	runGit(t, shop, "init", "-q")
	runGit(t, shop, "add", "HANDOFF.md")
	finder := Finder{Root: root}
	places, _, err := finder.Changes(t.Context(), "shop")
	if err != nil || len(places) != 1 || places[0].Files != 2 {
		t.Fatalf("places: %+v, %v", places, err)
	}
	diff, err := finder.ChangesDiff(t.Context(), "shop", places[0].Folder)
	if err != nil || !strings.Contains(diff.Text, "+# x") || !strings.Contains(diff.Text, "too long to be shown") {
		t.Errorf("%+v, %v", diff, err)
	}
	for i := range 6 {
		put(t, shop, map[string]string{string(rune('a'+i)) + ".txt": strings.Repeat("x\n", newFileLimit/2-10)})
	}
	if diff, err = finder.ChangesDiff(t.Context(), "shop", places[0].Folder); err != nil || !diff.Cut || len(diff.Text) > diffLimit {
		t.Errorf("cut %v, %d bytes, %v", diff.Cut, len(diff.Text), err)
	}
}

func TestNoSecretGetsIntoTheChanges(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	shop := filepath.Join(root, "shop")
	key := "-----BEGIN PRIVATE KEY-----\n" + strings.Repeat(strings.Repeat("A", 64)+"\n", 20)
	put(t, shop, map[string]string{"HANDOFF.md": "# x\n", "deploy.txt": key + "old\n", "was.txt": key, "config": "x\n", "data/a.txt": "ours\n", "back.txt": "one\n"})
	put(t, outside, map[string]string{"a.txt": "theirs\n"})
	runGit(t, shop, "init", "-q")
	runGit(t, shop, "config", "diff.submodule", "diff")
	runGit(t, shop, "add", ".")
	runGit(t, shop, "commit", "-qm", "x")
	put(t, shop, map[string]string{"deploy.txt": key + "new\n", "was.txt": "nothing now\n", "back.txt": "two\n"})
	runGit(t, shop, "add", "back.txt")
	put(t, shop, map[string]string{"back.txt": "one\n"})
	for _, name := range []string{"config", "data"} {
		if err := os.RemoveAll(filepath.Join(shop, name)); err != nil {
			t.Fatal(err)
		}
	}
	put(t, shop, map[string]string{"config/.env": "KEY=1\n"})
	runGit(t, shop, "add", "config")
	linkFolder(t, outside, filepath.Join(shop, "data"))

	finder := Finder{Root: root}
	places, _, err := finder.Changes(t.Context(), "shop")
	if err != nil || len(places) != 1 {
		t.Fatalf("%+v, %v", places, err)
	}
	diff, err := finder.ChangesDiff(t.Context(), "shop", places[0].Folder)
	if err != nil || diff.Hidden < 4 {
		t.Errorf("hidden %d, %v", diff.Hidden, err)
	}
	for _, secret := range []string{"AAAA", "KEY=1", "theirs", "nothing now", "+new"} {
		if strings.Contains(diff.Text, secret) {
			t.Errorf("%q is shown: %s", secret, diff.Text)
		}
	}
	if !strings.Contains(diff.Text, "b/back.txt\n"+putBack) {
		t.Errorf("a change that was put back: %s", diff.Text)
	}
}

func TestCheckoutsAreListedOnceAndOneByOne(t *testing.T) {
	root := t.TempDir()
	shop := filepath.Join(root, "shop")
	put(t, shop, map[string]string{"HANDOFF.md": "# x\n", "api/a.txt": "one\n", "new/b.txt": "one\n", "broken/c.txt": "one\n"})
	runGit(t, filepath.Join(shop, "api"), "init", "-q")
	runGit(t, filepath.Join(shop, "api"), "add", ".")
	runGit(t, filepath.Join(shop, "api"), "commit", "-qm", "x")
	runGit(t, filepath.Join(shop, "api"), "worktree", "add", "-q", filepath.Join(shop, "a-tree"))
	runGit(t, filepath.Join(shop, "new"), "init", "-q", "--object-format=sha256")
	runGit(t, filepath.Join(shop, "new"), "add", ".")
	runGit(t, filepath.Join(shop, "broken"), "init", "-q")
	put(t, shop, map[string]string{"a-tree/a.txt": "two\n", "broken/.git/config": "[x"})
	finder := Finder{Root: root}
	places, checkouts, err := finder.Changes(t.Context(), "shop")
	if err != nil || checkouts != 4 || len(places) != 3 {
		t.Fatalf("%+v of %d, %v", places, checkouts, err)
	}
	for _, place := range places {
		if place.Unread != (filepath.Base(place.Folder) == "broken") {
			t.Errorf("%+v", place)
		}
		if filepath.Base(place.Folder) == "new" {
			if diff, err := finder.ChangesDiff(t.Context(), "shop", place.Folder); err != nil || !strings.Contains(diff.Text, "+one\n") {
				t.Errorf("before the first commit: %+v, %v", diff, err)
			}
		}
	}
}
