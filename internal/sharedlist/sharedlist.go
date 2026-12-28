// Package sharedlist keeps a list in a file that several processes of a machine read and change.
package sharedlist

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/chrismoussounda/control-room/internal/agent"
)

const (
	lockLimit = 5 * time.Second
	lockRetry = 50 * time.Millisecond
	readLimit = time.Second
	readRetry = 5 * time.Millisecond
)

var errBroken = errors.New("the list cannot be read")

type File[T any] struct{ Path string }

func (f File[T]) Read() ([]T, error) {
	content, err := ReadFile(f.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return []T{}, nil
	}
	if err != nil {
		return nil, err
	}
	list := []T{}
	if err := json.Unmarshal(content, &list); err != nil {
		return nil, fmt.Errorf("%w: %w", errBroken, err)
	}
	return list, nil
}

// ReadFile tries for a moment: Windows refuses while the file is being replaced.
func ReadFile(path string) ([]byte, error) {
	for deadline := time.Now().Add(readLimit); ; time.Sleep(readRetry) {
		content, err := os.ReadFile(path) //nolint:gosec // named by the caller
		if err == nil || errors.Is(err, fs.ErrNotExist) || time.Now().After(deadline) {
			return content, err
		}
	}
}

func (f File[T]) Change(ctx context.Context, apply func([]T) []T) error {
	release, err := f.lock(ctx)
	if err != nil {
		return err
	}
	defer release()
	list, err := f.Read()
	if errors.Is(err, errBroken) {
		// Left as it is, a broken file would stop every change from now on.
		list, err = nil, nil
	}
	if err != nil {
		return err
	}
	content, err := json.Marshal(apply(list))
	if err != nil {
		return err
	}
	return agent.ReplaceFile(f.Path, content)
}

func (f File[T]) lock(ctx context.Context) (release func(), err error) {
	if err := os.MkdirAll(filepath.Dir(f.Path), 0o700); err != nil {
		return nil, err
	}
	for deadline := time.Now().Add(lockLimit); ; {
		release, err := agent.Lock(f.Path)
		if err == nil {
			return release, nil
		}
		if !errors.Is(err, agent.ErrRunning) {
			return nil, err
		}
		if time.Now().After(deadline) {
			return nil, errors.New("another process keeps the list")
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(lockRetry):
		}
	}
}
