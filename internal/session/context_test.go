package session

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeTranscript(t *testing.T, profileDir, project, sessionID string, lines ...string) string {
	t.Helper()
	dir := filepath.Join(profileDir, "projects", project)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, sessionID+".jsonl")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func answer(input, created, read int, sidechain bool) string {
	return fmt.Sprintf(`{"type":"assistant","isSidechain":%t,"message":{"usage":{"input_tokens":%d,`+
		`"cache_creation_input_tokens":%d,"cache_read_input_tokens":%d,"output_tokens":900}}}`,
		sidechain, input, created, read)
}

func compaction(postTokens int) string {
	return fmt.Sprintf(`{"type":"system","subtype":"compact_boundary","isSidechain":false,`+
		`"compactMetadata":{"trigger":"auto","preTokens":306031,"postTokens":%d}}`, postTokens)
}

func megabyteLine() string {
	return `{"type":"api-request-blob","data":"` + strings.Repeat("x", 1<<20) + `"}`
}

func TestContextTokens(t *testing.T) {
	tests := []struct {
		name  string
		lines []string
		want  int
	}{
		{"sums the input side of the last answer",
			[]string{answer(10, 200, 3000, false), `{"type":"user"}`, answer(4, 413, 176292, false)}, 176709},
		{"ignores subagent answers",
			[]string{answer(4, 413, 176292, false), answer(1, 2, 3, true)}, 176709},
		{"skips lines that are not JSON",
			[]string{answer(4, 413, 176292, false), `{"type":"assi`}, 176709},
		{"no answer yet", []string{`{"type":"user"}`}, 0},
		{"takes the size after a compaction until the next answer",
			[]string{answer(4, 413, 306031, false), compaction(29639), `{"type":"user"}`}, 29639},
		{"takes the answer that follows a compaction",
			[]string{answer(4, 413, 306031, false), compaction(29639), answer(5, 100, 31000, false)}, 31105},
		{"is unknown after a compaction that gives no size",
			[]string{answer(4, 413, 306031, false), compaction(0)}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			profileDir := t.TempDir()
			writeTranscript(t, profileDir, "C--work-shop", "abc", tt.lines...)
			if got := ContextTokens(profileDir, "abc"); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestContextTokensWithoutTranscript(t *testing.T) {
	if got := ContextTokens(t.TempDir(), "abc"); got != 0 {
		t.Errorf("got %d, want 0", got)
	}
}

func TestContextTokensRejectsIDsThatLeaveTheProjectFolder(t *testing.T) {
	profileDir := t.TempDir()
	writeTranscript(t, profileDir, "C--work-shop", "abc", answer(4, 0, 1000, false))

	for _, id := range []string{"", "../C--work-shop/abc", `..\C--work-shop\abc`, "C--work-shop/abc"} {
		if got := ContextTokens(filepath.Join(profileDir, "projects"), id); got != 0 {
			t.Errorf("id %q: got %d, want 0", id, got)
		}
	}
}

func TestContextTokensReadsTheNewestTranscript(t *testing.T) {
	profileDir := t.TempDir()
	stale := writeTranscript(t, profileDir, "A-first-folder", "abc", answer(1, 0, 1000, false))
	writeTranscript(t, profileDir, "B-second-folder", "abc", answer(2, 0, 2000, false))
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(stale, old, old); err != nil {
		t.Fatal(err)
	}

	if got := ContextTokens(profileDir, "abc"); got != 2002 {
		t.Errorf("got %d, want 2002 from the newest transcript", got)
	}
}

func TestContextTokensLooksFurtherBackWhenTheEndHoldsNoAnswer(t *testing.T) {
	profileDir := t.TempDir()
	lines := []string{answer(7, 0, 50000, false)}
	for range 5 {
		lines = append(lines, megabyteLine())
	}
	writeTranscript(t, profileDir, "C--work-shop", "abc", lines...)

	if got := ContextTokens(profileDir, "abc"); got != 50007 {
		t.Errorf("got %d, want 50007", got)
	}
}

func TestReadTailReturnsOnlyTheEnd(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(path, []byte("0123456789"), 0o600); err != nil {
		t.Fatal(err)
	}

	tail, err := readTail(path, 4)
	if err != nil {
		t.Fatal(err)
	}
	if string(tail) != "6789" {
		t.Errorf("got %q, want the last 4 bytes", tail)
	}

	whole, err := readTail(path, 100)
	if err != nil {
		t.Fatal(err)
	}
	if string(whole) != "0123456789" {
		t.Errorf("got %q, want the whole file", whole)
	}
}
