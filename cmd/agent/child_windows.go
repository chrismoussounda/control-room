package main

import (
	"context"
	"fmt"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

// endWithThisProcess makes Windows end the programs started from now on when this process is killed: its
// turn would be given to another while they still run. After letGo they may outlive it, as a build daemon does.
func endWithThisProcess() (letGo func(), err error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("tie the command to this process: %w", err)
	}
	// A program may start another that must not end with it: without this Windows refuses to.
	const leaves = windows.JOB_OBJECT_LIMIT_BREAKAWAY_OK
	limit := func(flags uint32) error {
		info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
		info.BasicLimitInformation.LimitFlags = flags
		_, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))) //nolint:gosec // the call is told the size it may read
		return err
	}
	if err = limit(windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE | leaves); err == nil {
		err = windows.AssignProcessToJobObject(job, windows.CurrentProcess())
	}
	if err != nil {
		_ = windows.CloseHandle(job)
		return nil, fmt.Errorf("tie the command to this process: %w", err)
	}
	return func() {
		if err := limit(leaves); err != nil {
			fmt.Fprintln(os.Stderr, "let the command go:", err)
		}
	}, nil
}

// askToEnd has nothing to send: Ctrl+C reached the command too, and it is given the time to end.
func askToEnd(context.Context, *os.Process) error { return os.ErrProcessDone }
