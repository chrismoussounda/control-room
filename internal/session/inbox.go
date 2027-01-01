package session

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ErrNoInbox tells that a session takes no messages: Claude Code opened none for it.
var ErrNoInbox = errors.New("this session has no inbox")

// Inbox is where a session takes the messages of others. The key stays on this machine.
type Inbox struct {
	Path string
	Key  string
}

func (l Lister) Inbox(ctx context.Context, sessionID string) (Inbox, error) {
	open, err := l.open(ctx)
	if err != nil {
		return Inbox{}, err
	}
	var found *openRecord
	for i, r := range open {
		if r.SessionID == sessionID && (found == nil || r.StatusUpdatedAt > found.StatusUpdatedAt) {
			found = &open[i]
		}
	}
	switch {
	case found == nil:
		return Inbox{}, ErrNotOpen
	case found.Inbox == "":
		return Inbox{}, ErrNoInbox
	}
	return Inbox{Path: found.Inbox, Key: inboxKey(filepath.Join(found.profileDir, "sessions"), found.record)}, nil
}

// inboxKey is empty when there is none: only Windows always asks for it.
func inboxKey(sessionsDir string, r record) string {
	files, err := os.ReadDir(sessionsDir)
	if err != nil {
		return ""
	}
	for _, file := range files {
		if !strings.HasPrefix(file.Name(), strconv.Itoa(r.PID)+".") || filepath.Ext(file.Name()) != ".key" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(sessionsDir, file.Name())) //nolint:gosec // name comes from the folder listing
		if err != nil {
			continue
		}
		var key struct {
			Token     string `json:"peerToken"`
			ProcStart string `json:"procStartFt"`
		}
		if json.Unmarshal(data, &key) != nil || key.Token == "" {
			continue
		}
		// Windows reuses pids: an older process can have left its key.
		if key.ProcStart != "" && r.ProcStart != "" && key.ProcStart != r.ProcStart {
			continue
		}
		return key.Token
	}
	return ""
}

// Transcript is the conversation file of an open session, empty when it has none yet.
func (l Lister) Transcript(ctx context.Context, sessionID string) (string, error) {
	open, err := l.open(ctx)
	if err != nil {
		return "", err
	}
	for _, r := range open {
		if r.SessionID == sessionID {
			return newestTranscript(r.profileDir, sessionID), nil
		}
	}
	return "", ErrNotOpen
}

const modeTail = 4 << 20

// Bypasses tells whether a session was last seen going on without asking for permissions.
func Bypasses(transcript string) bool {
	file, err := os.Open(transcript) //nolint:gosec // the path comes from Transcript
	if err != nil {
		return false
	}
	defer func() { _ = file.Close() }()
	if info, err := file.Stat(); err == nil && info.Size() > modeTail {
		if _, err := file.Seek(-modeTail, io.SeekEnd); err != nil {
			return false
		}
	}
	data, err := io.ReadAll(file)
	if err != nil {
		return false
	}
	lines := bytes.Split(data, []byte("\n"))
	for i := len(lines) - 1; i >= 0; i-- {
		if !bytes.Contains(lines[i], []byte(`"permission-mode"`)) {
			continue
		}
		var entry struct {
			Type string `json:"type"`
			Mode string `json:"permissionMode"`
		}
		if json.Unmarshal(lines[i], &entry) == nil && entry.Type == "permission-mode" {
			return entry.Mode == "bypassPermissions"
		}
	}
	return false
}

// Named finds a session by its id or its name.
func Named(sessions []Session, nameOrID string) (Session, error) {
	var found []Session
	for _, s := range sessions {
		if s.ID == nameOrID && nameOrID != "" {
			return s, nil
		}
		if strings.EqualFold(s.Name, nameOrID) && nameOrID != "" {
			found = append(found, s)
		}
	}
	switch len(found) {
	case 0:
		return Session{}, fmt.Errorf("no session is called %q: %w", nameOrID, ErrNotOpen)
	case 1:
		return found[0], nil
	}
	ids := make([]string, len(found))
	for i, s := range found {
		ids[i] = s.ID
	}
	return Session{}, fmt.Errorf("%d sessions have this name, give the id of one: %s", len(found), strings.Join(ids, ", "))
}
