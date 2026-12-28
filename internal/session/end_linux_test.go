package session

import (
	"errors"
	"os/exec"
	"testing"
)

func sleeper(t *testing.T) *exec.Cmd {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "sleep", "60")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	return cmd
}

func TestEndEndsOnlyTheProcessThatWasMeant(t *testing.T) {
	pid := sleeper(t).Process.Pid
	start := Start(pid)
	for _, wrong := range []string{"1", ""} {
		if err := End(t.Context(), pid, wrong); !errors.Is(err, ErrNotOpen) || !Alive(pid, start) {
			t.Fatalf("start %q: %v, alive %t", wrong, err, Alive(pid, start))
		}
	}
	// Nobody has asked for its exit code yet, so its pid is still there.
	if err := End(t.Context(), pid, start); err != nil || Alive(pid, start) {
		t.Errorf("end: %v, alive %t", err, Alive(pid, start))
	}
	if err := End(t.Context(), pid, start); !errors.Is(err, ErrNotOpen) {
		t.Errorf("end once more: %v, want ErrNotOpen", err)
	}
}
