package checks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chrismoussounda/control-room/internal/git"
)

func TestEachCommitIsCheckedAwayFromTheWork(t *testing.T) {
	t.Parallel()
	root, b := testProject(t), testBench(t)
	run(t, root, "switch", "-qc", "work")
	write(t, root, ".gitignore", "node_modules/\nnode_modules\n")
	write(t, root, "web/a.txt", "two")
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "two")
	write(t, root, "notes.md", "no check is for this one")
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "three")
	write(t, root, "web/a.txt", "broken")
	run(t, root, "commit", "-qam", "four")
	write(t, root, "web/node_modules/pkg/index.js", "lent")
	write(t, root, "web/a.txt", "not committed yet")

	check := Check{Name: "light", Folder: "web", Paths: []string{"web"}, Run: "git --no-pager grep -q two HEAD -- a.txt && git hash-object node_modules/pkg/index.js"}
	steps, err := Steps(t.Context(), root, "main", "HEAD", []Check{check})
	if err != nil || len(steps) != 2 {
		t.Fatalf("%+v, %v", steps, err)
	}
	for range 2 {
		if passed, err := b.RunSteps(t.Context(), root, []string{"web/node_modules", "absent"}, steps); passed || err != nil {
			t.Fatalf("%t, %v", passed, err)
		}
	}
	if len(b.runs) != 3 {
		t.Fatalf("the commit that passed ran again, or one did not run: %v", b.runs)
	}
	for i, want := range []State{Passed, Failed} {
		if got, _, err := b.Results.Of(steps[i].Tree, check); got.State != want || err != nil {
			t.Fatalf("%+v, %v", got, err)
		}
	}
	if content, err := os.ReadFile(filepath.Join(root, "web/node_modules/pkg/index.js")); string(content) != "lent" {
		t.Fatalf("what was lent is gone: %q, %v", content, err)
	}
	if list, err := git.Output(t.Context(), root, "worktree", "list"); err != nil || strings.Contains(list, "commits-") {
		t.Fatalf("%s, %v", list, err)
	}
}

func TestTheFolderOfAKilledCommandIsMadeAgain(t *testing.T) {
	t.Parallel()
	root, b := testProject(t), testBench(t)
	run(t, root, "switch", "-qc", "work")
	write(t, root, "web/a.txt", "two")
	run(t, root, "commit", "-qam", "two")
	write(t, root, "node_modules/index.js", "lent")
	folder := filepath.Join(b.Results.folder, "commits-"+hash(root))
	run(t, root, "worktree", "add", "-q", "--detach", folder, "main")
	if err := link(t.Context(), filepath.Join(root, "node_modules"), filepath.Join(folder, "node_modules")); err != nil {
		t.Fatal(err)
	}
	check := Check{Name: "light", Run: "git --no-pager grep -q two HEAD -- web"}
	steps, err := Steps(t.Context(), root, "main", "HEAD", []Check{check})
	if err != nil {
		t.Fatal(err)
	}
	if passed, err := b.RunSteps(t.Context(), root, nil, steps); !passed || err != nil {
		t.Fatalf("%t, %v", passed, err)
	}
	if content, err := os.ReadFile(filepath.Join(root, "node_modules/index.js")); string(content) != "lent" {
		t.Fatalf("what was lent is gone: %q, %v", content, err)
	}
}

func TestTheWantsFindTheirResults(t *testing.T) {
	t.Parallel()
	root, b := testProject(t), testBench(t)
	run(t, root, "switch", "-qc", "work")
	write(t, root, planFile, `{"each":[{"name":"light","run":"exit 0"}],"last":[{"name":"full","run":"exit 1"},{"name":"web","run":"exit 0","paths":["web"]}]}`)
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "two")
	head, err := git.CommitOf(t.Context(), root, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	work, err := ReadWork(t.Context(), root, "main", head)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range [][]State{{"", ""}, {Passed, Failed}} {
		wants := work.Wants()
		if len(wants) != 2 {
			t.Fatalf("%+v", wants)
		}
		for i, wanted := range wants {
			result, _, err := b.Results.Get(wanted.Key)
			if err != nil || result.State != want[i] || wanted.Light != (i == 0) || wanted.Commit != work.Last.Commit {
				t.Fatalf("%+v, %+v, %v", wanted, result, err)
			}
		}
		if passed, err := b.RunAll(t.Context(), work); passed || err != nil {
			t.Fatalf("%t, %v", passed, err)
		}
	}
}

func TestWhatACheckLeavesDoesNotStopTheNextCommits(t *testing.T) {
	t.Parallel()
	root, b := testProject(t), testBench(t)
	run(t, root, "switch", "-qc", "work")
	for _, content := range []string{"two", "three"} {
		write(t, root, "web/a.txt", content)
		run(t, root, "commit", "-qam", content)
	}
	// git still lists a folder that was removed by hand.
	folder := filepath.Join(b.Results.folder, "commits-"+hash(root))
	run(t, root, "worktree", "add", "-q", "--detach", folder, "main")
	if err := os.RemoveAll(folder); err != nil {
		t.Fatal(err)
	}
	messy := Check{Name: "messy", Run: "git --no-pager grep -q three HEAD -- web || echo x> left.txt"}
	steps, err := Steps(t.Context(), root, "main", "HEAD", []Check{messy})
	if err != nil {
		t.Fatal(err)
	}
	if passed, err := b.RunSteps(t.Context(), root, nil, steps); passed || err == nil {
		t.Fatalf("%t, %v", passed, err)
	}
	for i, want := range []State{Cut, Passed} {
		if got, _, err := b.Results.Of(steps[i].Tree, messy); got.State != want || err != nil {
			t.Fatalf("commit %d: %+v, %v", i, got, err)
		}
	}
}
