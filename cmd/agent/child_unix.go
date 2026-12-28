//go:build !windows

package main

import (
	"context"
	"os"
	"strings"
	"syscall"
)

func endWithThisProcess() (letGo func(), err error) { return func() {}, nil }

// askToEnd leaves Ctrl+C alone: the terminal sent it to the command too, which is given the time to end.
func askToEnd(ctx context.Context, process *os.Process) error {
	if strings.HasPrefix(context.Cause(ctx).Error(), os.Interrupt.String()) {
		return os.ErrProcessDone
	}
	return process.Signal(syscall.SIGTERM)
}
