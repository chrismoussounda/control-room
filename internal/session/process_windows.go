package session

import (
	"errors"
	"math"
	"strconv"

	"golang.org/x/sys/windows"
)

const stillActive = 259

// Alive also compares procStart, the process creation time as a FILETIME, because Windows reuses pids.
func Alive(pid int, procStart string) bool {
	if pid <= 0 || int64(pid) > math.MaxUint32 {
		return false
	}
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		// The user can always open their own process, so a refusal next to a start time means the pid was reused.
		return procStart == "" && errors.Is(err, windows.ERROR_ACCESS_DENIED)
	}
	defer windows.CloseHandle(handle) //nolint:errcheck

	var exitCode uint32
	if windows.GetExitCodeProcess(handle, &exitCode) != nil || exitCode != stillActive {
		return false
	}
	if procStart == "" {
		return true
	}
	var creation, exit, kernel, user windows.Filetime
	if windows.GetProcessTimes(handle, &creation, &exit, &kernel, &user) != nil {
		return false
	}
	started := uint64(creation.HighDateTime)<<32 | uint64(creation.LowDateTime)
	return strconv.FormatUint(started, 10) == procStart
}
