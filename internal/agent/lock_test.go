package agent

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestLockLetsOneAgentRunPerConfig(t *testing.T) {
	config := filepath.Join(t.TempDir(), "regie", "agent.json")
	release, err := Lock(config)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Lock(config); !errors.Is(err, ErrRunning) {
		t.Errorf("second agent: %v, want ErrRunning", err)
	}
	other, err := Lock(config + "2")
	if err != nil {
		t.Errorf("another config: %v", err)
	} else {
		other()
	}
	release()
	again, err := Lock(config)
	if err != nil {
		t.Fatalf("after the first has gone: %v", err)
	}
	again()
}
