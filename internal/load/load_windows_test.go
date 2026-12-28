package load

import (
	"os"
	"os/exec"
	"testing"
)

func TestReadThisMachine(t *testing.T) {
	child := exec.CommandContext(t.Context(), "cmd.exe", "/c", "pause")
	child.Env = append(os.Environ(), "CLAUDE_CODE_SESSION_ID=named", "CLAUDE_PID=4242")
	stdin, err := child.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = stdin.Close()
		_ = child.Wait()
	}()

	if id, pid := sessionOf(uint32(child.Process.Pid)); id != "named" || pid != 4242 { //nolint:gosec // pids are 32 bits
		t.Errorf("the child names session %q, pid %d", id, pid)
	}

	parent := os.Getppid()
	got, err := Read(t.TempDir(), map[int]string{parent: "runner"})
	if err != nil {
		t.Fatal(err)
	}
	for name, room := range map[string]Room{"memory": got.Memory, "disk": got.Disk} {
		if room.Free == 0 || room.Free >= room.Total {
			t.Errorf("%s: %+v", name, room)
		}
	}
	running, err := processes()
	if err != nil {
		t.Fatal(err)
	}
	// As seen by an agent that is not this test, whose own programs count for nobody.
	sessions := bySession(running, map[int]string{parent: "runner"}, 0)
	if len(sessions) != 1 || sessions[0].ID != "runner" || sessions[0].Memory == 0 || sessions[0].Program == "" {
		t.Errorf("sessions: %+v", sessions)
	}
}
