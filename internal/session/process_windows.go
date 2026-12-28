package session

import (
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
		// The user can always open their own process, so a refusal means the pid now belongs to something else.
		return false
	}
	defer windows.CloseHandle(handle) //nolint:errcheck

	var exitCode uint32
	if windows.GetExitCodeProcess(handle, &exitCode) != nil || exitCode != stillActive {
		return false
	}
	if procStart == "" {
		return true
	}
	return startOf(handle) == procStart
}

// Start is the procStart that Alive compares, empty when the process cannot be read.
func Start(pid int) string {
	if pid <= 0 || int64(pid) > math.MaxUint32 {
		return ""
	}
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(handle) //nolint:errcheck
	return startOf(handle)
}

func startOf(handle windows.Handle) string {
	var creation, exit, kernel, user windows.Filetime
	if windows.GetProcessTimes(handle, &creation, &exit, &kernel, &user) != nil {
		return ""
	}
	return strconv.FormatUint(uint64(creation.HighDateTime)<<32|uint64(creation.LowDateTime), 10)
}
