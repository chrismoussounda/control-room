//go:build !windows

package approvals

import "os/exec"

func withoutWindow(*exec.Cmd) {}
