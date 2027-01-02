package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/chrismoussounda/control-room/internal/git"
)

type Status string

const (
	StatusIdle    Status = "idle"
	StatusBusy    Status = "busy"
	StatusShell   Status = "shell"
	StatusWaiting Status = "waiting"
)

// WaitingForInput is what Claude Code says of a question, as opposed to a permission.
const WaitingForInput = "input needed"

// Claude Code also says it of a dialog of its own, such as the one on an old conversation.
const WaitingForDialog = "dialog open"

type Session struct {
	Profile       string        `json:"profile"`
	PID           int           `json:"pid"`
	ID            string        `json:"id"`
	Name          string        `json:"name"`
	Cwd           string        `json:"cwd"`
	Status        Status        `json:"status"`
	WaitingFor    string        `json:"waitingFor,omitempty"`
	StartedAt     time.Time     `json:"startedAt"`
	StatusSince   time.Time     `json:"statusSince"`
	ContextTokens int           `json:"contextTokens"`
	TerminalID    string        `json:"terminalId,omitempty"`
	Asks          []Ask         `json:"asks,omitempty"`
	Checkout      *git.Checkout `json:"checkout,omitempty"`
	Subagents     []Subagent    `json:"subagents,omitempty"`
}

type Ask struct {
	ID      string    `json:"id"`
	Action  string    `json:"action"`
	Title   string    `json:"title"`
	Project string    `json:"project"`
	AskedAt time.Time `json:"askedAt"`
}

type Lister struct {
	Home       string
	Domain     string
	Alive      func(pid int, procStart string) bool
	TerminalOf func(pid int) string
	Asks       func() map[int][]Ask
}

type record struct {
	PID             int    `json:"pid"`
	SessionID       string `json:"sessionId"`
	Cwd             string `json:"cwd"`
	Name            string `json:"name"`
	Status          Status `json:"status"`
	WaitingFor      string `json:"waitingFor"`
	StartedAt       int64  `json:"startedAt"`
	StatusUpdatedAt int64  `json:"statusUpdatedAt"`
	ProcStart       string `json:"procStart"`
	PIDDomain       string `json:"pidDomain"`
	Inbox           string `json:"messagingSocketPath"`
}

type openRecord struct {
	record
	profileDir string
	terminalID string
}

func (l Lister) List(ctx context.Context) ([]Session, error) {
	open, err := l.open(ctx)
	if err != nil {
		return nil, err
	}
	var asks map[int][]Ask
	if l.Asks != nil {
		asks = l.Asks()
	}
	dirs, err := l.everyProfileDir()
	if err != nil {
		return nil, err
	}
	projects := projectsDirs(dirs)
	sessions := make([]Session, 0, len(open))
	for _, r := range open {
		startedAt := time.UnixMilli(r.StartedAt).UTC()
		sessions = append(sessions, Session{
			Profile:       profileName(r.profileDir),
			PID:           r.PID,
			ID:            r.SessionID,
			Name:          r.Name,
			Cwd:           r.Cwd,
			Status:        r.Status,
			WaitingFor:    r.WaitingFor,
			StartedAt:     startedAt,
			StatusSince:   time.UnixMilli(r.StatusUpdatedAt).UTC(),
			ContextTokens: ContextTokens(r.profileDir, r.SessionID),
			TerminalID:    r.terminalID,
			Asks:          asks[r.PID],
			Checkout:      git.CheckoutOf(r.Cwd),
			Subagents:     runningSubagents(projects, r.SessionID, startedAt),
		})
	}
	sort.SliceStable(sessions, func(i, j int) bool {
		if sessions[i].Profile != sessions[j].Profile {
			return sessions[i].Profile < sessions[j].Profile
		}
		return sessions[i].StartedAt.Before(sessions[j].StartedAt)
	})
	return sessions, nil
}

