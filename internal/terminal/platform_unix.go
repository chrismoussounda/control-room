//go:build !windows

package terminal

import (
	"os"
	"syscall"
)

// The process leads its own session, which makes its pid the id of its process group.

// Closing the pseudo-terminal does not hang up while a read on it is in flight, so the session is
// told directly.
func hangUp(process *os.Process) {
	_ = syscall.Kill(-process.Pid, syscall.SIGHUP)
}

func killTree(process *os.Process) {
	_ = syscall.Kill(-process.Pid, syscall.SIGKILL)
}
