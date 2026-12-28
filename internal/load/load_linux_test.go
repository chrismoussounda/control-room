package load

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestReadThisMachine(t *testing.T) {
	child := exec.CommandContext(t.Context(), "sh", "-c", "echo; read line")
	child.Env = append(os.Environ(), "CLAUDE_CODE_SESSION_ID=named", "CLAUDE_PID=4242")
	output, err := child.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := child.StdinPipe(); err != nil {
		t.Fatal(err)
	}
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = child.Process.Kill()
		_ = child.Wait()
	}()
	// For a moment after its start a program has no environment to read.
	if _, err := output.Read(make([]byte, 1)); err != nil {
		t.Fatal(err)
	}
	if id, pid := sessionOf(child.Process.Pid); id != "named" || pid != 4242 {
		t.Errorf("the child names session %q, pid %d", id, pid)
	}

	got, err := Read(t.TempDir(), nil)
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
	byPID := map[int]process{}
	for _, p := range running {
		byPID[p.pid] = p
	}
	own, started := byPID[os.Getpid()], byPID[child.Process.Pid]
	if own.memory == 0 || own.started == 0 || own.name != filepath.Base(os.Args[0]) {
		t.Errorf("this test: %+v", own)
	}
	if started.parent != os.Getpid() || started.session != "named" || started.started < own.started {
		t.Errorf("the child: %+v", started)
	}
}

func TestTheLimitsOfTheGroupsAbove(t *testing.T) {
	const mb = 1 << 20
	machine := Room{Free: 7000 * mb, Total: 12000 * mb}
	user := map[string]string{
		"user.slice/memory.max": "max", "user.slice/memory.current": "900000000000",
		"user.slice/user-1.slice/memory.max": "4194304000", "user.slice/user-1.slice/memory.current": "3145728000",
		"user.slice/user-1.slice/memory.stat":           "anon 1\ninactive_file 1048576000\nactive_file 524288000\n",
		"user.slice/user-1.slice/app.scope/memory.max":  "max",
		"user.slice/user-1.slice/app.scope/memory.high": "max",
	}
	with := func(name, value string) map[string]string {
		files := map[string]string{name: value}
		for other, text := range user {
			if other != name {
				files[other] = text
			}
		}
		return files
	}
	const own = "0::/user.slice/user-1.slice/app.scope\n"
	tests := []struct {
		name, own string
		files     map[string]string
		want      Room
	}{
		{"limit of the user", own, user, Room{Free: 2500 * mb, Total: 4000 * mb}},
		{"slowed down earlier", own, with("user.slice/user-1.slice/memory.high", "2097152000"), Room{Free: 500 * mb, Total: 2000 * mb}},
		{"over the limit", own, with("user.slice/user-1.slice/memory.current", "9145728000"), Room{Free: 0, Total: 4000 * mb}},
		{"limit above the machine", own, with("user.slice/user-1.slice/memory.max", "90000000000000"), machine},
		{"no group", "0::/\n", user, machine},
		{"container", "0::/\n", map[string]string{"memory.max": "4194304000", "memory.current": "1048576000"}, Room{Free: 3000 * mb, Total: 4000 * mb}},
		{"version 1", "4:memory:/user.slice/user-1.slice\n", user, machine},
	}
	for _, tt := range tests {
		root := t.TempDir()
		for name, text := range tt.files {
			path := filepath.Join(root, name)
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(text+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if got := withinGroups(machine, root, tt.own); got != tt.want {
			t.Errorf("%s: %+v, want %+v", tt.name, got, tt.want)
		}
	}
}
