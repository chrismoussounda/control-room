//go:build !windows

package checks

import (
	"context"
	"os"
	"os/exec"
)

func shell(ctx context.Context, line string) *exec.Cmd {
	return exec.CommandContext(ctx, "sh", "-c", line) //nolint:gosec // the project's own command
}

func link(_ context.Context, from, to string) error { return os.Symlink(from, to) }
