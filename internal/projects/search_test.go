package projects

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestSearchFindsTheLinesAndNoSecret(t *testing.T) {
	root := t.TempDir()
	shop := filepath.Join(root, "shop")
	key := "-----BEGIN PRIVATE KEY-----\n" + strings.Repeat("A", 64) + "\nneedle\n"
	put(t, shop, map[string]string{
		"HANDOFF.md": "# x\n", "app/web/é.ts": "let a;\n  const Needle = 1;\n", "app/.env": "needle=1\n", "app/notes.txt": key,
		"app/.gitignore": "dist\n*.log\n", "app/dist/out.js": "needle\n", "app/photo.png": "needle\x00", "app/many.txt": strings.Repeat("needle\n", 20), "app/kept.log": "needle\n",
		"app/long.js": strings.Repeat("é", 500) + "needle" + strings.Repeat("x", 500), "api/main.go": "// a -e needle $(x)\n", "loose.txt": "needle\n",
	})
	runGit(t, filepath.Join(shop, "app"), "init", "-q")
	runGit(t, filepath.Join(shop, "api"), "init", "-q")
	runGit(t, filepath.Join(shop, "app"), "add", ".")
	runGit(t, filepath.Join(shop, "app"), "add", "-f", "kept.log")
	runGit(t, filepath.Join(shop, "app"), "config", "submodule.recurse", "true")
	runGit(t, filepath.Join(shop, "app"), "config", "grep.column", "true")
	finder := Finder{Root: root}

	matches, cut, err := finder.Search(t.Context(), "shop", "needle")
	if err != nil || cut {
		t.Fatalf("cut %v, %v", cut, err)
	}
	files := map[string]int{}
	for _, match := range matches {
		files[match.File]++
		switch match.File {
		case "app/web/é.ts":
			if match.Line != 2 || match.Text != "const Needle = 1;" {
				t.Errorf("%+v", match)
			}
		case "app/long.js":
			if !strings.Contains(match.Text, "needle") || len([]rune(match.Text)) > lineShown+2 {
				t.Errorf("%+v", match)
			}
		}
	}
	if len(files) != 5 || files["app/kept.log"] != 1 || files["app/web/é.ts"] != 1 || files["app/long.js"] != 1 || files["api/main.go"] != 1 || files["app/many.txt"] != 20 {
		t.Errorf("files: %v", files)
	}

	if matches, _, err := finder.Search(t.Context(), "shop", "-e needle $(x)"); err != nil || len(matches) != 1 {
		t.Errorf("taken for an option: %+v, %v", matches, err)
	}
	if matches, _, err := finder.Search(t.Context(), "shop", "nowhere"); err != nil || matches == nil || len(matches) != 0 {
		t.Errorf("nothing: %+v, %v", matches, err)
	}
	for _, text := range []string{"", "  ", "a\nb", "a\x00", strings.Repeat("x", searchLength+1)} {
		if _, _, err := finder.Search(t.Context(), "shop", text); !errors.Is(err, ErrBadSearch) {
			t.Errorf("%q: %v", text, err)
		}
	}
	if _, _, err := finder.Search(t.Context(), "none", "x"); !errors.Is(err, ErrUnknown) {
		t.Errorf("unknown project: %v", err)
	}
}

func TestSearchTellsWhenTheListIsNotWhole(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"many lines in a file":    {"app/many.txt": strings.Repeat("needle\n", 21)},
		"a file too big":          {"app/big.sql": "needle\n" + strings.Repeat("x\n", readLimit/2)},
		"a repository that fails": {"app/a.txt": "needle\n", "bad/.git/config": "[x"},
	} {
		root := t.TempDir()
		shop := filepath.Join(root, "shop")
		put(t, shop, map[string]string{"HANDOFF.md": "# x\n", "app/min.js": "needle" + strings.Repeat("x", 2<<20) + "\n", "app/z.txt": "needle\n"})
		runGit(t, filepath.Join(shop, "app"), "init", "-q")
		if name == "a repository that fails" {
			put(t, shop, map[string]string{"bad/b.txt": "x"})
			runGit(t, filepath.Join(shop, "bad"), "init", "-q")
		}
		put(t, shop, files)
		matches, cut, err := Finder{Root: root}.Search(t.Context(), "shop", "needle")
		found := map[string]bool{}
		for _, match := range matches {
			found[match.File] = true
		}
		if err != nil || !cut || !found["app/min.js"] || !found["app/z.txt"] {
			t.Errorf("%s: cut %v, %v, %v", name, cut, found, err)
		}
	}
}
