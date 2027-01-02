package agent

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

const (
	renameLimit = time.Second
	renameRetry = 10 * time.Millisecond
)

var ErrNotEnrolled = errors.New("this machine is not enrolled, run: agent enrol -hub <url> -code <code>")

type Config struct {
	Hub       string `json:"hub"`
	MachineID string `json:"machineId"`
	Token     string `json:"token"`
}

func DefaultConfigPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find the settings folder: %w", err)
	}
	return filepath.Join(dir, "regie", "agent.json"), nil
}

// A machine linked to several hubs has one agent for each, in folders regie, regie-vps and so on.
func ConfigPaths() ([]string, error) {
	first, err := DefaultConfigPath()
	if err != nil {
		return nil, err
	}
	others, err := filepath.Glob(filepath.Join(filepath.Dir(filepath.Dir(first)), "regie-*", "agent.json"))
	return append([]string{first}, others...), err
}

// SharedPath is the config beside which the agents of this machine keep what they have in common: the hooks
// of the sessions cannot know which hub the user is on. A config kept anywhere else, as for a trial, stays apart.
func SharedPath(config string) (string, error) {
	paths, err := ConfigPaths()
	if err != nil {
		return "", err
	}
	asked, err := os.Stat(config)
	if err != nil {
		// Not enrolled yet, so no other agent can be meant.
		return config, nil //nolint:nilerr // as above
	}
	for _, path := range paths {
		if known, err := os.Stat(path); err == nil && os.SameFile(asked, known) {
			return paths[0], nil
		}
	}
	return config, nil
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path) //nolint:gosec // the path is the operator's own choice
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, ErrNotEnrolled
	}
	if err != nil {
		return Config{}, fmt.Errorf("read %s: %w", path, err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("read %s: %w", path, err)
	}
	if cfg.Hub == "" || cfg.Token == "" {
		return Config{}, fmt.Errorf("read %s: %w", path, ErrNotEnrolled)
	}
	return cfg, nil
}

// Save keeps the file for its owner alone: the token in it opens a link that can start shells.
func Save(path string, cfg Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := ReplaceFile(path, data); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

// ReplaceFile puts a new file in place of the old one, whose wider permissions would otherwise stay.
func ReplaceFile(path string, data []byte) error {
	file, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	if err = errors.Join(err, file.Close()); err == nil {
		err = rename(file.Name(), path)
	}
	if err != nil {
		_ = os.Remove(file.Name())
	}
	return err
}

// rename tries for a moment: Windows refuses while an agent that runs is reading the old file.
func rename(from, to string) error {
	for deadline := time.Now().Add(renameLimit); ; time.Sleep(renameRetry) {
		err := os.Rename(from, to)
		if !errors.Is(err, fs.ErrPermission) || time.Now().After(deadline) {
			return err
		}
	}
}

func (c Config) ConnectURL() (string, error) {
	return hubURL(c.Hub, "/api/agents/connect", map[string]string{"http": "ws", "https": "wss"})
}

func (c Config) MessageURL(machine string) (string, error) {
	base, err := hubURL(c.Hub, "/api/agents/messages/", map[string]string{"http": "http", "https": "https"})
	return base + url.PathEscape(machine), err
}

func hubURL(hub, path string, schemes map[string]string) (string, error) {
	u, err := url.Parse(hub)
	if err != nil {
		return "", fmt.Errorf("read the hub address %q: %w", hub, err)
	}
	scheme, known := schemes[u.Scheme]
	if !known || u.Host == "" {
		return "", fmt.Errorf("the hub address %q must start with http:// or https://", hub)
	}
	return (&url.URL{Scheme: scheme, Host: u.Host, Path: path}).String(), nil
}
