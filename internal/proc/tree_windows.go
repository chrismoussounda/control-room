package proc

import (
	"os/exec"
	"strconv"
	"syscall"
)

// EndTree ends what the command started with it: claude.cmd alone would leave Claude Code running.
func EndTree(cmd *exec.Cmd) {
	cmd.Cancel = func() error {
		end := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)) //nolint:gosec,noctx // a number, and the context is over
		end.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if end.Run() == nil {
			return nil
		}
		return cmd.Process.Kill()
	}
}
