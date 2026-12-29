package session

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf16"
)

var (
	ErrNotOpen = errors.New("this session is no longer open")
	// ErrNotResumable tells that Claude Code would not find the session again.
	ErrNotResumable = errors.New("this session cannot be resumed")
	// ErrStillRunning tells that a process outlived the order to end.
	ErrStillRunning = errors.New("the process of this session did not end")
)

// Original is an open session, as needed to end it and to go on with it elsewhere.
type Original struct {
	ID          string
	Profile     string
	PID         int
	ProcStart   string
	Status      Status
	WaitingFor  string
	StatusSince time.Time
	TerminalID  string
	// ResumeDir is where Claude Code finds the session again.
	ResumeDir string
}

// Original finds an open session. Of several processes on the same one, a process of this agent's
// terminals comes first, then the one heard of last.
func (l Lister) Original(ctx context.Context, sessionID string) (Original, error) {
	open, err := l.open(ctx)
	if err != nil {
		return Original{}, err
	}
	var found *openRecord
	for i, r := range open {
		if r.SessionID != sessionID {
			continue
		}
		if found == nil || (r.terminalID != "") != (found.terminalID != "") && r.terminalID != "" ||
			(r.terminalID != "") == (found.terminalID != "") && r.StatusUpdatedAt > found.StatusUpdatedAt {
			found = &open[i]
		}
	}
	if found == nil {
		return Original{}, ErrNotOpen
	}
	original := Original{
		ID:          sessionID,
		PID:         found.PID,
		ProcStart:   found.ProcStart,
		Status:      found.Status,
		WaitingFor:  found.WaitingFor,
		StatusSince: time.UnixMilli(found.StatusUpdatedAt).UTC(),
		TerminalID:  found.terminalID,
	}
	if original.TerminalID != "" {
		return original, nil
	}
	profileDir, err := l.profileOf(found.profileDir, sessionID)
	if err != nil {
		return Original{}, err
	}
	original.Profile = profileName(profileDir)
	original.ResumeDir, err = resumeDir(newestTranscript(profileDir, sessionID), found.Cwd)
	if err != nil {
		return Original{}, err
	}
	return original, nil
}

// profileOf tells the profile a session was started under. Profiles can share one sessions folder:
// only the transcript then says whose session it is, unless they share that too.
func (l Lister) profileOf(listedUnder, sessionID string) (string, error) {
	sharing, err := l.sharing(listedUnder)
	if err != nil {
		return "", err
	}
	var holding []string
	for _, dir := range sharing {
		if newestTranscript(dir, sessionID) != "" {
			holding = append(holding, dir)
		}
	}
	switch {
	case len(sharing) == 1:
		return sharing[0], nil
	case len(holding) == 1:
		return holding[0], nil
	default:
		return "", ErrNotResumable
	}
}

// sharing lists the profiles that use the sessions folder of this one, itself included.
func (l Lister) sharing(profileDir string) ([]string, error) {
	names, err := l.Profiles()
	if err != nil {
		return nil, err
	}
	shared, err := os.Stat(filepath.Join(profileDir, "sessions"))
	if err != nil {
		return nil, err
	}
	var dirs []string
	for _, name := range names {
		dir := filepath.Join(l.Home, "."+name)
		if info, err := os.Stat(filepath.Join(dir, "sessions")); err == nil && os.SameFile(info, shared) {
			dirs = append(dirs, dir)
		}
	}
	return dirs, nil
}

// Claude Code cuts a longer folder name here and adds a hash of the whole path.
const projectNameLimit = 200

var notAlphanumeric = regexp.MustCompile(`[^a-zA-Z0-9]`)

func isProjectOf(project, dir string) bool {
	name := notAlphanumeric.ReplaceAllStringFunc(dir, func(char string) string {
		// Claude Code counts as JavaScript does: a character such as an emoji is two.
		return strings.Repeat("-", len(utf16.Encode([]rune(char))))
	})
	if len(name) > projectNameLimit {
		return len(project) > projectNameLimit && strings.EqualFold(name[:projectNameLimit], project[:projectNameLimit])
	}
	return strings.EqualFold(name, project)
}

// resumeDir returns the folder the transcript belongs to: Claude Code looks for a session only among
// those of the folder it is started in, while the session itself may have moved on to another one.
func resumeDir(transcriptPath, cwd string) (string, error) {
	if transcriptPath == "" {
		return "", ErrNotResumable
	}
	project := filepath.Base(filepath.Dir(transcriptPath))
	if isProjectOf(project, cwd) {
		return cwd, nil
	}
	file, err := os.Open(transcriptPath) //nolint:gosec // path is built from folder listings under the profile folder
	if err != nil {
		return "", err
	}
	defer file.Close() //nolint:errcheck
	lines := bufio.NewReader(file)
	for {
		raw, err := lines.ReadBytes('\n')
		var line struct {
			Cwd string `json:"cwd"`
		}
		if json.Unmarshal(raw, &line) == nil && line.Cwd != "" && isProjectOf(project, line.Cwd) {
			return line.Cwd, nil
		}
		if errors.Is(err, io.EOF) {
			return "", ErrNotResumable
		}
		if err != nil {
			return "", err
		}
	}
}
