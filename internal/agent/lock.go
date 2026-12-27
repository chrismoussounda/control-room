package agent

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

var ErrRunning = errors.New("an agent already runs for this machine")

// Lock keeps a second agent from using the same config: the hub holds one link per machine, so two
// agents would take it from each other without end. The system frees the lock when the process ends.
func Lock(configPath string) (release func(), err error) {
	path := configPath + ".lock"
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("lock %s: %w", configPath, err)
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600) //nolint:gosec // the path is the operator's own choice
	if err != nil {
		return nil, fmt.Errorf("lock %s: %w", configPath, err)
	}
	if err := lockFile(file); err != nil {
		_ = file.Close()
		return nil, err
	}
	return func() { _ = file.Close() }, nil
}
