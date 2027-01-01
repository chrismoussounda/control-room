package message

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/chrismoussounda/control-room/internal/sharedlist"
)

const (
	window    = 10 * time.Minute
	perWindow = 20
	entryKept = 200
)

var ErrTooMany = errors.New("these two sessions have written to each other too much: wait ten minutes or ask the user")

type Entry struct {
	At      time.Time `json:"at"`
	From    string    `json:"from"`
	Name    string    `json:"name"`
	Machine string    `json:"machine,omitempty"`
	To      string    `json:"to"`
	// Typed is the name the sender gave, when To was found from it.
	Typed string `json:"typed,omitempty"`
}

type Book struct {
	entries sharedlist.File[Entry]
	folders sharedlist.File[string]
}

func Beside(config string) *Book {
	return &Book{
		entries: sharedlist.File[Entry]{Path: config + ".messages"},
		folders: sharedlist.File[string]{Path: config + ".open-projects"},
	}
}

// Count holds both ways of an exchange: two sessions that answer each other never end by themselves.
func (b *Book) Count(ctx context.Context, e Entry) error {
	full := false
	err := b.entries.Change(ctx, func(list []Entry) []Entry {
		if full = recent(list, e) >= perWindow; full {
			return list
		}
		list = append(list, e)
		return list[max(0, len(list)-entryKept):]
	})
	if err == nil && full {
		return ErrTooMany
	}
	return err
}

// Full tells without counting, for a message that may not arrive.
func (b *Book) Full(e Entry) (bool, error) {
	list, err := b.entries.Read()
	for _, old := range slices.Backward(list) {
		if old.From == e.From && old.Machine == e.Machine && old.Typed == e.To && e.To != "" {
			e.To = old.To
			break
		}
	}
	return recent(list, e) >= perWindow, err
}

// Note counts a message that has arrived, whatever the limit.
func (b *Book) Note(ctx context.Context, e Entry) error {
	return b.entries.Change(ctx, func(list []Entry) []Entry {
		list = append(list, e)
		return list[max(0, len(list)-entryKept):]
	})
}

func recent(list []Entry, e Entry) int {
	count := 0
	for _, old := range list {
		if e.At.Sub(old.At) < window && (old.From == e.From && old.To == e.To || old.From == e.To && old.To == e.From) {
			count++
		}
	}
	return count
}

func (b *Book) Open(ctx context.Context, folder string) error {
	folder, err := real(folder)
	if err != nil {
		return err
	}
	return b.folders.Change(ctx, func(list []string) []string { return append(without(list, folder), folder) })
}

func (b *Book) Close(ctx context.Context, folder string) error {
	// A folder that has been removed can still be closed.
	if found, err := real(folder); err == nil {
		folder = found
	}
	return b.folders.Change(ctx, func(list []string) []string { return without(list, folder) })
}

func (b *Book) IsOpen(folder string) (bool, error) {
	folder, err := real(folder)
	if err != nil {
		return false, err
	}
	list, err := b.folders.Read()
	if err != nil {
		return false, err
	}
	for _, open := range list {
		rel, err := filepath.Rel(open, folder)
		if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return true, nil
		}
	}
	return false, nil
}

func (b *Book) Folders() ([]string, error) { return b.folders.Read() }

func without(list []string, folder string) []string {
	kept := []string{}
	for _, one := range list {
		if one != folder {
			kept = append(kept, one)
		}
	}
	return kept
}

// A link inside an open project must not open what it points to.
func real(folder string) (string, error) {
	folder, err := filepath.Abs(folder)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(folder)
}
