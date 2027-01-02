package load

import (
	"os"
	"sort"
)

type Room struct {
	Free  uint64 `json:"free"`
	Total uint64 `json:"total"`
}

type Machine struct {
	Memory   Room      `json:"memory"`
	Disk     Room      `json:"disk"`
	Sessions []Session `json:"sessions"`
}

type Session struct {
	ID      string `json:"id"`
	Memory  uint64 `json:"memory"`
	Program string `json:"program"`
}

type process struct {
	pid, parent int
	name        string
	started     int64
	memory      uint64
	// Both are kept: the id holds when the programs in between have gone, the pid when the session took
	// another id.
	session    string
	sessionPID int
}

// Much faster than Read.
func Memory() (Room, error) { return memoryRoom() }

func Disk(folder string) (Room, error) { return diskRoom(folder) }

func Read(home string, sessions map[int]string) (Machine, error) {
	memory, err := memoryRoom()
	if err != nil {
		return Machine{}, err
	}
	disk, err := diskRoom(home)
	if err != nil {
		return Machine{}, err
	}
	running, err := processes()
	if err != nil {
		return Machine{}, err
	}
	return Machine{Memory: memory, Disk: disk, Sessions: bySession(running, sessions, os.Getpid())}, nil
}

// A terminal opened from the page belongs to no session, even when the agent itself was started from one.
func bySession(running []process, sessions map[int]string, agent int) []Session {
	byPID := map[int]process{}
	for _, p := range running {
		byPID[p.pid] = p
	}
	open := map[string]bool{}
	for _, id := range sessions {
		open[id] = true
	}
	named := func(p process) string {
		session, running := byPID[p.sessionPID]
		if id := sessions[p.sessionPID]; id != "" && running && session.started <= p.started {
			return id
		}
		if open[p.session] {
			return p.session
		}
		return ""
	}
	used := map[string]*Session{}
	most := map[string]uint64{}
	for _, p := range running {
		id := owner(p, byPID, sessions, agent, named)
		if id == "" || p.memory == 0 {
			continue
		}
		if used[id] == nil {
			used[id] = &Session{ID: id}
		}
		used[id].Memory += p.memory
		if p.memory > most[id] {
			most[id], used[id].Program = p.memory, p.name
		}
	}
	list := make([]Session, 0, len(used))
	for _, session := range used {
		list = append(list, *session)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Memory != list[j].Memory {
			return list[i].Memory > list[j].Memory
		}
		return list[i].ID < list[j].ID
	})
	return list
}

// A session's own process counts for nobody, even when it was opened from another session.
func owner(p process, byPID map[int]process, sessions map[int]string, agent int, named func(process) string) string {
	if sessions[p.pid] != "" {
		return ""
	}
	fallback := ""
	for seen := map[int]bool{}; !seen[p.pid]; {
		seen[p.pid] = true
		if p.pid == agent {
			return ""
		}
		if id := sessions[p.pid]; id != "" {
			return id
		}
		if fallback == "" {
			fallback = named(p)
		}
		parent, running := byPID[p.parent]
		// Windows gives the pid of a parent that has gone to another program, then younger than the child.
		if !running || parent.started > p.started {
			break
		}
		p = parent
	}
	return fallback
}
