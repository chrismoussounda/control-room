package git

import (
	"os"
	"path/filepath"
	"testing"
)

func run(t *testing.T, folder string, args ...string) {
	t.Helper()
	args = append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)
	if _, err := Output(t.Context(), folder, args...); err != nil {
		t.Fatal(err)
	}
}

func resolved(t *testing.T, folder string) string {
	t.Helper()
	path, err := filepath.EvalSymlinks(folder)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCheckoutOf(t *testing.T) {
	base := t.TempDir()
	shop, tree := filepath.Join(base, "shop"), filepath.Join(base, "tree")
	inside := filepath.Join(shop, "web", "src")
	if err := os.MkdirAll(inside, 0o750); err != nil {
		t.Fatal(err)
	}
	run(t, shop, "init", "--quiet", "--initial-branch=main")
	run(t, shop, "remote", "add", "upstream", "https://example.com/else/where")
	run(t, shop, "remote", "add", "origin", "https://me:secret@example.com/Acme/Shop.git")
	run(t, shop, "commit", "--quiet", "--allow-empty", "--message=first")
	run(t, shop, "worktree", "add", "--quiet", "-b", "feat/cart", tree)

	for folder, want := range map[string]Checkout{
		shop:   {Root: resolved(t, shop), Branch: "main", Repository: "acme/shop"},
		inside: {Root: resolved(t, shop), Branch: "main", Repository: "acme/shop"},
		tree:   {Root: resolved(t, tree), Branch: "feat/cart", Repository: "acme/shop"},
	} {
		if got := CheckoutOf(folder); got == nil || *got != want {
			t.Errorf("%s: got %+v, want %+v", folder, got, want)
		}
	}

	run(t, shop, "checkout", "--quiet", "--detach")
	if got := CheckoutOf(shop); got == nil || got.Branch != "" {
		t.Errorf("a detached head: got %+v", got)
	}
	for _, folder := range []string{base, "", "shop"} {
		if got := CheckoutOf(folder); got != nil {
			t.Errorf("%q is in no repository: got %+v", folder, got)
		}
	}
}

func TestRepositoryOf(t *testing.T) {
	for address, want := range map[string]string{
		"git@github.com:acme/shop.git":             "acme/shop",
		"github-shop:acme/shop.git":                "acme/shop",
		"https://token@github.com/acme/shop":       "acme/shop",
		"ssh://git@example.com:22/team/acme/shop/": "acme/shop",
		`C:\work\acme\shop.git`:                    "acme/shop",
		"/srv/git/shop.git":                        "git/shop",
		"":                                         "",
	} {
		if got := repositoryOf(address); got != want {
			t.Errorf("%q: got %q, want %q", address, got, want)
		}
	}
}
