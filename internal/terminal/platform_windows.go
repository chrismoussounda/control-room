package terminal

import (
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

var setConsoleCtrlHandler = windows.NewLazySystemDLL("kernel32.dll").NewProc("SetConsoleCtrlHandler")

// Closing the pseudo-console is the hang-up on Windows: it sends CTRL_CLOSE_EVENT to every attached program.
func hangUp(*os.Process) {}

func killTree(process *os.Process) {
	_ = process.Kill()
}

func terminalEnviron(environ []string) []string { return environ }

const (
	ctrlCHeeded  = 0
	ctrlCIgnored = 1
)

// The start of RTL_USER_PROCESS_PARAMETERS: Windows keeps "ignore Ctrl+C" there and has no call to read it.
type processParameters struct {
	_             [4]uint32
	consoleHandle windows.Handle
	consoleFlags  uint32
}

func ignoresCtrlC() bool {
	parameters := (*processParameters)(unsafe.Pointer(windows.RtlGetCurrentPeb().ProcessParameters)) //nolint:gosec // a live process always has this block
	return parameters.consoleFlags&ctrlCIgnored != 0
}

// An agent started in the background can inherit "ignore Ctrl+C", which a program it starts would
// inherit in turn; the agent itself goes on ignoring it.
func startHeedingCtrlC(start func() error) error {
	if !ignoresCtrlC() {
		return start()
	}
	_, _, _ = setConsoleCtrlHandler.Call(0, ctrlCHeeded)
	defer func() { _, _, _ = setConsoleCtrlHandler.Call(0, ctrlCIgnored) }()
	return start()
}
