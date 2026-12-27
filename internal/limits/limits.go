// Package limits keeps how much of its usage limits each Claude profile has spent.
package limits

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	fileName   = "regie-limits.json"
	inputLimit = 1 << 20
)

// Window is one usage limit: Used is a percentage, back to zero at ResetsAt.
type Window struct {
	Used     float64   `json:"used"`
	ResetsAt time.Time `json:"resetsAt"`
}

type Limits struct {
	FiveHour *Window `json:"fiveHour,omitempty"`
	SevenDay *Window `json:"sevenDay,omitempty"`
}

// Status is what Claude Code hands to a status line, as far as it is of use here.
type Status struct {
	Model   string
	Context float64
	Limits  Limits
}

// ReadStatus reads the input of a status line: https://code.claude.com/docs/en/statusline
func ReadStatus(input io.Reader) (Status, error) {
	type window struct {
		Used     float64 `json:"used_percentage"`
		ResetsAt int64   `json:"resets_at"`
	}
	var given struct {
		Model struct {
			Name string `json:"display_name"`
		} `json:"model"`
		Context struct {
			Used float64 `json:"used_percentage"`
		} `json:"context_window"`
		Limits struct {
			FiveHour *window `json:"five_hour"`
			SevenDay *window `json:"seven_day"`
		} `json:"rate_limits"`
	}
	if err := json.NewDecoder(io.LimitReader(input, inputLimit)).Decode(&given); err != nil {
		return Status{}, fmt.Errorf("read the status: %w", err)
	}
	read := func(w *window) *Window {
		if w == nil || w.ResetsAt == 0 {
			return nil
		}
		return &Window{Used: w.Used, ResetsAt: time.Unix(w.ResetsAt, 0).UTC()}
	}
	return Status{
		Model:   given.Model.Name,
		Context: given.Context.Used,
		Limits:  Limits{FiveHour: read(given.Limits.FiveHour), SevenDay: read(given.Limits.SevenDay)},
	}, nil
}

// StatusLine keeps what a session tells of its profile's limits, and gives the line it shows. Claude Code
// blanks the line of a command that fails, so limits that cannot be kept are not a failure.
func StatusLine(profileDir string, input io.Reader, now time.Time) (string, error) {
	status, err := ReadStatus(input)
	if err != nil {
		return "", err
	}
	_ = Keep(profileDir, status.Limits)
	if held, err := Read(profileDir, now); err == nil && held != (Limits{}) {
		status.Limits = held
	}
	return status.line(), nil
}

func (s Status) line() string {
	var parts []string
	if s.Model != "" {
		parts = append(parts, s.Model)
	}
	for _, share := range []struct {
		name string
		used float64
		seen bool
	}{
		{"context", s.Context, s.Context > 0},
		{"5h", used(s.Limits.FiveHour), s.Limits.FiveHour != nil},
		{"week", used(s.Limits.SevenDay), s.Limits.SevenDay != nil},
	} {
		if share.seen {
			parts = append(parts, fmt.Sprintf("%s %.0f%%", share.name, share.used))
		}
	}
	return strings.Join(parts, " · ")
}

func used(w *Window) float64 {
	if w == nil {
		return 0
	}
	return w.Used
}

// Keep adds what a session has just learnt to what its profile's other sessions told.
func Keep(profileDir string, learnt Limits) error {
	held, err := load(profileDir)
	if err != nil {
		return err
	}
	merged := Limits{FiveHour: newer(held.FiveHour, learnt.FiveHour), SevenDay: newer(held.SevenDay, learnt.SevenDay)}
	if same(merged.FiveHour, held.FiveHour) && same(merged.SevenDay, held.SevenDay) {
		return nil
	}
	content, err := json.Marshal(merged)
	if err != nil {
		return fmt.Errorf("write the limits: %w", err)
	}
	// Several sessions write at once, and the agent reads meanwhile: the file is replaced whole.
	file, err := os.CreateTemp(profileDir, fileName+".*")
	if err != nil {
		return fmt.Errorf("write the limits: %w", err)
	}
	defer os.Remove(file.Name()) //nolint:errcheck
	_, err = file.Write(content)
	if err := errors.Join(err, file.Close()); err != nil {
		return fmt.Errorf("write the limits: %w", err)
	}
	if err := os.Rename(file.Name(), filepath.Join(profileDir, fileName)); err != nil {
		return fmt.Errorf("write the limits: %w", err)
	}
	return nil
}

// Read gives the limits of a profile as they are at that time; a window never seen is nil.
func Read(profileDir string, now time.Time) (Limits, error) {
	held, err := load(profileDir)
	if err != nil {
		return Limits{}, err
	}
	for _, window := range []*Window{held.FiveHour, held.SevenDay} {
		if window != nil && !window.ResetsAt.After(now) {
			window.Used = 0
		}
	}
	return held, nil
}

func load(profileDir string) (Limits, error) {
	content, err := os.ReadFile(filepath.Join(profileDir, fileName)) //nolint:gosec // a fixed name under a profile's own folder
	if errors.Is(err, os.ErrNotExist) {
		return Limits{}, nil
	}
	if err != nil {
		return Limits{}, fmt.Errorf("read the limits: %w", err)
	}
	var held Limits
	if json.Unmarshal(content, &held) != nil {
		return Limits{}, nil
	}
	return held, nil
}

// An idle session goes on telling what it saw last, so within one window the highest use is the latest.
func newer(held, learnt *Window) *Window {
	switch {
	case learnt == nil:
		return held
	case held == nil || learnt.ResetsAt.After(held.ResetsAt):
		return learnt
	case learnt.ResetsAt.Equal(held.ResetsAt) && learnt.Used > held.Used:
		return learnt
	}
	return held
}

func same(a, b *Window) bool {
	return a == b || a != nil && b != nil && a.Used == b.Used && a.ResetsAt.Equal(b.ResetsAt)
}
