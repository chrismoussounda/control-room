//go:build !windows && !linux

package session

import "syscall"

// A refusal (EPERM) means the pid belongs to another user, so it is not this user's session.
func Alive(pid int, _ string) bool {
	return pid > 0 && syscall.Kill(pid, 0) == nil
}

// Start is empty: Alive does not compare it here.
func Start(int) string { return "" }
