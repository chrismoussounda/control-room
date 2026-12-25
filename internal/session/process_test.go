package session

import (
	"os"
	"os/exec"
	"testing"
)

func TestAliveForTheRunningProcess(t *testing.T) {
	if !Alive(os.Getpid(), "") {
		t.Error("the test process is reported dead")
	}
}

func TestAliveIsFalseAfterExit(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	if Alive(cmd.Process.Pid, "") {
		t.Error("an exited process is reported alive")
	}
}

func TestAliveRejectsInvalidPids(t *testing.T) {
	for _, pid := range []int{0, -1} {
		if Alive(pid, "") {
			t.Errorf("pid %d is reported alive", pid)
		}
	}
}
