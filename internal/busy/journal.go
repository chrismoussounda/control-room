package busy

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"
)

const (
	journalShown = 100
	detailLimit  = 2000
)

type Kind string

const (
	KindQuestion Kind = "question"
	KindHeld     Kind = "held"
	KindRelaunch Kind = "relaunch"
	// KindOutcome is what a session said at the end of the turn it was relaunched for.
	KindOutcome Kind = "outcome"
)

// Entry is one thing a hook did in the user's place.
type Entry struct {
	At      time.Time `json:"at"`
	Kind    Kind      `json:"kind"`
	Session string    `json:"session"`
	Cwd     string    `json:"cwd"`
	Detail  string    `json:"detail"`
}

// Record adds one line in a single write, since the hooks of several sessions may write at once.
func (k *Keeper) Record(entry Entry) error {
	if text := []rune(entry.Detail); len(text) > detailLimit {
		entry.Detail = string(text[:detailLimit]) + "…"
	}
	line, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("write the absence journal: %w", err)
	}
	file, err := os.OpenFile(k.journal, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("write the absence journal: %w", err)
	}
	_, err = file.Write(append(line, '\n'))
	if err := errors.Join(err, file.Close()); err != nil {
		return fmt.Errorf("write the absence journal: %w", err)
	}
	return nil
}

// sentOn tells whether the hook sent the session on and has not heard its answer yet.
func (k *Keeper) sentOn(session string) (bool, error) {
	entries, err := k.Entries()
	if err != nil {
		return false, err
	}
	for _, entry := range entries {
		if entry.Session == session && (entry.Kind == KindRelaunch || entry.Kind == KindOutcome) {
			return entry.Kind == KindRelaunch, nil
		}
	}
	return false, nil
}

// clear starts the journal of a new absence.
func (k *Keeper) clear() error {
	if err := os.Truncate(k.journal, 0); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("clear the absence journal: %w", err)
	}
	return nil
}

// Entries gives the last ones, the latest first. A line that cannot be read is left out.
func (k *Keeper) Entries() ([]Entry, error) {
	entries := []Entry{}
	content, err := os.ReadFile(k.journal)
	if errors.Is(err, fs.ErrNotExist) {
		return entries, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the absence journal: %w", err)
	}
	lines := bufio.NewScanner(bytes.NewReader(content))
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		var entry Entry
		if json.Unmarshal(lines.Bytes(), &entry) == nil {
			entries = append(entries, entry)
		}
	}
	if err := lines.Err(); err != nil {
		return nil, fmt.Errorf("read the absence journal: %w", err)
	}
	if len(entries) > journalShown {
		entries = entries[len(entries)-journalShown:]
	}
	for i, j := 0, len(entries)-1; i < j; i, j = i+1, j-1 {
		entries[i], entries[j] = entries[j], entries[i]
	}
	return entries, nil
}
