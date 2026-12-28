package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"

	"github.com/chrismoussounda/control-room/internal/proc"
)

const (
	guardVariable = "REGIE_GUARDED_BY"
	guardWord     = "guard-of-a-job"
	guardDone     = "done"

	guardLooksEvery = 20 * time.Millisecond
	guardGivesUp    = 10 * time.Second
	guardEmptyLooks = 15
)

// The guard is this program started again, as the test program is too.
func init() {
	if len(os.Args) != 3 || os.Args[1] != guardWord {
		return
	}
	if err := guardJob(os.Args[2], os.Stdin); err != nil {
		os.Exit(1)
	}
	os.Exit(0)
}

// endWithThisProcess ends the programs started from now on when this process is killed: its turn would
// be given to another while they still run. After letGo they may outlive it, as a build daemon does.
//
// Linux ties only a direct child to its parent, not what the child starts. So a second process of this
// program holds a pipe that closes when this one goes, whatever the reason, and then ends every program
// that carries this job's mark in its environment, and their children. One that wiped its environment is
// found through its parent alone, so it stays when the parent has ended before.
func endWithThisProcess() (letGo func(), err error) {
	mark := rand.Text()
	guard := exec.Command("/proc/self/exe", guardWord, mark) //nolint:gosec,noctx // this program, which has to outlive every context
	// Away from the terminal, whose Ctrl+C would end it too.
	guard.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	hold, err := guard.StdinPipe()
	if err == nil {
		err = guard.Start()
	}
	if err == nil {
		// Kept beside the marks of the jobs around this one, which end what it started too.
		err = os.Setenv(guardVariable, strings.TrimPrefix(os.Getenv(guardVariable)+","+mark, ","))
	}
	if err != nil {
		return nil, fmt.Errorf("tie the command to this process: %w", err)
	}
	return func() {
		_, err := io.WriteString(hold, guardDone)
		if err = errors.Join(err, hold.Close(), guard.Wait()); err != nil {
			fmt.Fprintln(os.Stderr, "let the command go:", err)
		}
	}, nil
}

// guardJob waits until the process that started it lets go, or has gone.
func guardJob(mark string, hold io.Reader) error {
	if said, _ := io.ReadAll(hold); string(said) == guardDone {
		return nil
	}
	// A program may start another while the list is read, and one that is just starting does not show its
	// environment yet: go on until several looks in a row find none.
	empty := 0
	for started := time.Now(); time.Since(started) < guardGivesUp; time.Sleep(guardLooksEvery) {
		found, err := endMarked(mark)
		if err != nil {
			return err
		}
		if found > 0 {
			empty = 0
		} else if empty++; empty == guardEmptyLooks {
			return nil
		}
	}
	return errors.New("programs of the job are still there")
}

func endMarked(mark string) (found int, err error) {
	folders, err := filepath.Glob("/proc/[0-9]*")
	if err != nil {
		return 0, err
	}
	stats, marked := map[int]proc.Stat{}, map[int]bool{}
	for _, folder := range folders {
		pid, err := strconv.Atoi(filepath.Base(folder))
		if err != nil || pid == os.Getpid() {
			continue
		}
		if stat, err := proc.Read(pid); err == nil && !stat.Ended() {
			stats[pid], marked[pid] = stat, carries(pid, mark)
		}
	}
	for pid, stat := range stats {
		if belongs(pid, stats, marked) {
			found++
			endOne(pid, stat.Start)
		}
	}
	return found, nil
}

func belongs(pid int, stats map[int]proc.Stat, marked map[int]bool) bool {
	for seen := map[int]bool{}; pid > 1 && !seen[pid]; pid = stats[pid].Parent {
		if marked[pid] {
			return true
		}
		seen[pid] = true
	}
	return false
}

// endOne compares the start once the handle is open: until then the pid could go to another program. The
// parent would not do, it changes as soon as the parent is ended.
func endOne(pid int, start uint64) {
	handle, err := unix.PidfdOpen(pid, 0)
	if err != nil {
		return
	}
	defer unix.Close(handle) //nolint:errcheck
	if stat, err := proc.Read(pid); err == nil && stat.Start == start {
		_ = unix.PidfdSendSignal(handle, unix.SIGKILL, nil, 0)
	}
}

func carries(pid int, mark string) bool {
	environment, err := os.ReadFile(fmt.Sprintf("/proc/%d/environ", pid))
	if err != nil {
		return false
	}
	for variable := range strings.SplitSeq(string(environment), "\x00") {
		if marks, ok := strings.CutPrefix(variable, guardVariable+"="); ok {
			return slices.Contains(strings.Split(marks, ","), mark)
		}
	}
	return false
}
