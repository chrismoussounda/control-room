package checks

import (
	"context"
	"fmt"
	"os/exec"
	"syscall"
)

// Go would quote the line as an argument, which cmd reads otherwise.
func shell(ctx context.Context, line string) *exec.Cmd {
	command := exec.CommandContext(ctx, "cmd.exe")
	command.SysProcAttr = &syscall.SysProcAttr{CmdLine: `cmd.exe /d /s /c "` + line + `"`}
	return command
}

// A junction needs no right that a symbolic link does.
func link(ctx context.Context, from, to string) error {
	if words, err := shell(ctx, fmt.Sprintf(`mklink /J "%s" "%s"`, to, from)).CombinedOutput(); err != nil {
		return fmt.Errorf("%v: %s", err, words) //nolint:errorlint // as git.Failure
	}
	return nil
}
