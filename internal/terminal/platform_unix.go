//go:build !windows

package terminal

import (
	"os"
	"strings"
	"syscall"
)

// The process leads its own session, which makes its pid the id of its process group.

// Closing the pseudo-terminal does not hang up while a read on it is in flight, so the session is
// told directly.
func hangUp(process *os.Process) {
	signalGroup(process, syscall.SIGHUP)
}

func killTree(process *os.Process) {
	signalGroup(process, syscall.SIGKILL)
}

// Once the process has been waited for, its pid can belong to another program.
func signalGroup(process *os.Process, signal syscall.Signal) {
	if process.Signal(syscall.Signal(0)) != nil {
		return
	}
	_ = syscall.Kill(-process.Pid, signal)
}

// The page is always xterm.js, whatever terminal the agent itself was started from, if any.
func terminalEnviron(environ []string) []string {
	if environ == nil {
		environ = os.Environ()
	}
	kept := make([]string, 0, len(environ)+2)
	for _, entry := range environ {
		if !strings.HasPrefix(entry, "TERM=") && !strings.HasPrefix(entry, "COLORTERM=") {
			kept = append(kept, entry)
		}
	}
	return append(kept, "TERM=xterm-256color", "COLORTERM=truecolor")
}

func startHeedingCtrlC(start func() error) error { return start() }
