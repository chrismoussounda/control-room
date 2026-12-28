package load

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const environmentLimit = 1 << 20

var (
	kernel32             = windows.NewLazySystemDLL("kernel32.dll")
	globalMemoryStatusEx = kernel32.NewProc("GlobalMemoryStatusEx")
	getProcessMemoryInfo = kernel32.NewProc("K32GetProcessMemoryInfo")
)

// memoryStatus is MEMORYSTATUSEX.
type memoryStatus struct {
	length, percentUsed              uint32
	total, free                      uint64
	totalPageFile, freePageFile      uint64
	totalVirtual, freeVirtual, extra uint64
}

// memoryCounters is PROCESS_MEMORY_COUNTERS.
type memoryCounters struct {
	size, pageFaults                   uint32
	peakWorkingSet, workingSet         uintptr
	peakPagedPool, pagedPool           uintptr
	peakNonPagedPool, nonPagedPool     uintptr
	committedMemory, peakPagefileUsage uintptr
}

func memoryRoom() (Room, error) {
	status := memoryStatus{}
	status.length = uint32(unsafe.Sizeof(status))
	if done, _, err := globalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&status))); done == 0 { //nolint:gosec // the call is told the size it may fill
		return Room{}, fmt.Errorf("measure the memory: %w", err)
	}
	return Room{Free: status.free, Total: status.total}, nil
}

func diskRoom(folder string) (Room, error) {
	name, err := windows.UTF16PtrFromString(folder)
	if err != nil {
		return Room{}, fmt.Errorf("measure the disk: %w", err)
	}
	var free, total, all uint64
	if err := windows.GetDiskFreeSpaceEx(name, &free, &total, &all); err != nil {
		return Room{}, fmt.Errorf("measure the disk: %w", err)
	}
	return Room{Free: free, Total: total}, nil
}

func processes() ([]process, error) {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, fmt.Errorf("list the programs: %w", err)
	}
	defer windows.CloseHandle(snapshot) //nolint:errcheck
	var list []process
	entry := windows.ProcessEntry32{}
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		p := process{pid: int(entry.ProcessID), parent: int(entry.ParentProcessID), name: windows.UTF16ToString(entry.ExeFile[:])}
		// The programs of other users cannot be opened, and none of them belongs to a session.
		if measure(&p) {
			list = append(list, p)
		}
	}
	return list, nil
}

func measure(p *process) bool {
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(p.pid)) //nolint:gosec // pids are 32 bits
	if err != nil {
		return false
	}
	defer windows.CloseHandle(handle) //nolint:errcheck
	var creation, exit, kernel, user windows.Filetime
	if windows.GetProcessTimes(handle, &creation, &exit, &kernel, &user) != nil {
		return false
	}
	p.started = creation.Nanoseconds()
	counters := memoryCounters{}
	counters.size = uint32(unsafe.Sizeof(counters))
	done, _, _ := getProcessMemoryInfo.Call(uintptr(handle), uintptr(unsafe.Pointer(&counters)), uintptr(counters.size)) //nolint:gosec // the call is told the size it may fill
	// What a program holds, also when Windows moved it out of the memory for want of room.
	p.memory = uint64(counters.committedMemory)
	p.session, p.sessionPID = sessionOf(uint32(p.pid)) //nolint:gosec // pids are 32 bits
	return done != 0
}

// sessionOf reads the two variables it needs out of the program's environment, which holds secrets too:
// the rest must not leave this function.
func sessionOf(pid uint32) (id string, sessionPID int) {
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.PROCESS_VM_READ, false, pid)
	if err != nil {
		return "", 0
	}
	defer windows.CloseHandle(handle) //nolint:errcheck
	// Addresses of the other program stay numbers: held as pointers, one that falls inside the heap of
	// this program would make the garbage collector end it.
	const word = unsafe.Sizeof(uintptr(0))
	var info [unsafe.Sizeof(windows.PROCESS_BASIC_INFORMATION{}) / word]uintptr
	if windows.NtQueryInformationProcess(handle, windows.ProcessBasicInformation, unsafe.Pointer(&info), uint32(unsafe.Sizeof(info)), nil) != nil { //nolint:gosec // the call is told the size it may fill
		return "", 0
	}
	peb := info[unsafe.Offsetof(windows.PROCESS_BASIC_INFORMATION{}.PebBaseAddress)/word]
	params, ok := wordAt(handle, peb, unsafe.Offsetof(windows.PEB{}.ProcessParameters))
	if !ok {
		return "", 0
	}
	environment, ok := wordAt(handle, params, unsafe.Offsetof(windows.RTL_USER_PROCESS_PARAMETERS{}.Environment))
	if !ok || environment == 0 {
		return "", 0
	}
	size, ok := wordAt(handle, params, unsafe.Offsetof(windows.RTL_USER_PROCESS_PARAMETERS{}.EnvironmentSize))
	if !ok || size < 2 || size > environmentLimit {
		return "", 0
	}
	letters := make([]uint16, size/2)
	if !readFrom(handle, environment, unsafe.Pointer(&letters[0]), uintptr(len(letters))*2) { //nolint:gosec // the call is told the size it may fill
		return "", 0
	}
	for len(letters) > 0 {
		end := slices.Index(letters, 0)
		if end <= 0 {
			break
		}
		switch name, value, _ := strings.Cut(windows.UTF16ToString(letters[:end]), "="); name {
		case "CLAUDE_CODE_SESSION_ID":
			id = value
		case "CLAUDE_PID":
			sessionPID, _ = strconv.Atoi(value)
		}
		letters = letters[end+1:]
	}
	return id, sessionPID
}

func wordAt(handle windows.Handle, base, offset uintptr) (uintptr, bool) {
	var value uintptr
	ok := base != 0 && readFrom(handle, base+offset, unsafe.Pointer(&value), unsafe.Sizeof(value)) //nolint:gosec // the call is told the size it may fill
	return value, ok
}

func readFrom(handle windows.Handle, from uintptr, to unsafe.Pointer, size uintptr) bool {
	var read uintptr
	return windows.ReadProcessMemory(handle, from, (*byte)(to), size, &read) == nil && read == size
}
