// Package busy keeps whether the user is away from the sessions of this machine.
package busy

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/chrismoussounda/control-room/internal/agent"
)

type State struct {
	Busy  bool       `json:"busy"`
	Since *time.Time `json:"since,omitempty"`
}

// Keeper holds the state in a file, because hooks read it from processes of their own.
type Keeper struct {
	path    string
	journal string
	mu      sync.Mutex
}

// Beside names its files after the config, as the lock and the log are: agents can share a folder.
func Beside(config string) *Keeper {
	return &Keeper{path: config + ".busy", journal: config + ".absence"}
}

func (k *Keeper) Read() (State, error) {
	content, err := os.ReadFile(k.path)
	if errors.Is(err, fs.ErrNotExist) {
		return State{}, nil
	}
	if err != nil {
		return State{}, fmt.Errorf("read the busy state: %w", err)
	}
	var state State
	if err := json.Unmarshal(content, &state); err != nil {
		return State{}, fmt.Errorf("read the busy state: %w", err)
	}
	return state, nil
}

// Set leaves everything as it is when the state does not change; a new absence starts a new journal.
func (k *Keeper) Set(busy bool, now time.Time) (State, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	// A file that cannot be read must not keep the user from setting the state again.
	if held, err := k.Read(); err == nil && held.Busy == busy {
		return held, nil
	}
	state := State{Busy: busy}
	if busy {
		since := now.UTC()
		state.Since = &since
		if err := k.clear(); err != nil {
			return State{}, err
		}
	}
	content, err := json.Marshal(state)
	if err != nil {
		return State{}, fmt.Errorf("write the busy state: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(k.path), 0o700); err != nil {
		return State{}, fmt.Errorf("write the busy state: %w", err)
	}
	if err := agent.ReplaceFile(k.path, content); err != nil {
		return State{}, fmt.Errorf("write the busy state: %w", err)
	}
	return state, nil
}
