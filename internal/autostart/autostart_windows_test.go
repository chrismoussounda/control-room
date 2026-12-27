package autostart

import (
	"errors"
	"strings"
	"testing"

	"golang.org/x/sys/windows/registry"
)

const (
	trialKey      = `Software\RegieAutostartTest`
	trialApproved = `Software\RegieAutostartTestApproved`
)

func entry(t *testing.T, path, name string) (string, error) {
	t.Helper()
	key, err := registry.OpenKey(registry.CURRENT_USER, path, registry.QUERY_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	defer key.Close() //nolint:errcheck
	value, _, err := key.GetStringValue(name)
	return value, err
}

func TestOnAndOff(t *testing.T) {
	t.Cleanup(func() {
		_ = registry.DeleteKey(registry.CURRENT_USER, trialKey)
		_ = registry.DeleteKey(registry.CURRENT_USER, trialApproved)
	})
	if err := remove(trialKey, "Regie agent"); err != nil {
		t.Fatalf("off before anything is there: %v", err)
	}
	p := Program{Name: "Regie agent", Exe: `C:\my tools\agent.exe`, Args: []string{"connect", "-background=true"}}
	approved, _, err := registry.CreateKey(registry.CURRENT_USER, trialApproved, registry.SET_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	defer approved.Close() //nolint:errcheck
	if err := approved.SetBinaryValue(p.Name, []byte{3, 0, 0, 0}); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := on(trialKey, trialApproved, p); err != nil {
			t.Fatal(err)
		}
	}
	line, err := entry(t, trialKey, p.Name)
	if err != nil || !strings.HasSuffix(line, `\conhost.exe --headless "C:\my tools\agent.exe" connect -background=true`) {
		t.Errorf("line %q, %v", line, err)
	}
	if _, err := entry(t, trialApproved, p.Name); !errors.Is(err, registry.ErrNotExist) {
		t.Errorf("still turned off: %v", err)
	}
	for range 2 {
		if err := remove(trialKey, p.Name); err != nil {
			t.Fatal(err)
		}
	}
	if line, err := entry(t, trialKey, p.Name); !errors.Is(err, registry.ErrNotExist) {
		t.Errorf("still there: %q, %v", line, err)
	}
}

func TestALineWindowsWouldNotRunIsRefused(t *testing.T) {
	p := Program{Name: "Regie agent", Exe: `C:\` + strings.Repeat("d", 260) + `\agent.exe`}
	if err := on(trialKey, trialApproved, p); !errors.Is(err, ErrTooLong) {
		t.Errorf("got %v, want ErrTooLong", err)
	}
}
