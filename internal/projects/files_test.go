package projects

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func newShop(t *testing.T) (Finder, string) {
	t.Helper()
	root := t.TempDir()
	shop := filepath.Join(root, "shop")
	for name, text := range map[string]string{
		"HANDOFF.md": "# x", "web/app.ts": "let a", ".env": "KEY=1", ".env.example": "KEY=", ".env.local": "KEY=2", "web/server.key": "x",
		"notes.txt": "-----BEGIN PRIVATE KEY-----\n" + strings.Repeat("A", 64), "firebase.json": `{"k":"-----BEGIN RSA PRIVATE KEY-----\n` + strings.Repeat("A", 64) + `"}`, "pem.go": `const header = "-----BEGIN PRIVATE KEY-----"`, "client-secret.json": "{}", "prod.env": "K=1", ".env-production": "K=1", "main.tfvars": "x", ".docker/config.json": "{}",
		"photo_20270101~2.jpg": "image", ".git/config": "x", ".claude/settings.json": "{}", "secrets.go": "package x",
	} {
		file := filepath.Join(shop, filepath.FromSlash(name))
		if err := errors.Join(os.MkdirAll(filepath.Dir(file), 0o700), os.WriteFile(file, []byte(text), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "outside.txt"), []byte("outside"), 0o600); err != nil {
		t.Fatal(err)
	}
	return Finder{Root: root}, shop
}

func TestFilesShowNoSecret(t *testing.T) {
	finder, _ := newShop(t)
	entries, cut, err := finder.Files("shop", "")
	if err != nil || cut {
		t.Fatal(cut, err)
	}
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name
	}
	if got := strings.Join(names, " "); got != ".claude web .env.example firebase.json HANDOFF.md notes.txt pem.go photo_20270101~2.jpg secrets.go" {
		t.Errorf("got %s", got)
	}
	if content, err := finder.File("shop", "web/app.ts"); err != nil || string(content) != "let a" {
		t.Errorf("%q, %v", content, err)
	}
	for _, name := range []string{
		".env", ".ENV", ".env.", ".env ", "ENV~1", ".env::$DATA", ".env.local", "prod.env", ".env-production", "main.tfvars", ".docker/config.json", "web/server.key", "notes.txt", "firebase.json", "client-secret.json", ".git/config",
		"../outside.txt", "web/../../outside.txt", "/outside.txt", `..\outside.txt`, "web", "none.txt",
	} {
		if content, err := finder.File("shop", name); !errors.Is(err, ErrNoFile) {
			t.Errorf("%s: %q, %v", name, content, err)
		}
	}
	if _, err := finder.File("shop", "pem.go"); err != nil {
		t.Errorf("code that names a key: %v", err)
	}
	if _, err := finder.File("other", "x"); !errors.Is(err, ErrUnknown) {
		t.Errorf("another project: %v", err)
	}
}

func linkFolder(t *testing.T, to, link string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		if err := exec.CommandContext(t.Context(), "cmd", "/c", "mklink", "/J", link, to).Run(); err != nil {
			t.Skip("no junction here:", err)
		}
	} else if err := os.Symlink(to, link); err != nil {
		t.Fatal(err)
	}
}

func TestFilesDoNotFollowALinkOut(t *testing.T) {
	finder, shop := newShop(t)
	if runtime.GOOS != "windows" {
		if err := os.Symlink("../.env", filepath.Join(shop, "web", "settings")); err != nil {
			t.Fatal(err)
		}
		if content, err := finder.File("shop", "web/settings"); !errors.Is(err, ErrNoFile) {
			t.Errorf("a link gave a secret: %q, %v", content, err)
		}
	}
	link := filepath.Join(shop, "out")
	linkFolder(t, finder.Root, link)
	if content, err := finder.File("shop", "out/outside.txt"); err == nil {
		t.Errorf("read %q", content)
	}
	if err := finder.Save("shop", "out/new.txt", strings.NewReader("x")); err == nil {
		t.Error("wrote outside")
	}
}

func TestSaveReplacesNothing(t *testing.T) {
	finder, shop := newShop(t)
	if err := finder.Save("shop", "web/photo été.png", strings.NewReader("image")); err != nil {
		t.Fatal(err)
	}
	if text, err := os.ReadFile(filepath.Join(shop, "web", "photo été.png")); err != nil || string(text) != "image" {
		t.Errorf("%q, %v", text, err)
	}
	for name, want := range map[string]error{
		"web/app.ts": ErrExists, ".claude/settings.local.json": ErrBadName, ".hook": ErrBadName, "a?.txt": ErrBadName,
		"none/x.txt": ErrNoFile, "../x.txt": ErrNoFile, ".env.production": ErrNoFile,
	} {
		if err := finder.Save("shop", name, strings.NewReader("new")); !errors.Is(err, want) {
			t.Errorf("%s: %v, want %v", name, err, want)
		}
	}
	if text, _ := os.ReadFile(filepath.Join(shop, "web", "app.ts")); string(text) != "let a" {
		t.Errorf("replaced by %q", text)
	}
}
