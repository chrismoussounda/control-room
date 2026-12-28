// Package proc reads what Linux tells about a program under /proc.
package proc

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var errNotStat = errors.New("not the state of a program")

type Stat struct {
	Name   string
	State  byte
	Parent int
	// Start is in clock ticks since the machine started, as Claude Code writes it in procStart.
	Start uint64
}

// Ended is true for a program that has gone but whose parent has not asked for its exit code yet.
func (s Stat) Ended() bool { return s.State == 'Z' || s.State == 'X' }

func Read(pid int) (Stat, error) {
	text, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return Stat{}, err
	}
	return parse(string(text))
}

func parse(text string) (Stat, error) {
	// The name may hold spaces and parentheses of its own.
	open, end := strings.IndexByte(text, '('), strings.LastIndexByte(text, ')')
	if open < 0 || end < open {
		return Stat{}, errNotStat
	}
	// Numbered from 3 in proc_pid_stat(5): the state is field 3, the parent 4, the start 22.
	fields := strings.Fields(text[end+1:])
	if len(fields) < 20 {
		return Stat{}, errNotStat
	}
	parent, err := strconv.Atoi(fields[1])
	if err != nil {
		return Stat{}, errNotStat
	}
	start, err := strconv.ParseUint(fields[19], 10, 64)
	if err != nil {
		return Stat{}, errNotStat
	}
	return Stat{Name: text[open+1 : end], State: fields[0][0], Parent: parent, Start: start}, nil
}
