package session

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	subagentPrefix = "agent-"
	transcriptExt  = ".jsonl"
	subagentScan   = 4 << 20
)

// Without a Subagent, the main chat.
type Conversation struct {
	Session  string
	Subagent string
}

// Only what stays the same while it works: the live list is sent again at each change.
type Subagent struct {
	ID          string    `json:"id"`
	Description string    `json:"description"`
	Type        string    `json:"type"`
	Model       string    `json:"model,omitempty"`
	StartedAt   time.Time `json:"startedAt"`
}

type SubagentState string

const (
	SubagentRunning  SubagentState = "running"
	SubagentFinished SubagentState = "finished"
	SubagentStopped  SubagentState = "stopped"
)

type SubagentReport struct {
	Subagent
	State  SubagentState `json:"state"`
	LastAt time.Time     `json:"lastAt"`
}

type subagentFile struct {
	id      string
	path    string
	changed time.Time
}

type subagentMeta struct {
	Description   string `json:"description"`
	AgentType     string `json:"agentType"`
	Model         string `json:"model"`
	Finished      bool   `json:"finished"`
	StoppedByUser bool   `json:"stoppedByUser"`
}

func (l Lister) Subagents(ctx context.Context, sessionID string) ([]SubagentReport, error) {
	dirs, err := l.everyProfileDir()
	if err != nil {
		return nil, err
	}
	var startedAt time.Time
	found, err := l.onSession(ctx, sessionID)
	isOpen := err == nil
	if err != nil && !errors.Is(err, ErrNotOpen) {
		return nil, err
	}
	if isOpen {
		startedAt = time.UnixMilli(found.StartedAt)
	}
	reports := []SubagentReport{}
	for _, file := range subagentFiles(projectsDirs(dirs), sessionID) {
		about := file.meta()
		state := file.state(about)
		if state == SubagentRunning && (!isOpen || file.changed.Before(startedAt)) {
			state = SubagentStopped
		}
		reports = append(reports, SubagentReport{Subagent: file.subagent(about), State: state, LastAt: file.changed.UTC()})
	}
	slices.SortStableFunc(reports, func(a, b SubagentReport) int { return b.StartedAt.Compare(a.StartedAt) })
	return reports, nil
}

func runningSubagents(projects []string, sessionID string, startedAt time.Time) []Subagent {
	var running []Subagent
	for _, file := range subagentFiles(projects, sessionID) {
		if file.changed.Before(startedAt) {
			continue
		}
		if about := file.meta(); file.state(about) == SubagentRunning {
			running = append(running, file.subagent(about))
		}
	}
	slices.SortStableFunc(running, func(a, b Subagent) int { return a.StartedAt.Compare(b.StartedAt) })
	return running
}

// Claude Code says nothing in the meta file of a subagent that the main session stopped, and can forget
// one that ended: its last message then tells.
func (f subagentFile) state(about subagentMeta) SubagentState {
	switch {
	case about.Finished:
		return SubagentFinished
	case about.StoppedByUser:
		return SubagentStopped
	}
	tail, err := readTail(f.path, subagentScan)
	if err != nil {
		return SubagentRunning
	}
	for _, raw := range slices.Backward(bytes.Split(tail, []byte("\n"))) {
		messages := lineMessages(raw, 0, true)
		if len(messages) == 0 {
			continue
		}
		var line struct {
			Message struct {
				StopReason string `json:"stop_reason"`
			} `json:"message"`
		}
		_ = json.Unmarshal(raw, &line)
		switch {
		case messages[len(messages)-1].Kind == MessageInterrupted:
			return SubagentStopped
		case line.Message.StopReason == "end_turn":
			return SubagentFinished
		}
		return SubagentRunning
	}
	return SubagentRunning
}

func (f subagentFile) meta() subagentMeta {
	var about subagentMeta
	data, err := os.ReadFile(strings.TrimSuffix(f.path, transcriptExt) + ".meta.json")
	if err == nil {
		_ = json.Unmarshal(data, &about)
	}
	return about
}

func (f subagentFile) subagent(about subagentMeta) Subagent {
	return Subagent{ID: f.id, Description: about.Description, Type: about.AgentType, Model: about.Model, StartedAt: f.startedAt()}
}

func (f subagentFile) startedAt() time.Time {
	file, err := os.Open(f.path)
	if err != nil {
		return time.Time{}
	}
	defer file.Close() //nolint:errcheck
	lines := bufio.NewReader(io.LimitReader(file, subagentScan))
	for {
		raw, err := lines.ReadBytes('\n')
		var line struct {
			Timestamp time.Time `json:"timestamp"`
		}
		if json.Unmarshal(raw, &line) == nil && !line.Timestamp.IsZero() {
			return line.Timestamp
		}
		if err != nil {
			return time.Time{}
		}
	}
}

// A session resumed from another folder keeps its subagents under each project folder.
func subagentFiles(projectsDirs []string, sessionID string) []subagentFile {
	if !plainName(sessionID) {
		return nil
	}
	newest := map[string]subagentFile{}
	for _, projectsDir := range projectsDirs {
		projects, err := os.ReadDir(projectsDir)
		if err != nil {
			continue
		}
		for _, project := range projects {
			dir := filepath.Join(projectsDir, project.Name(), sessionID, "subagents")
			entries, err := os.ReadDir(dir)
			if err != nil {
				continue
			}
			for _, entry := range entries {
				id, isTranscript := strings.CutSuffix(entry.Name(), transcriptExt)
				id, named := strings.CutPrefix(id, subagentPrefix)
				info, err := entry.Info()
				if !isTranscript || !named || err != nil || info.IsDir() {
					continue
				}
				// Profiles that share their folders give the same file again: it must keep one path, which names it.
				path := filepath.Join(dir, entry.Name())
				if other, known := newest[id]; !known || info.ModTime().After(other.changed) && !sameFile(path, other.path) {
					newest[id] = subagentFile{id: id, path: path, changed: info.ModTime()}
				}
			}
		}
	}
	files := make([]subagentFile, 0, len(newest))
	for _, file := range newest {
		files = append(files, file)
	}
	slices.SortFunc(files, func(a, b subagentFile) int { return strings.Compare(a.id, b.id) })
	return files
}

func sameFile(a, b string) bool {
	one, err := os.Stat(a)
	if err != nil {
		return false
	}
	other, err := os.Stat(b)
	return err == nil && os.SameFile(one, other)
}

func projectsDirs(profileDirs []string) []string {
	var dirs []string
	var seen []os.FileInfo
	for _, profileDir := range profileDirs {
		dir := filepath.Join(profileDir, "projects")
		info, err := os.Stat(dir)
		if err != nil || slices.ContainsFunc(seen, func(other os.FileInfo) bool { return os.SameFile(info, other) }) {
			continue
		}
		seen, dirs = append(seen, info), append(dirs, dir)
	}
	return dirs
}

func (l Lister) subagentPath(of Conversation) (string, error) {
	dirs, err := l.everyProfileDir()
	if err != nil {
		return "", err
	}
	for _, file := range subagentFiles(projectsDirs(dirs), of.Session) {
		if file.id == of.Subagent {
			return file.path, nil
		}
	}
	return "", ErrNoTranscript
}

func plainName(name string) bool { return name != "" && filepath.Base(name) == name }
