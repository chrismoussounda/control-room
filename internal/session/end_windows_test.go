package session

import (
	"errors"
	"os/exec"
	"strconv"
	"testing"

	"golang.org/x/sys/windows"
)

func startedAt(t *testing.T, pid int) string {
	t.Helper()
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(handle) //nolint:errcheck
	var creation, exit, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(handle, &creation, &exit, &kernel, &user); err != nil {
		t.Fatal(err)
	}
	return strconv.FormatUint(uint64(creation.HighDateTime)<<32|uint64(creation.LowDateTime), 10)
}

func TestEndEndsOnlyTheProcessThatWasMeant(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), "ping", "-n", "60", "127.0.0.1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Wait()         //nolint:errcheck
	defer cmd.Process.Kill() //nolint:errcheck
	pid := cmd.Process.Pid
	start := startedAt(t, pid)

	for _, wrong := range []string{"1", ""} {
		if err := End(t.Context(), pid, wrong); !errors.Is(err, ErrNotOpen) || !Alive(pid, start) {
			t.Fatalf("start %q: %v, alive %t", wrong, err, Alive(pid, start))
		}
	}
	if err := End(t.Context(), pid, start); err != nil || Alive(pid, start) {
		t.Errorf("end: %v, alive %t", err, Alive(pid, start))
	}
}