func (l Lister) open(ctx context.Context) ([]openRecord, error) {
	profileDirs, err := l.profileDirs()
	if err != nil {
		return nil, err
	}
	var open []openRecord
	for _, profileDir := range profileDirs {
		sessionsDir := filepath.Join(profileDir, "sessions")
		entries, err := os.ReadDir(sessionsDir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			if filepath.Ext(entry.Name()) != ".json" {
				continue
			}
			// Claude Code removes and rewrites these files while it runs.
			data, err := os.ReadFile(filepath.Join(sessionsDir, entry.Name())) //nolint:gosec // name comes from the folder listing
			if err != nil {
				continue
			}
			var r record
			if json.Unmarshal(data, &r) != nil || r.SessionID == "" {
				continue
			}
			if l.Domain != "" && r.PIDDomain != "" && !sameDomain(l.Domain, r.PIDDomain) {
				continue
			}
			if !l.Alive(r.PID, r.ProcStart) {
				continue
			}
			terminalID := ""
			if l.TerminalOf != nil {
				terminalID = l.TerminalOf(r.PID)
			}
			open = append(open, openRecord{record: r, profileDir: profileDir, terminalID: terminalID})
		}
	}
	return open, nil
}

// When profiles share their folders and nothing tells which one spends, the session counts for all of them.
func (l Lister) Working(ctx context.Context) (map[string]int, error) {
	open, err := l.open(ctx)
	if err != nil {
		return nil, err
	}
	working := map[string]int{}
	for _, r := range open {
		if r.Status != StatusBusy && r.Status != StatusShell {
			continue
		}
		var dirs []string
		owner, err := l.profileOf(r.profileDir, r.SessionID)
		if errors.Is(err, ErrNotResumable) {
			dirs, err = l.sharing(r.profileDir)
		} else {
			dirs = []string{owner}
		}
		if err != nil {
			return nil, err
		}
		for _, dir := range dirs {
			working[profileName(dir)]++
		}
	}
	return working, nil
}

// WaitingSince is zero while the session does not wait for the user.
func (l Lister) WaitingSince(ctx context.Context, sessionID string) (time.Time, error) {
	open, err := l.open(ctx)
	if err != nil {
		return time.Time{}, err
	}
	for _, r := range open {
		if r.SessionID == sessionID && r.Status == StatusWaiting {
			return time.UnixMilli(r.StatusUpdatedAt).UTC(), nil
		}
	}
	return time.Time{}, nil
}

func (l Lister) SessionDirs() ([]string, error) {
	dirs, err := l.profileDirs()
	if err != nil {
		return nil, err
	}
	for i, dir := range dirs {
		dirs[i] = filepath.Join(dir, "sessions")
	}
	return dirs, nil
}

func profileName(profileDir string) string {
	return strings.TrimPrefix(filepath.Base(profileDir), ".")
}

// More than profileDirs: a profile with no session yet, or with a sessions folder linked to another
// profile's, is still one.
func (l Lister) Profiles() ([]string, error) {
	entries, err := os.ReadDir(l.Home)
	if err != nil {
		return nil, fmt.Errorf("read the home folder: %w", err)
	}
	names := []string{}
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), ".claude") {
			continue
		}
		dir := filepath.Join(l.Home, entry.Name())
		for _, marker := range []string{"sessions", ".credentials.json", ".claude.json"} {
			if _, err := os.Stat(filepath.Join(dir, marker)); err == nil {
				names = append(names, profileName(dir))
				break
			}
		}
	}
	return names, nil
}

func (l Lister) profileDirs() ([]string, error) {
	entries, err := os.ReadDir(l.Home)
	if err != nil {
		return nil, fmt.Errorf("read the home folder: %w", err)
	}
	var dirs []string
	var seen []os.FileInfo
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), ".claude") {
			continue
		}
		dir := filepath.Join(l.Home, entry.Name())
		info, err := os.Stat(filepath.Join(dir, "sessions"))
		if err != nil || !info.IsDir() {
			continue
		}
		// Profiles can link their folders to another profile's.
		linked := false
		for _, other := range seen {
			if os.SameFile(info, other) {
				linked = true
				break
			}
		}
		if linked {
			continue
		}
		seen = append(seen, info)
		dirs = append(dirs, dir)
	}
	return dirs, nil
}
