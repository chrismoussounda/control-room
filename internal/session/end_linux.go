package session

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"golang.org/x/sys/unix"

	"github.com/chrismoussounda/control-room/internal/proc"
)

const endPollMillis = 50

// End ends the process of a session, and only it: its children may be servers the user wants to keep,
// which Claude Code would end itself if it were asked to leave instead of killed.
func End(ctx context.Context, pid int, procStart string) error {
	if pid <= 0 {
		return ErrNotOpen
	}
	handle, err := unix.PidfdOpen(pid, 0)
	if errors.Is(err, unix.ESRCH) {
		return ErrNotOpen
	}
	if err != nil {
		return fmt.Errorf("open the process of the session: %w", err)
	}
	defer unix.Close(handle) //nolint:errcheck

	// Read after the handle is open: a process that started when the session did had the pid by then,
	// so it is the one the handle holds.
	stat, err := proc.Read(pid)
	if err != nil || stat.Ended() || strconv.FormatUint(stat.Start, 10) != procStart {
		return ErrNotOpen
	}
	if err := unix.PidfdSendSignal(handle, unix.SIGKILL, nil, 0); err != nil && !errors.Is(err, unix.ESRCH) {
		return fmt.Errorf("end the process of the session: %w", err)
	}
	for {
		// The handle becomes readable when the process has ended.
		ready, err := unix.Poll([]unix.PollFd{{Fd: int32(handle), Events: unix.POLLIN}}, endPollMillis) //nolint:gosec // file descriptors are small
		if err != nil && !errors.Is(err, unix.EINTR) {
			return fmt.Errorf("wait for the process of the session: %w", err)
		}
		if ready > 0 {
			return nil
		}
		if ctx.Err() != nil {
			return ErrStillRunning
		}
	}
}
