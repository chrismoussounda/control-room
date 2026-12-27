package autostart

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"unicode/utf16"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	runKey = `Software\Microsoft\Windows\CurrentVersion\Run`
	// Turning an entry off in the Task Manager is kept here, and outlives the entry.
	approvedKey = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`
	// Windows does not run a longer line: https://learn.microsoft.com/windows/win32/setupapi/run-and-runonce-registry-keys
	lineLimit = 260
)

func On(p Program) error { return on(runKey, approvedKey, p) }

func Off(name string) error { return remove(runKey, name) }

func on(path, approvedPath string, p Program) error {
	line, err := startLine(p)
	if err != nil {
		return err
	}
	key, _, err := registry.CreateKey(registry.CURRENT_USER, path, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("open the start-up list: %w", err)
	}
	defer key.Close() //nolint:errcheck
	if err := key.SetStringValue(p.Name, line); err != nil {
		return fmt.Errorf("write the start-up list: %w", err)
	}
	return remove(approvedPath, p.Name)
}

func remove(path, name string) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, path, registry.SET_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("open the start-up list: %w", err)
	}
	defer key.Close() //nolint:errcheck
	if err := key.DeleteValue(name); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return fmt.Errorf("write the start-up list: %w", err)
	}
	return nil
}

// A console program started at sign-in opens a window that stays; a headless console host shows none.
func startLine(p Program) (string, error) {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return "", fmt.Errorf("find the system folder: %w", err)
	}
	host := filepath.Join(system, "conhost.exe")
	if _, err := os.Stat(host); err != nil {
		return "", fmt.Errorf("find the console host: %w", err)
	}
	line := windows.ComposeCommandLine(append([]string{host, "--headless", p.Exe}, p.Args...))
	if len(utf16.Encode([]rune(line))) > lineLimit {
		return "", fmt.Errorf("%w: %s", ErrTooLong, line)
	}
	return line, nil
}
