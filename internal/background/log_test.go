package background

import (
	"bytes"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const runEnv = "REGIE_BACKGROUND_TEST"

// LogBeside takes over the output of its whole process, so each run is a process of its own.
func TestMain(m *testing.M) {
	path := os.Getenv(runEnv)
	if path == "" {
		os.Exit(m.Run())
	}
	if err := LogBeside(path); err != nil {
		os.Exit(3)
	}
	fmt.Println("printed")
	slog.Error("logged")
	panic("crashed")
}

func run(t *testing.T, path string) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), os.Args[0])
	cmd.Env = append(os.Environ(), runEnv+"="+path)
	if err := cmd.Run(); err == nil || cmd.ProcessState.ExitCode() != 2 {
		t.Fatalf("the run ended with %v", err)
	}
	said, err := os.ReadFile(path + ".log")
	if err != nil {
		t.Fatal(err)
	}
	return string(said)
}

func TestLogBesideKeepsEverythingEvenACrash(t *testing.T) {
	config := filepath.Join(t.TempDir(), "regie", "agent.json")
	run(t, config)
	said := run(t, config)
	for _, part := range []string{"--- started ", "printed", "logged", "panic: crashed"} {
		if strings.Count(said, part) != 2 {
			t.Errorf("%q is not there once for each run:\n%s", part, said)
		}
	}
}

func TestALongLogIsPutAside(t *testing.T) {
	config := filepath.Join(t.TempDir(), "agent.json")
	long := bytes.Repeat([]byte("x"), logLimit+1)
	if err := os.WriteFile(config+".log", long, 0o600); err != nil {
		t.Fatal(err)
	}
	if said := run(t, config); strings.Contains(said, "xx") || !strings.Contains(said, "printed") {
		t.Errorf("new log: %.80q", said)
	}
	if old, err := os.ReadFile(config + ".log.old"); err != nil || !bytes.Equal(old, long) {
		t.Errorf("old log: %d bytes, %v", len(old), err)
	}
}

func TestALogThatCannotBePutAsideGrowsOn(t *testing.T) {
	config := filepath.Join(t.TempDir(), "agent.json")
	if err := os.WriteFile(config+".log", bytes.Repeat([]byte("x"), logLimit+1), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(config+".log.old", "taken"), 0o700); err != nil {
		t.Fatal(err)
	}
	if said := run(t, config); !strings.Contains(said, "could not be put aside") || !strings.Contains(said, "printed") {
		t.Errorf("log ends with %q", said[max(0, len(said)-300):])
	}
}
