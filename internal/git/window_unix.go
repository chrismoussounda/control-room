//go:build !windows

package git

import "os/exec"

func withoutWindow(*exec.Cmd) {}
