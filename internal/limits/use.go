package limits

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	usesFolder = "regie-sessions"
	usesKept   = 30 * 24 * time.Hour
)

var ErrNoUse = errors.New("this session has not told what it uses")

// SessionUse is what the status line of a session last told. Profile is the only trace of the account that
// runs it when profiles share their folders.
type SessionUse struct {
	Profile    string     `json:"profile"`
	Model      string     `json:"model,omitempty"`
	Effort     string     `json:"effort,omitempty"`
	Tokens     int        `json:"tokens"`
	Window     int        `json:"window"`
	HandoffAt  int        `json:"handoffAt,omitempty"`
	CacheUntil *time.Time `json:"cacheUntil,omitempty"`
	At         time.Time  `json:"at"`
}

func KeepUse(profileDir, sessionID string, use SessionUse, now time.Time) error {
	path := usePath(profileDir, sessionID)
	// Claude Code tells no tokens until the first answer, also of a session it has just resumed.
	if path == "" || use.Tokens == 0 {
		return nil
	}
	use.Profile, use.At = strings.TrimPrefix(filepath.Base(profileDir), "."), now.UTC()
	content, err := json.Marshal(use)
	if err != nil {
		return fmt.Errorf("write the use of a session: %w", err)
	}
	if err := os.Mkdir(filepath.Dir(path), 0o700); err != nil && !errors.Is(err, os.ErrExist) {
		return fmt.Errorf("write the use of a session: %w", err)
	}
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		dropOldUses(filepath.Dir(path), now)
	}
	if err := replace(path, content); err != nil {
		return fmt.Errorf("write the use of a session: %w", err)
	}
	return nil
}

func dropOldUses(folder string, now time.Time) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if info, err := entry.Info(); err == nil && info.Mode().IsRegular() && now.Sub(info.ModTime()) > usesKept {
			_ = os.Remove(filepath.Join(folder, entry.Name()))
		}
	}
}

// ReadUse takes the latest, since a session can go on under another profile.
func ReadUse(profileDirs []string, sessionID string) (SessionUse, error) {
	var latest SessionUse
	for _, dir := range profileDirs {
		path := usePath(dir, sessionID)
		if path == "" {
			break
		}
		content, err := os.ReadFile(path) //nolint:gosec // usePath keeps to one folder
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return SessionUse{}, fmt.Errorf("read the use of a session: %w", err)
		}
		var use SessionUse
		if json.Unmarshal(content, &use) == nil && use.At.After(latest.At) {
			latest = use
		}
	}
	if latest.At.IsZero() {
		return SessionUse{}, ErrNoUse
	}
	return latest, nil
}

func usePath(profileDir, sessionID string) string {
	if sessionID == "" || sessionID == "." || sessionID == ".." || filepath.Base(sessionID) != sessionID {
		return ""
	}
	return filepath.Join(profileDir, usesFolder, sessionID+".json")
}
