package autostart

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const systemctlLimit = 30 * time.Second

var errUnwritable = errors.New("systemd takes no line break here, nor a quote or a backslash in the path of the program")

// On adds a systemd unit of the user. With lingering on (loginctl enable-linger) it starts with the
// machine, before anyone signs in.
func On(p Program) error {
	text, err := unit(p, os.Getenv("PATH"))
	if err != nil {
		return err
	}
	path, err := unitPath(p.Name)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create the folder of the units: %w", err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil { //nolint:gosec // in the user's own settings
		return fmt.Errorf("write the unit: %w", err)
	}
	if err := systemctl("daemon-reload"); err != nil {
		return err
	}
	return systemctl("enable", filepath.Base(path))
}

func Off(name string) error {
	path, err := unitPath(name)
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) { //nolint:gosec // in the user's own settings
		return nil
	}
	if err := systemctl("disable", filepath.Base(path)); err != nil {
		return err
	}
	if err := os.Remove(path); err != nil { //nolint:gosec // as above
		return fmt.Errorf("remove the unit: %w", err)
	}
	return systemctl("daemon-reload")
}

func unitPath(name string) (string, error) {
	settings, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find the settings folder: %w", err)
	}
	return filepath.Join(settings, "systemd", "user", strings.ReplaceAll(strings.ToLower(name), " ", "-")+".service"), nil
}

// unit keeps the PATH of the person who asks: systemd gives a shorter one, without the folder where
// Claude Code is installed. When the memory runs out and the kernel ends a program started from a
// terminal of the agent, the agent and the other terminals go on.
func unit(p Program, path string) (string, error) {
	if strings.ContainsAny(p.Exe, "\"'\\") {
		return "", errUnwritable
	}
	words := make([]string, 0, len(p.Args)+1)
	for _, word := range append([]string{p.Exe}, p.Args...) {
		words = append(words, quote(word))
	}
	text := []string{
		"[Unit]", "Description=" + strings.ReplaceAll(p.Name, "%", "%%"), "",
		"[Service]",
		// The colon keeps systemd from replacing $NAME in the words.
		"ExecStart=:" + strings.Join(words, " "),
		"Environment=" + quote("PATH="+path),
		"Restart=on-failure", "RestartSec=5", "OOMPolicy=continue", "",
		"[Install]", "WantedBy=default.target", "",
	}
	for _, line := range text {
		if strings.ContainsAny(line, "\r\n") {
			return "", errUnwritable
		}
	}
	return strings.Join(text, "\n"), nil
}

func quote(word string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "%", "%%").Replace(word) + `"`
}

func systemctl(args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), systemctlLimit)
	defer cancel()
	output, err := exec.CommandContext(ctx, "systemctl", append([]string{"--user"}, args...)...).CombinedOutput() //nolint:gosec // words of this package
	if err != nil {
		return fmt.Errorf("systemctl --user %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(output)))
	}
	return nil
}
