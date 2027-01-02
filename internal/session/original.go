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
	ErrNotOpen      = errors.New("this session is no longer open")
	ErrNotResumable = errors.New("this session cannot be resumed")
	ErrStillRunning = errors.New("the process of this session did not end")
)

type Original struct {
	ID          string
	Profile     string
	PID         int
	ProcStart   string
	Status      Status
	WaitingFor  string
	StatusSince time.Time
	TerminalID  string
	ResumeDir   string
}

// Resumable is where a copy of the conversation can start from.
type Resumable struct {
	Profile string
	Dir     string
	// Sharing holds the profiles that reach the conversation when nothing tells which one runs it.
	Sharing []string
}

func (l Lister) Resumable(ctx context.Context, sessionID string) (Resumable, error) {
	found, err := l.onSession(ctx, sessionID)
	if err != nil {
		return Resumable{}, err
	}
	from, err := l.resumable(found)
	if !errors.Is(err, ErrNotResumable) {
		return from, err
	}
	sharing, err := l.sharing(found.profileDir)
	if err != nil {
		return Resumable{}, err
	}
	from = Resumable{Profile: profileName(found.profileDir)}
	for _, dir := range sharing {
		from.Sharing = append(from.Sharing, profileName(dir))
	}
	from.Dir, err = resumeDir(newestTranscript(found.profileDir, sessionID), found.Cwd)
	return from, err
}

func (l Lister) resumable(found openRecord) (Resumable, error) {
	profileDir, err := l.profileOf(found.profileDir, found.SessionID)
	if err != nil {
		return Resumable{}, err
	}
	dir, err := resumeDir(newestTranscript(profileDir, found.SessionID), found.Cwd)
	return Resumable{Profile: profileName(profileDir), Dir: dir}, err
}

// Several processes can be on the same session.
func (l Lister) onSession(ctx context.Context, sessionID string) (openRecord, error) {
	open, err := l.open(ctx)
	if err != nil {
		return openRecord{}, err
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
		return openRecord{}, ErrNotOpen
	}
	return *found, nil
}

func (l Lister) InTerminal(ctx context.Context, terminalID string) ([]string, error) {
	open, err := l.open(ctx)
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, r := range open {
		if r.terminalID == terminalID {
			ids = append(ids, r.SessionID)
		}
	}
	return ids, nil
}

func (l Lister) Original(ctx context.Context, sessionID string) (Original, error) {
	found, err := l.onSession(ctx, sessionID)
	if err != nil {
		return Original{}, err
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
	from, err := l.resumable(found)
	if err != nil {
		return original, err
	}
	original.Profile, original.ResumeDir = from.Profile, from.Dir
	return original, nil
}

// Profiles can share one sessions folder: only the transcript then says whose session it is, unless they
// share that too.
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

func projectName(dir string) string {
	return notAlphanumeric.ReplaceAllStringFunc(dir, func(char string) string {
		// Claude Code counts as JavaScript does: a character such as an emoji is two.
		return strings.Repeat("-", len(utf16.Encode([]rune(char))))
	})
}

func isProjectOf(project, dir string) bool {
	name := projectName(dir)
	if len(name) > projectNameLimit {
		return len(project) > projectNameLimit && strings.EqualFold(name[:projectNameLimit], project[:projectNameLimit])
	}
	return strings.EqualFold(name, project)
}

// Claude Code looks for a session only among those of the folder it is started in, while the session
// itself may have moved on to another one.
func resumeDir(transcriptPath, cwd string) (string, error) {
	if transcriptPath == "" {
		return "", ErrNotResumable
	}
	project := filepath.Base(filepath.Dir(transcriptPath))
	if isProjectOf(project, cwd) {
		return cwd, nil
	}
	return startDir(transcriptPath)
}

func startDir(transcriptPath string) (string, error) {
	project := filepath.Base(filepath.Dir(transcriptPath))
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
