package load

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"

	"github.com/chrismoussounda/control-room/internal/proc"
)

const groups = "/sys/fs/cgroup"

func memoryRoom() (Room, error) {
	text, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return Room{}, fmt.Errorf("measure the memory: %w", err)
	}
	figures := table(string(text))
	room := Room{Free: figures["MemAvailable"], Total: figures["MemTotal"]}
	if room.Total == 0 {
		return Room{}, errors.New("measure the memory: no total in /proc/meminfo")
	}
	own, err := os.ReadFile("/proc/self/cgroup")
	if err != nil {
		return room, nil
	}
	return withinGroups(room, groups, string(own)), nil
}

// withinGroups narrows the room of the machine to what the control groups of this program leave it: the
// limit of a user is set on a group above the one the program runs in.
func withinGroups(room Room, root, own string) Room {
	for line := range strings.Lines(own) {
		// Version 2 has a single line, with no controller named.
		path, ok := strings.CutPrefix(strings.TrimSpace(line), "0::")
		if !ok {
			continue
		}
		// In a container the limit is on the group shown as the root, which has none on the machine itself.
		for last := false; !last; path = filepath.Dir(path) {
			last = path == "/" || path == "."
			group := filepath.Join(root, path)
			// Above "high" the kernel slows programs down so much that a job must not count on more.
			limit, limited := limitIn(filepath.Join(group, "memory.max"))
			if high, ok := limitIn(filepath.Join(group, "memory.high")); ok && (!limited || high < limit) {
				limit, limited = high, true
			}
			used, ok := usedBy(group)
			if !limited || !ok {
				continue
			}
			room.Total = min(room.Total, limit)
			room.Free = min(room.Free, limit-min(limit, used))
		}
	}
	return room
}

// Used is the memory that the programs of a control group hold, in bytes; zero when there is no such group.
func Used(group string) uint64 {
	used, _ := usedBy(filepath.Join(groups, group))
	return used
}

func usedBy(group string) (uint64, bool) {
	used, ok := limitIn(filepath.Join(group, "memory.current"))
	text, _ := os.ReadFile(filepath.Join(group, "memory.stat")) //nolint:gosec // a file of the kernel
	figures := table(string(text))
	// Files kept in memory are given back when a program needs room, as MemAvailable counts too.
	return used - min(used, figures["inactive_file"]+figures["active_file"]), ok
}

// limitIn reads a file that holds one number; "max" stands for no limit.
func limitIn(path string) (uint64, bool) {
	text, err := os.ReadFile(path) //nolint:gosec // a file of the kernel
	if err != nil {
		return 0, false
	}
	number, err := strconv.ParseUint(strings.TrimSpace(string(text)), 10, 64)
	return number, err == nil
}

// table reads lines such as "MemTotal: 16 kB" or "active_file 4096", in bytes.
func table(text string) map[string]uint64 {
	figures := map[string]uint64{}
	for line := range strings.Lines(text) {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		number, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			continue
		}
		if len(fields) == 3 && fields[2] == "kB" {
			number <<= 10
		}
		figures[strings.TrimSuffix(fields[0], ":")] = number
	}
	return figures
}

func diskRoom(folder string) (Room, error) {
	var disk unix.Statfs_t
	if err := unix.Statfs(folder, &disk); err != nil {
		return Room{}, fmt.Errorf("measure the disk: %w", err)
	}
	block := uint64(disk.Frsize) //nolint:gosec // a size
	return Room{Free: disk.Bavail * block, Total: disk.Blocks * block}, nil
}

func processes() ([]process, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, fmt.Errorf("list the programs: %w", err)
	}
	var list []process
	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		// The programs of other users cannot be read, and none of them belongs to a session.
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if owner, ok := info.Sys().(*syscall.Stat_t); !ok || int(owner.Uid) != os.Geteuid() {
			continue
		}
		if p, ok := measure(pid); ok {
			list = append(list, p)
		}
	}
	return list, nil
}

func measure(pid int) (process, bool) {
	stat, err := proc.Read(pid)
	if err != nil || stat.Ended() {
		return process{}, false
	}
	status, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return process{}, false
	}
	figures := table(string(status))
	p := process{pid: pid, parent: stat.Parent, name: stat.Name, started: int64(stat.Start)} //nolint:gosec // clock ticks since the start of the machine
	// What a program holds, also when the kernel moved it out of the memory for want of room.
	p.memory = figures["RssAnon"] + figures["VmSwap"]
	// Programs rename themselves, node to "MainThread" for one, and the kernel cuts names at 15 letters.
	if exe, err := os.Readlink(fmt.Sprintf("/proc/%d/exe", pid)); err == nil {
		p.name = filepath.Base(strings.TrimSuffix(exe, " (deleted)"))
	}
	p.session, p.sessionPID = sessionOf(pid)
	return p, true
}

// sessionOf reads the two variables it needs out of the program's environment, which holds secrets too:
// the rest must not leave this function.
func sessionOf(pid int) (id string, sessionPID int) {
	environment, err := os.ReadFile(fmt.Sprintf("/proc/%d/environ", pid))
	if err != nil {
		return "", 0
	}
	for variable := range strings.SplitSeq(string(environment), "\x00") {
		switch name, value, _ := strings.Cut(variable, "="); name {
		case "CLAUDE_CODE_SESSION_ID":
			id = value
		case "CLAUDE_PID":
			sessionPID, _ = strconv.Atoi(value)
		}
	}
	return id, sessionPID
}
