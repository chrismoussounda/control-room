package projects

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/chrismoussounda/control-room/internal/git"
)

func write(t *testing.T, path, text string, age time.Duration) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	at := time.Now().Add(-age)
	if err := os.Chtimes(path, at, at); err != nil {
		t.Fatal(err)
	}
}

func run(t *testing.T, folder string, args ...string) {
	t.Helper()
	args = append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)
	if _, err := git.Output(t.Context(), folder, args...); err != nil {
		t.Fatal(err)
	}
}

func TestCurrentOf(t *testing.T) {
	for name, tt := range map[string]struct {
		text string
		want Section
	}{
		"up to the next heading": {"# Shop\n\n## Open now\n\n1. pay\n\n## Rules\nnone\n", Section{"Open now", "1. pay"}},
		"with what is under it":  {"## UPDATE 7: READ FIRST\r\nnew\r\n### Next\r\nship\r\n## Older\r\n", Section{"UPDATE 7: READ FIRST", "new\n### Next\nship"}},
		"the first of two":       {"## Open now\na\n## Open now (evening)\nb\n", Section{"Open now", "a"}},
		"next, in order":         {"## Done\nx\n## Next, in order\ny\n", Section{"Next, in order", "y"}},
		"a comment in a command": {"## Open now\n```sh\n# Rules\nrun\n```\n", Section{"Open now", "```sh\n# Rules\nrun\n```"}},
		"none":                   {"# Shop\n\nThe next step\n", Section{}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := currentOf(tt.text); got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestListShowsTheProjectsWithAHandoff(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "shop", "backups", "HANDOFF-1.md"), "old", 3*time.Hour)
	write(t, filepath.Join(root, "shop", "backups", "HANDOFF-2.md"), "new", 2*time.Hour)
	write(t, filepath.Join(root, "docs", "HANDOFF.md"), "docs", time.Hour)
	write(t, filepath.Join(root, "plain", "README.md"), "none", 0)
	web := filepath.Join(root, "shop", "web")
	if err := os.MkdirAll(web, 0o750); err != nil {
		t.Fatal(err)
	}
	run(t, web, "init", "--quiet", "--initial-branch=main")
	run(t, web, "remote", "add", "origin", "https://example.com/Acme/Shop.git")
	run(t, web, "commit", "--quiet", "--allow-empty", "--message=first")
	run(t, web, "branch", "base")
	run(t, web, "branch", "--quiet", "--set-upstream-to=base")
	run(t, web, "commit", "--quiet", "--allow-empty", "--message=second")

	list, err := Finder{Root: root}.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].Name != "docs" || list[0].Handoff != "HANDOFF.md" || list[1].Handoff != "backups/HANDOFF-2.md" {
		t.Fatalf("got %+v", list)
	}
	one := 1
	if want := []Repository{{Folder: "web", Name: "acme/shop", Branch: "main", Unpushed: &one}}; !reflect.DeepEqual(list[1].Repositories, want) {
		t.Errorf("got %+v, want %+v", list[1].Repositories, want)
	}
}

func TestOnlyTheChosenProjectsAreShown(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "mine", "HANDOFF.md"), "## Open now\npay\n", 0)
	write(t, filepath.Join(root, "work", "HANDOFF.md"), "secret", 0)
	finder := Finder{Root: root, Only: Names(" mine, ")}

	if list, err := finder.List(t.Context()); err != nil || len(list) != 1 || list[0].Name != "mine" {
		t.Errorf("got %+v, %v", list, err)
	}
	if handoff, err := finder.Handoff("mine"); err != nil || handoff.Current.Text != "pay" {
		t.Errorf("got %+v, %v", handoff, err)
	}
	for _, name := range []string{"work", "../work", "mine/../work", ""} {
		if _, err := finder.Handoff(name); !errors.Is(err, ErrUnknown) {
			t.Errorf("%q: got %v", name, err)
		}
	}
}

func TestNothingIsReadWithoutARoot(t *testing.T) {
	book := NewBook(Finder{})
	book.ask = func(context.Context) ([]byte, error) { t.Error("GitHub was asked"); return nil, nil }
	if list, err := book.List(t.Context()); err != nil || list == nil || len(list) != 0 {
		t.Errorf("got %v, %v", list, err)
	}
	if pulls, err := book.Pulls(t.Context()); err != nil || pulls == nil || len(pulls) != 0 {
		t.Errorf("got %v, %v", pulls, err)
	}
}

func TestPullsOfTheShownProjects(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "shop", "HANDOFF.md"), "", 0)
	run(t, filepath.Join(root, "shop"), "init", "--quiet")
	run(t, filepath.Join(root, "shop"), "remote", "add", "origin", "git@example.com:acme/shop.git")
	asked := 0
	book := NewBook(Finder{Root: root})
	book.ask = func(context.Context) ([]byte, error) {
		asked++
		if asked == 1 {
			return nil, errors.New("no network")
		}
		return []byte(`{"data":{"search":{"nodes":[
			{"number":7,"title":"feat: pay","url":"https://example.com/7","isDraft":false,"repository":{"nameWithOwner":"Acme/Shop"},"commits":{"nodes":[{"commit":{"statusCheckRollup":{"state":"FAILURE"}}}]}},
			{"number":8,"title":"feat: cart","url":"https://example.com/8","isDraft":true,"repository":{"nameWithOwner":"Acme/Shop"},"commits":{"nodes":[{"commit":{"statusCheckRollup":null}}]}},
			{"number":9,"title":"other","url":"https://example.com/9","isDraft":false,"repository":{"nameWithOwner":"work/secret"},"commits":{"nodes":[]}}]}}}`), nil
	}
	if _, err := book.Pulls(t.Context()); err == nil {
		t.Error("a failure was hidden")
	}
	want := []Pull{
		{Repository: "acme/shop", Number: 7, Title: "feat: pay", URL: "https://example.com/7", Checks: "failed"},
		{Repository: "acme/shop", Number: 8, Title: "feat: cart", URL: "https://example.com/8", Draft: true},
	}
	for range 2 {
		if got, err := book.Pulls(t.Context()); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("got %+v, %v", got, err)
		}
	}
	if asked != 2 {
		t.Errorf("GitHub was asked %d times", asked)
	}
}
