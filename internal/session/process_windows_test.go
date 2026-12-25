package session

import (
	"os"
	"testing"
)

func TestAliveIsFalseForAnotherStartTime(t *testing.T) {
	if Alive(os.Getpid(), "1") {
		t.Error("a pid with another start time is reported alive")
	}
}

func TestAliveIsFalseForAProtectedProcessWithAnotherStartTime(t *testing.T) {
	const systemProcess = 4
	if Alive(systemProcess, "1") {
		t.Error("the System process is taken for a session")
	}
}
