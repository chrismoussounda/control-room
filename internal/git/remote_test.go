package git

import (
	"path/filepath"
	"testing"
)

func TestWhatOriginHasAndWhereAPushGoes(t *testing.T) {
	root := t.TempDir()
	origin, mine := filepath.Join(root, "origin"), filepath.Join(root, "mine")
	run := func(folder string, args ...string) string {
		t.Helper()
		args = append([]string{"-c", "user.name=a", "-c", "user.email=a@b.c", "-c", "commit.gpgsign=false"}, args...)
		output, err := Output(t.Context(), folder, args...)
		if err != nil {
			t.Fatal(err)
		}
		return output
	}
	run(root, "init", "-q", "--bare", "-b", "trunk", origin)
	run(root, "clone", "-q", origin, mine)
	run(mine, "checkout", "-q", "-B", "trunk")
	run(mine, "commit", "-q", "--allow-empty", "-m", "x")
	run(mine, "push", "-q", "origin", "trunk", "trunk:feat/x")
	first := run(mine, "rev-parse", "HEAD")
	run(mine, "commit", "-q", "--allow-empty", "-m", "y")
	for branch, want := range map[string]Remote{"feat/x": {"trunk", first}, "x": {"trunk", ""}} {
		if got, err := RemoteOf(t.Context(), mine, branch); err != nil || got != want {
			t.Errorf("%s: %+v, %v", branch, got, err)
		}
	}
	for _, tt := range []struct {
		name, value string
		want        bool
	}{{"push.default", "simple", true}, {"push.default", "upstream", false}, {"push.default", "current", true}, {"remote.origin.push", "HEAD:main", false}} {
		run(mine, "config", tt.name, tt.value)
		if got, err := PushesByName(t.Context(), mine); err != nil || got != tt.want {
			t.Errorf("%s %s: %v, %v", tt.name, tt.value, got, err)
		}
	}
}
