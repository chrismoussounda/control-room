package approvals

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

// The agent has no console, so Windows would open one for each git command.
func withoutWindow(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
}
