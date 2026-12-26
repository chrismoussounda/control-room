//go:build !windows

package terminal

import "golang.org/x/sys/unix"

// A terminal's process leads its own session, which everything started in it belongs to.
func lineage(pid int) []int {
	leader, err := unix.Getsid(pid)
	if err != nil {
		return nil
	}
	return []int{leader}
}
