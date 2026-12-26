package terminal

import (
	"os"
	"os/exec"
	"slices"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestCtrlCStopsACommandEvenWhenTheAgentWasStartedIgnoringIt(t *testing.T) {
	if ok, _, err := setConsoleCtrlHandler.Call(0, ctrlCIgnored); ok == 0 {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _, _ = setConsoleCtrlHandler.Call(0, ctrlCHeeded) })
	m := NewManager()
	defer m.CloseAll()
	term, err := m.Start(Spec{Title: "test", Command: "ping.exe", Args: []string{"-n", "60", "127.0.0.1"}})
	if err != nil {
		t.Fatal(err)
	}
	if !ignoresCtrlC() {
		t.Error("the agent no longer ignores Ctrl+C")
	}
	replay, output, detach := term.Attach()
	defer detach()
	readUntil(t, output, replay, "127.0.0.1")

	if err := term.Write([]byte("\x03")); err != nil {
		t.Fatal(err)
	}

	waitDone(t, term)
}

func TestAProgramInAWindowOfItsOwnIsInNoTerminal(t *testing.T) {
	child := exec.CommandContext(t.Context(), "ping.exe", "-n", "60", "127.0.0.1")
	child.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_CONSOLE, HideWindow: true}
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = child.Process.Kill(); _ = child.Wait() }()

	deadline := time.Now().Add(testTimeout)
	for len(lineage(child.Process.Pid)) != 1 {
		if time.Now().After(deadline) {
			t.Fatalf("lineage = %v, want the program alone", lineage(child.Process.Pid))
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestAProgramThatRunsAPseudoTerminalStaysInItsOwn(t *testing.T) {
	before := lineage(os.Getpid())
	sibling := exec.CommandContext(t.Context(), "ping.exe", "-n", "60", "127.0.0.1")
	if err := sibling.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sibling.Process.Kill(); _ = sibling.Wait() }()
	m := NewManager()
	defer m.CloseAll()
	term, err := m.Start(interactiveSpec())
	if err != nil {
		t.Fatal(err)
	}

	_, hosts := processes()
	if len(hosts[os.Getpid()]) == 0 {
		t.Fatal("the pseudo-terminal has no console host")
	}
	if got := lineage(os.Getpid()); !slices.Equal(got, before) || len(got) < 2 {
		t.Errorf("lineage = %v, want %v", got, before)
	}
	outside := append([]int{sibling.Process.Pid}, before...)
	if got := lineage(sibling.Process.Pid); !slices.Equal(got, outside) {
		t.Errorf("lineage beside the pseudo-terminal = %v, want %v", got, outside)
	}
	inner := term.cmd.Process.Pid
	if got, want := lineage(inner), []int{inner, os.Getpid()}; !slices.Equal(got, want) {
		t.Errorf("lineage inside the pseudo-terminal = %v, want %v", got, want)
	}
}
