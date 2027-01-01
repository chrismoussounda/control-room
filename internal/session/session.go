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

type Session struct {
	Profile       string    `json:"profile"`
	PID           int       `json:"pid"`
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Cwd           string    `json:"cwd"`
	Status        Status    `json:"status"`
	WaitingFor    string    `json:"waitingFor,omitempty"`
	StartedAt     time.Time `json:"startedAt"`
	StatusSince   time.Time `json:"statusSince"`
	ContextTokens int       `json:"contextTokens"`
	// TerminalID is the agent's terminal the session runs in; empty for a session opened by hand.
	TerminalID string `json:"terminalId,omitempty"`
	// Asks are the requests for the user's yes that wait, while the session itself goes on.
	Asks []Ask `json:"asks,omitempty"`
	// Checkout is nil for a session outside of a repository.
	Checkout *git.Checkout `json:"checkout,omitempty"`
}

type Ask struct {
	ID      string    `json:"id"`
	Action  string    `json:"action"`
	Title   string    `json:"title"`
	Project string    `json:"project"`
	AskedAt time.Time `json:"askedAt"`
}

type Lister struct {
	Home string
	// Domain is this machine's pid namespace; when empty, sessions of every namespace are checked here.
	Domain string
	Alive  func(pid int, procStart string) bool
	// TerminalOf names the terminal a process runs in; nil when the lister has no terminals.
	TerminalOf func(pid int) string
	// Asks gives the requests that wait, by the pid of their session; nil when nothing keeps them.
	Asks func() map[int][]Ask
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
	sessions := make([]Session, 0, len(open))
	for _, r := range open {
		sessions = append(sessions, Session{
			Profile:       profileName(r.profileDir),
			PID:           r.PID,
			ID:            r.SessionID,
			Name:          r.Name,
			Cwd:           r.Cwd,
			Status:        r.Status,
			WaitingFor:    r.WaitingFor,
			StartedAt:     time.UnixMilli(r.StartedAt).UTC(),
			StatusSince:   time.UnixMilli(r.StatusUpdatedAt).UTC(),
			ContextTokens: ContextTokens(r.profileDir, r.SessionID),
			TerminalID:    r.terminalID,
			Asks:          asks[r.PID],
			Checkout:      git.CheckoutOf(r.Cwd),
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

// open reads the records of the sessions whose process still runs.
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

// Working counts the sessions at work under each profile. When profiles share their folders and nothing
// tells which one spends, the session counts for all of them.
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

// Profiles lists what a session can be started under, which is more than profileDirs: a profile with no
// session yet, or with a sessions folder linked to another profile's, is still one.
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
