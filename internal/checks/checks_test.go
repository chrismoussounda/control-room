package checks

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/chrismoussounda/control-room/internal/git"
	"github.com/chrismoussounda/control-room/internal/turns"
)

func run(t *testing.T, root string, args ...string) {
	t.Helper()
	args = append([]string{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false"}, args...)
	if _, err := git.Output(t.Context(), root, args...); err != nil {
		t.Fatal(err)
	}
}

func write(t *testing.T, root, name, content string) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func testProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	run(t, root, "init", "-q", "-b", "main")
	write(t, root, "web/a.txt", "one")
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "one")
	return root
}

type bench struct {
	Runner
	mu   sync.Mutex
	runs []string
}

func testBench(t *testing.T) *bench {
	t.Helper()
	b := &bench{}
	b.Results = Beside(filepath.Join(t.TempDir(), "agent.json"))
	b.Results.Alive = func(pid int, _ string) bool { return pid == 1 }
	b.Process = turns.Process{PID: 1}
	b.Turn = func(_ context.Context, check Check) (func(), error) {
		b.mu.Lock()
		defer b.mu.Unlock()
		b.runs = append(b.runs, check.Name)
		return func() {}, nil
	}
	b.Tell = func(Check, Result) {}
	return b
}

func state(t *testing.T, b *bench, root string, check Check) Result {
	t.Helper()
	tree, err := Tree(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	result, _, err := b.Results.Of(tree, check)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestAPassedCheckIsNotRunAgainForTheSameContent(t *testing.T) {
	t.Parallel()
	root, b := testProject(t), testBench(t)
	good := Check{Name: "good", Run: `git -c "user.name=in the web folder" config user.name && git rev-parse --show-prefix`, Folder: "web"}
	bad := Check{Name: "bad", Run: "echo broken&& exit 3"}
	for range 2 {
		if passed, err := b.Run(t.Context(), root, []Check{good, bad}); passed || err != nil {
			t.Fatalf("%t, %v", passed, err)
		}
	}
	run(t, root, "commit", "-q", "--amend", "-m", "another name")
	if passed, err := b.Run(t.Context(), root, []Check{good}); !passed || err != nil {
		t.Fatalf("%t, %v", passed, err)
	}
	if got := strings.Count(strings.Join(b.runs, " "), "good"); got != 1 {
		t.Fatalf("runs: %v", b.runs)
	}
	log, err := os.ReadFile(state(t, b, root, good).Log)
	if err != nil || !strings.Contains(string(log), "in the web folder") || !strings.Contains(string(log), "web/") {
		t.Fatalf("log: %q, %v", log, err)
	}
	if got := state(t, b, root, bad); got.State != Failed {
		t.Fatalf("%+v", got)
	}
	good.Run += " "
	if got := state(t, b, root, good); got.State != "" {
		t.Fatalf("a check that changed keeps its result: %+v", got)
	}
}

func TestNoVerdictWithoutTheFilesOfTheCommit(t *testing.T) {
	t.Parallel()
	root, b := testProject(t), testBench(t)
	messy := Check{Name: "messy", Run: "echo x> left.txt"}
	if passed, err := b.Run(t.Context(), root, []Check{messy}); passed || err == nil {
		t.Fatalf("%t, %v", passed, err)
	}
	if got := state(t, b, root, messy); got.State != Cut {
		t.Fatalf("%+v", got)
	}
	if _, err := b.Run(t.Context(), root, []Check{messy}); !errors.Is(err, ErrNotClean) {
		t.Fatal(err)
	}
}

func TestACheckWhoseProcessIsGoneWasCut(t *testing.T) {
	t.Parallel()
	root, b := testProject(t), testBench(t)
	check := Check{Name: "long", Run: "exit 0"}
	tree, err := Tree(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	write(t, b.Results.folder, "keep", "")
	for pid, want := range map[int]State{1: Running, 2: Cut} {
		if err := b.Results.keep(tree, check, Result{State: Running, Process: turns.Process{PID: pid}}); err != nil {
			t.Fatal(err)
		}
		if got := state(t, b, root, check); got.State != want {
			t.Fatalf("process %d: %+v", pid, got)
		}
	}
}

func TestOnlyTheChecksOfWhatChangedAreWanted(t *testing.T) {
	t.Parallel()
	root := testProject(t)
	run(t, root, "switch", "-qc", "work")
	write(t, root, "cmd/main.go", "package main")
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "two")
	wanted, err := Wanted(t.Context(), root, "main", "HEAD", []Check{
		{Name: "go", Paths: []string{"*.go", "go.mod"}}, {Name: "web", Paths: []string{"web"}}, {Name: "always"}, {Name: "gone", Folder: "app"},
	})
	if err != nil || len(wanted) != 2 || wanted[0].Name != "go" || wanted[1].Name != "always" {
		t.Fatalf("%+v, %v", wanted, err)
	}
}

func TestAPlanThatCannotBeFollowedIsRefused(t *testing.T) {
	t.Parallel()
	for name, content := range map[string]string{
		"no command":    `{"last":[{"name":"a"}]}`,
		"same name":     `{"last":[{"name":"a","run":"x"},{"name":"a","run":"y"}]}`,
		"other project": `{"last":[{"name":"a","run":"x","folder":"../b"}]}`,
		"each":          `{"each":[{"name":"a"}]}`,
		"lend all":      `{"lend":["web/.."]}`,
		"lend outside":  `{"lend":["../b"]}`,
		"not JSON":      `{`,
	} {
		root := testProject(t)
		commitPlan(t, root, content)
		if _, err := ReadPlan(t.Context(), root, "HEAD"); err == nil || errors.Is(err, ErrNoPlan) {
			t.Errorf("%s was accepted", name)
		}
	}
	root := testProject(t)
	if _, err := ReadPlan(t.Context(), root, "HEAD"); !errors.Is(err, ErrNoPlan) {
		t.Fatal(err)
	}
	commitPlan(t, root, `{"last":[{"name":"a","run":"x","folder":"web","memory":300,"disk":900},{"name":"b","run":"x"}]}`)
	write(t, root, planFile, `{}`)
	if plan, err := ReadPlan(t.Context(), root, "HEAD"); err != nil || len(plan.Last) != 2 || plan.Last[0].Memory != 300 || plan.Last[0].Disk != 900 || plan.Last[1].Memory != defaultMemory {
		t.Fatalf("%+v, %v", plan, err)
	}
}

func TestTheRoomACheckAsksKeepsItsResult(t *testing.T) {
	check := Check{Name: "a", Run: "x", Memory: 300}
	larger := check
	larger.Memory, larger.Disk = 700, 900
	if key("tree", check) != key("tree", larger) {
		t.Error("another room loses the result")
	}
}

func commitPlan(t *testing.T, root, content string) {
	t.Helper()
	write(t, root, planFile, content)
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "plan")
}

func TestTheSameCheckIsRunOnceAtATime(t *testing.T) {
	t.Parallel()
	root, b := testProject(t), testBench(t)
	check := Check{Name: "once", Run: "exit 4"}
	passed, err := b.Run(t.Context(), root, []Check{check, check})
	if passed || err != nil || len(b.runs) != 1 || state(t, b, root, check).State != Failed {
		t.Fatalf("%t, %v, %v", passed, err, b.runs)
	}
}

func TestALongLogIsShownFromItsEnd(t *testing.T) {
	t.Parallel()
	b := testBench(t)
	write(t, b.Results.folder, "k.log", "first\n"+strings.Repeat("line\n", logShown/5)+"the failure\n")
	text, cut, err := b.Results.Log("k")
	if err != nil || !cut || !strings.HasPrefix(text, "line\n") || !strings.HasSuffix(text, "line\nthe failure\n") {
		t.Fatalf("%t, %v, %.20q", cut, err, text)
	}
}
