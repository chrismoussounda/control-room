package checks

import (
	"context"
	"fmt"
	"os/exec"
	"syscall"
)

// shell gives cmd.exe the line as it is written: Go would quote it as an argument, which cmd reads otherwise.
func shell(ctx context.Context, line string) *exec.Cmd {
	command := exec.CommandContext(ctx, "cmd.exe")
	command.SysProcAttr = &syscall.SysProcAttr{CmdLine: `cmd.exe /d /s /c "` + line + `"`}
	return command
}

// link makes a junction, which needs no right that a symbolic link does.
func link(ctx context.Context, from, to string) error {
	if words, err := shell(ctx, fmt.Sprintf(`mklink /J "%s" "%s"`, to, from)).CombinedOutput(); err != nil {
		return fmt.Errorf("%v: %s", err, words) //nolint:errorlint // as git.Failure
	}
	return nil
}
