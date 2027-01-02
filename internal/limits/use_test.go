package limits

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTheStatusLineKeepsTheUseOfItsSession(t *testing.T) {
	home := t.TempDir()
	first, second := filepath.Join(home, ".claude"), filepath.Join(home, ".claude-2")
	for _, dir := range []string{first, second} {
		if err := os.Mkdir(dir, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	tell := func(dir, tokens string, at time.Time) {
		t.Helper()
		input := `{"session_id":"abc","model":{"display_name":"Opus"},"effort":{"level":"high"},
			"context_window":{"total_input_tokens":` + tokens + `,"context_window_size":200000},"prompt_cache":{"expires_at":1798415400}}`
		if _, err := StatusLine(dir, strings.NewReader(input), 150000, at); err != nil {
			t.Fatal(err)
		}
	}
	dirs := []string{first, second}
	tell(first, "0", now)
	if _, err := ReadUse(dirs, "abc"); !errors.Is(err, ErrNoUse) {
		t.Errorf("before the first answer: %v", err)
	}
	tell(first, "50000", now)
	tell(second, "60000", now.Add(time.Minute))
	use, err := ReadUse(dirs, "abc")
	if err != nil {
		t.Fatal(err)
	}
	if use.CacheUntil == nil || !use.CacheUntil.Equal(time.Unix(1798415400, 0)) {
		t.Errorf("cache until %v", use.CacheUntil)
	}
	use.CacheUntil = nil
	want := SessionUse{Profile: "claude-2", Model: "Opus", Effort: "high", Tokens: 60000, Window: 200000, HandoffAt: 150000, At: now.Add(time.Minute)}
	if use != want {
		t.Errorf("got %+v, want %+v", use, want)
	}
	if _, err := ReadUse(dirs, "../abc"); !errors.Is(err, ErrNoUse) {
		t.Errorf("a path: %v", err)
	}
}

func TestOldUsesAreDropped(t *testing.T) {
	dir := t.TempDir()
	if err := KeepUse(dir, "old", SessionUse{Tokens: 1}, now); err != nil {
		t.Fatal(err)
	}
	old := now.Add(-usesKept - time.Hour)
	if err := os.Chtimes(usePath(dir, "old"), old, old); err != nil {
		t.Fatal(err)
	}
	if err := KeepUse(dir, "new", SessionUse{Tokens: 1}, now); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadUse([]string{dir}, "old"); !errors.Is(err, ErrNoUse) {
		t.Errorf("got %v", err)
	}
}
