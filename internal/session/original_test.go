package session

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func link(t *testing.T, target, at string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		// A junction, unlike a symbolic link, needs no right that a normal account lacks.
		if out, err := exec.CommandContext(t.Context(), "cmd", "/c", "mklink", "/J", at, target).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		return
	}
	if err := os.Symlink(target, at); err != nil {
		t.Fatal(err)
	}
}

func openSession(t *testing.T, profileDir string, pid int, cwd string, updated int) {
	t.Helper()
	record := fmt.Sprintf(`{"pid":%d,"sessionId":"abc","cwd":%q,"status":"busy","procStart":"9","statusUpdatedAt":%d}`, pid, cwd, updated)
	path := filepath.Join(profileDir, "sessions", fmt.Sprintf("%d.json", pid))
	if err := os.WriteFile(path, []byte(record), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestOriginalIsResumedWhereItsTranscriptIs(t *testing.T) {
	at := func(cwd string) string { return fmt.Sprintf(`{"type":"user","cwd":%q}`, cwd) }
	tests := []struct {
		name, cwd, want string
		lines           []string
	}{
		{"still in its folder", `C:\work\shop`, `C:\work\shop`, nil},
		{"moved to another folder", `C:\work\shop\api`, `C:\work\shop`, []string{at(`C:\elsewhere`), at(`C:\work\shop`)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lister, _ := listerWith(t, append(tt.lines, typed("last"))...)
			lister.Alive = func(int, string) bool { return true }
			openSession(t, filepath.Join(lister.Home, ".claude-1"), 7, tt.cwd, 1)

			got, err := lister.Original(t.Context(), "abc")
			if err != nil {
				t.Fatal(err)
			}
			want := Original{ID: "abc", Profile: "claude-1", PID: 7, ProcStart: "9", Status: StatusBusy, StatusSince: time.UnixMilli(1).UTC(), ResumeDir: tt.want}
			if got != want {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestIsProjectOf(t *testing.T) {
	long := `C:\` + strings.Repeat("d", 250)
	tests := []struct {
		project, dir string
		want         bool
	}{
		{"C--work-my-shop", `C:\work\my.shop`, true},
		{"c--work-my-shop", `C:\work\my shop`, true},
		{"C--work-caf-", `C:\work\café`, true},
		{"C--work---", `C:\work\🎨`, true},
		{"C--work-shop", `C:\work`, false},
		{"C--" + strings.Repeat("d", 197) + "-1x2y3z", long, true},
		{"C--" + strings.Repeat("e", 197) + "-1x2y3z", long, false},
		{"C--ddd", long, false},
	}
	for _, tt := range tests {
		if got := isProjectOf(tt.project, tt.dir); got != tt.want {
			t.Errorf("%q of %q: %t", tt.project, tt.dir, got)
		}
	}
}

func TestOriginalThatClaudeWouldNotFindAgain(t *testing.T) {
	lister, path := listerWith(t, typed("one"))
	lister.Alive = func(int, string) bool { return true }
	openSession(t, filepath.Join(lister.Home, ".claude-1"), 7, `C:\gone`, 1)
	if got, err := lister.Original(t.Context(), "abc"); !errors.Is(err, ErrNotResumable) {
		t.Errorf("folder unknown: %+v, %v", got, err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if got, err := lister.Original(t.Context(), "abc"); !errors.Is(err, ErrNotResumable) {
		t.Errorf("nothing said yet: %+v, %v", got, err)
	}
}

func TestOriginalOfProfilesThatShareTheirSessions(t *testing.T) {
	lister, path := listerWith(t, typed("one"))
	lister.Alive = func(int, string) bool { return true }
	openSession(t, filepath.Join(lister.Home, ".claude-1"), 7, `C:\work\shop`, 1)
	second := filepath.Join(lister.Home, ".claude-2")
	if err := os.MkdirAll(second, 0o750); err != nil {
		t.Fatal(err)
	}
	link(t, filepath.Join(lister.Home, ".claude-1", "sessions"), filepath.Join(second, "sessions"))
	if got, err := lister.Original(t.Context(), "abc"); err != nil || got.Profile != "claude-1" {
		t.Errorf("got %+v, %v, want the profile that holds the transcript", got, err)
	}
	writeTranscript(t, second, "C--work-shop", "def", typed("said under the second"))
	if got := texts(must(t)(lister.LatestMessages(Conversation{Session: "def"}))); got != "said under the second" {
		t.Errorf("conversation of the second profile: %q", got)
	}
	if err := os.RemoveAll(filepath.Join(second, "projects")); err != nil {
		t.Fatal(err)
	}
	link(t, filepath.Join(lister.Home, ".claude-1", "projects"), filepath.Join(second, "projects"))
	if got, err := lister.Original(t.Context(), "abc"); !errors.Is(err, ErrNotResumable) || got.PID != 7 {
		t.Errorf("transcripts shared too: %+v, %v", got, err)
	}

	page := must(t)(lister.LatestMessages(Conversation{Session: "abc"}))
	for i := range 20 {
		appendTo(t, path, typed("more")+"\n")
		next := must(t)(lister.MessagesAfter(Conversation{Session: "abc"}, Position{page.Transcript, page.To}))
		if next.Reset {
			t.Fatalf("read %d: the shared file changed its name", i)
		}
		page = next
	}
}

func TestOriginalAmongSeveralProcesses(t *testing.T) {
	lister, _ := listerWith(t, typed("one"))
	lister.Alive = func(int, string) bool { return true }
	for pid, updated := range map[int]int{1: 10, 2: 30, 3: 20} {
		openSession(t, filepath.Join(lister.Home, ".claude-1"), pid, `C:\work\shop`, updated)
	}
	if got, err := lister.Original(t.Context(), "abc"); err != nil || got.PID != 2 {
		t.Errorf("got %+v, %v, want the one heard of last", got, err)
	}
	lister.TerminalOf = func(pid int) string { return map[int]string{1: "t1"}[pid] }
	if got, err := lister.Original(t.Context(), "abc"); err != nil || got.PID != 1 || got.TerminalID != "t1" {
		t.Errorf("got %+v, %v, want the one in a terminal", got, err)
	}
}

func TestOriginalOfAClosedSession(t *testing.T) {
	lister, _ := listerWith(t, typed("one"))
	lister.Alive = func(int, string) bool { return false }
	openSession(t, filepath.Join(lister.Home, ".claude-1"), 7, "/work", 1)
	if _, err := lister.Original(t.Context(), "abc"); !errors.Is(err, ErrNotOpen) {
		t.Errorf("got %v, want ErrNotOpen", err)
	}
}
