package session

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func inFolder(cwd string) string { return fmt.Sprintf(`{"type":"user","cwd":%q}`, cwd) }

func titled(kind, field, title string) string {
	return fmt.Sprintf(`{"type":%q,%q:%q}`, kind, field, title)
}

func TestPastConversationsOfAProject(t *testing.T) {
	lister, _ := listerWith(t, titled("custom-title", "customTitle", "open"))
	lister.Alive = func(int, string) bool { return true }
	profile := filepath.Join(lister.Home, ".claude-1")
	openSession(t, profile, 7, `C:\work\shop`, 1)
	now := time.Now()
	for i, one := range []struct{ project, id, cwd, title string }{
		{"C--work-shop", "named", `C:\work\shop`, titled("ai-title", "aiTitle", "made") + "\n" + titled("custom-title", "customTitle", "given")},
		{"C--work-shop-web", "under", `C:\work\shop\web`, titled("last-prompt", "lastPrompt", "go\n on")},
		{"C--work-shop-two", "neighbour", `C:\work\shop-two`, titled("ai-title", "aiTitle", "other")},
		{"C--work-shop", "untitled", `C:\work\shop`, typed("first") + "\n" + typed("second")},
		{"C--work-shop", "silent", `C:\work\shop`, ""},
		{"C--work-shop", "long", `C:\work\shop`, titled("ai-title", "aiTitle", strings.Repeat("é", 200))},
	} {
		path := writeTranscript(t, profile, one.project, one.id, inFolder(one.cwd), one.title, answer(1000, 200, 30, false))
		at := now.Add(-time.Duration(i) * time.Hour)
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
	}

	found, err := lister.Past(t.Context(), `C:\work\shop`)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, one := range found {
		got = append(got, one.ID+": "+one.Title+" in "+one.Dir)
	}
	want := []string{`named: given in C:\work\shop`, `under: go on in C:\work\shop\web`, `untitled: first in C:\work\shop`, "long: " + strings.Repeat("é", mostName) + `… in C:\work\shop`}
	if !slices.Equal(got, want) {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
	if len(found) > 0 && (found[0].Tokens != 1230 || !slices.Equal(found[0].Profiles, []string{"claude-1"})) {
		t.Errorf("got %+v", found[0])
	}

	if _, err := lister.PastOne(t.Context(), `C:\work\shop`, "abc"); !errors.Is(err, ErrStillOpen) {
		t.Errorf("an open session: %v", err)
	}
	if _, err := lister.PastOne(t.Context(), `C:\work\shop`, "neighbour"); !errors.Is(err, ErrNoTranscript) {
		t.Errorf("a session of another project: %v", err)
	}
	if one, err := lister.PastOne(t.Context(), `C:\work\shop`, "under"); err != nil || one.Dir != `C:\work\shop\web` {
		t.Errorf("got %+v, %v", one, err)
	}
}

func TestPastConversationsOfProfilesThatShareThem(t *testing.T) {
	lister, _ := listerWith(t, inFolder(`C:\work\shop`), titled("ai-title", "aiTitle", "one"))
	second := filepath.Join(lister.Home, ".claude-2")
	if err := os.MkdirAll(filepath.Join(second, "sessions"), 0o750); err != nil {
		t.Fatal(err)
	}
	link(t, filepath.Join(lister.Home, ".claude-1", "projects"), filepath.Join(second, "projects"))
	found, err := lister.Past(t.Context(), `C:\work\shop`)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 || !slices.Equal(found[0].Profiles, []string{"claude-1", "claude-2"}) {
		t.Errorf("got %+v", found)
	}
}

func TestPastConversationsLeaveOutWhatIsNotResumableHere(t *testing.T) {
	lister, _ := listerWith(t, inFolder(`C:\work\shop`), typed("here"))
	profile := filepath.Join(lister.Home, ".claude-1")
	writeTranscript(t, profile, "C--work-shop", "same-name", inFolder(`C:\work.shop`), typed("of another folder"))
	now := time.Now()
	write := func(age time.Duration, id, folder string, lines ...string) {
		t.Helper()
		path := writeTranscript(t, profile, projectName(folder), id, append([]string{inFolder(folder)}, lines...)...)
		if err := os.Chtimes(path, now.Add(-age), now.Add(-age)); err != nil {
			t.Fatal(err)
		}
	}
	bank, club := t.TempDir(), t.TempDir()
	write(2*time.Hour, "moved", `C:\work\shop`, typed("old"))
	write(time.Hour, "moved", bank, typed("new"))
	write(0, "moved", club, titled("ai-title", "aiTitle", "copied"))
	write(2*time.Hour, "left at once", `C:\work\shop`, typed("kept"))
	write(time.Hour, "left at once", bank, typed("<command-name>/exit</command-name>"))
	write(3*time.Hour, "folder gone", `C:\work\shop`, typed("kept"))
	write(time.Hour, "folder gone", filepath.Join(bank, "deleted"), typed("new"))

	found, err := lister.Past(t.Context(), `C:\work\shop`)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, one := range found {
		got = append(got, one.ID)
	}
	if want := []string{"abc", "left at once", "folder gone"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestPastConversationCutInALongTurn(t *testing.T) {
	output := strings.Repeat(`{"type":"progress","data":"`+strings.Repeat("x", 1000)+`"}`+"\n", 1100)
	lister, _ := listerWith(t, inFolder(`C:\work\shop`), titled("ai-title", "aiTitle", "far"), output, typed("typed meanwhile"))
	one, err := lister.PastOne(t.Context(), `C:\work\shop`, "abc")
	if err != nil || one.Title != "far" {
		t.Errorf("got %+v, %v", one, err)
	}
}
