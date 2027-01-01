//go:build !windows

package git

import "os/exec"

func WithoutWindow(*exec.Cmd) {}
