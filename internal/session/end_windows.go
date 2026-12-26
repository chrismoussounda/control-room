package session

import (
	"context"
	"fmt"
	"math"
	"strconv"

	"golang.org/x/sys/windows"
)

const endPollMillis = 50

// End ends the process of a session, and only it: its children may be servers the user wants to keep.
func End(ctx context.Context, pid int, procStart string) error {
	if pid <= 0 || int64(pid) > math.MaxUint32 {
		return ErrNotOpen
	}
	handle, err := windows.OpenProcess(
		windows.PROCESS_TERMINATE|windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		return fmt.Errorf("open the process of the session: %w", err)
	}
	defer windows.CloseHandle(handle) //nolint:errcheck

	// The open handle keeps the pid from being reused between this check and the end.
	var creation, exit, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(handle, &creation, &exit, &kernel, &user); err != nil {
		return fmt.Errorf("check the process of the session: %w", err)
	}
	started := uint64(creation.HighDateTime)<<32 | uint64(creation.LowDateTime)
	if strconv.FormatUint(started, 10) != procStart {
		return ErrNotOpen
	}
	if err := windows.TerminateProcess(handle, 1); err != nil {
		return fmt.Errorf("end the process of the session: %w", err)
	}
	for {
		event, err := windows.WaitForSingleObject(handle, endPollMillis)
		if err != nil {
			return fmt.Errorf("wait for the process of the session: %w", err)
		}
		if event == windows.WAIT_OBJECT_0 {
			return nil
		}
		if ctx.Err() != nil {
			return ErrStillRunning
		}
	}
}
