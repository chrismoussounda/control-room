package session

import (
	"os"
	"testing"
)

const firstProcess = 1

func TestAliveComparesTheStartOfTheProcess(t *testing.T) {
	start := Start(os.Getpid())
	if start == "" || !Alive(os.Getpid(), start) {
		t.Errorf("the test process, started at %q, is reported dead", start)
	}
	if Alive(os.Getpid(), "1") {
		t.Error("a pid with another start is reported alive")
	}
}

func TestAliveIsFalseForTheProcessOfAnotherUser(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root may signal every process")
	}
	if Alive(firstProcess, "") {
		t.Error("the first process of the machine is taken for a session")
	}
}
