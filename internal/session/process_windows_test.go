package session

import (
	"os"
	"testing"

	"golang.org/x/sys/windows"
)

const systemProcess = 4

func TestAliveIsFalseForAnotherStartTime(t *testing.T) {
	if Alive(os.Getpid(), "1") {
		t.Error("a pid with another start time is reported alive")
	}
}

func TestAliveIsFalseForAProtectedProcessWithAnotherStartTime(t *testing.T) {
	if Alive(systemProcess, "1") {
		t.Error("the System process is taken for a session")
	}
}

func TestAliveIsFalseForAProcessThatCannotBeOpened(t *testing.T) {
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, systemProcess)
	if err == nil {
		windows.CloseHandle(handle) //nolint:errcheck
		t.Skip("this account can open the System process (elevated, as on CI runners)")
	}
	if Alive(systemProcess, "") {
		t.Error("a process that cannot be opened is reported alive")
	}
}

func TestAliveForTheStartTimeOfTheProcess(t *testing.T) {
	start := Start(os.Getpid())
	if start == "" || !Alive(os.Getpid(), start) {
		t.Errorf("the test process, started at %q, is reported dead", start)
	}
}
