package terminal

import (
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// lineage is pid followed by its ancestors, as far as they share one console.
func lineage(pid int) []int {
	parents, consoleHosts := processes()
	line := []int{pid}
	started, known := startTime(pid)
	var childStarted int64
	for known && !leavesConsole(started, consoleHosts[pid], childStarted) {
		parent, found := parents[pid]
		if !found {
			break
		}
		parentStarted, alive := startTime(parent)
		// Windows keeps the pid of a parent that has gone and gives it to another program.
		if !alive || parentStarted > started || parent == pid {
			break
		}
		line = append(line, parent)
		pid, started, childStarted = parent, parentStarted, started
	}
	return line
}

// leavesConsole tells whether the parent of a program started at that time is on another console, by the
// console hosts that name the program as their parent. A headless one serves a pseudo-terminal the
// program runs for others: the program itself stays on its parent's console, but a child started after
// that host may be one of the others. childStarted is 0 without a child.
func leavesConsole(started int64, hosts []int, childStarted int64) bool {
	for _, host := range hosts {
		at, alive := startTime(host)
		if alive && at >= started && (at <= childStarted || !strings.Contains(commandLine(host), "--headless")) {
			return true
		}
	}
	return false
}

func processes() (parents map[int]int, consoleHosts map[int][]int) {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, nil
	}
	defer windows.CloseHandle(snapshot) //nolint:errcheck
	parents, consoleHosts = map[int]int{}, map[int][]int{}
	entry := windows.ProcessEntry32{}
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		parents[int(entry.ProcessID)] = int(entry.ParentProcessID)
		if strings.EqualFold(windows.UTF16ToString(entry.ExeFile[:]), "conhost.exe") {
			parent := int(entry.ParentProcessID)
			consoleHosts[parent] = append(consoleHosts[parent], int(entry.ProcessID))
		}
	}
	return parents, consoleHosts
}

func commandLine(pid int) string {
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid)) //nolint:gosec // pids are 32 bits
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(handle) //nolint:errcheck
	// The answer is the string's header with its letters behind it.
	var answer struct {
		line    windows.NTUnicodeString
		letters [4096]uint16
	}
	if windows.NtQueryInformationProcess(handle, windows.ProcessCommandLineInformation,
		unsafe.Pointer(&answer), uint32(unsafe.Sizeof(answer)), nil) != nil { //nolint:gosec // the call is told the size it may fill
		return ""
	}
	return answer.line.String()
}

func startTime(pid int) (at int64, known bool) {
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid)) //nolint:gosec // pids are 32 bits
	if err != nil {
		return 0, false
	}
	defer windows.CloseHandle(handle) //nolint:errcheck
	var creation, exit, kernel, user windows.Filetime
	if windows.GetProcessTimes(handle, &creation, &exit, &kernel, &user) != nil {
		return 0, false
	}
	return creation.Nanoseconds(), true
}
