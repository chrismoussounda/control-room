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

func TestAliveIsFalseForAProtectedProcess(t *testing.T) {
	const systemProcess = 4
	for _, procStart := range []string{"", "1"} {
		if Alive(systemProcess, procStart) {
			t.Errorf("the System process is taken for a session (procStart %q)", procStart)
		}
	}
}
