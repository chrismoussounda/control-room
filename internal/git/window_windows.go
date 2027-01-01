package git

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

// The agent has no console: Windows would open one for each command it runs.
func WithoutWindow(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
}
