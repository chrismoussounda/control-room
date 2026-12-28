package session

import (
	"strconv"
	"syscall"

	"github.com/chrismoussounda/control-room/internal/proc"
)

// Alive also compares procStart, because pids are used again.
func Alive(pid int, procStart string) bool {
	// A refusal (EPERM) means the pid belongs to another user, so it is not this user's session.
	if pid <= 0 || syscall.Kill(pid, 0) != nil {
		return false
	}
	stat, err := proc.Read(pid)
	if err != nil || stat.Ended() {
		return false
	}
	return procStart == "" || strconv.FormatUint(stat.Start, 10) == procStart
}

// Start is the procStart that Alive compares, empty when the process cannot be read.
func Start(pid int) string {
	stat, err := proc.Read(pid)
	if err != nil {
		return ""
	}
	return strconv.FormatUint(stat.Start, 10)
}
