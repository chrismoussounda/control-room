package git

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLinesStopsGitAndKeepsTheStartOfALongLine(t *testing.T) {
	folder := t.TempDir()
	if _, err := Output(t.Context(), folder, "init", "-q"); err != nil {
		t.Fatal(err)
	}
	text := strings.Repeat("x", 3<<20) + "\n" + strings.Repeat("x\n", 1<<20)
	if err := os.WriteFile(filepath.Join(folder, "long.txt"), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	at, lengths := time.Now(), []int{}
	_, err := Lines(t.Context(), folder, func(line string) bool {
		lengths = append(lengths, len(line))
		return len(lengths) < 3
	}, "grep", "--untracked", "-h", "-e", "x")
	if err != nil || len(lengths) != 3 || lengths[0] != lineKept || lengths[1] != 1 || time.Since(at) > 10*time.Second {
		t.Errorf("%v in %v, %v", lengths, time.Since(at), err)
	}
	var failed Failure
	if _, err := Lines(t.Context(), folder, func(string) bool { return true }, "grep", "--untracked", "-e", "nowhere"); !errors.As(err, &failed) || failed.Code != 1 {
		t.Errorf("nothing found: %v", err)
	}
	if words, err := Lines(t.Context(), folder, func(string) bool { return true }, "init", "-b", "other"); err != nil || words == "" {
		t.Errorf("a complaint of a command that ends well: %q, %v", words, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Lines(ctx, folder, func(string) bool { return true }, "grep", "--untracked", "-e", "x"); !errors.Is(err, context.Canceled) {
		t.Errorf("stopped by the caller: %v", err)
	}
}
