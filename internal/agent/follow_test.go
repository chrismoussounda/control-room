package agent

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFollowRunsAgainWithTheNewConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agent.json")
	first := Config{Hub: "http://localhost:7420", MachineID: "a", Token: "one"}
	second := Config{Hub: "https://hub.example", MachineID: "b", Token: "two"}
	if err := Save(path, first); err != nil {
		t.Fatal(err)
	}
	ended := errors.New("ended")
	var seen []Config
	err := Follow(t.Context(), path, time.Millisecond, func(ctx context.Context, cfg Config) error {
		seen = append(seen, cfg)
		if len(seen) == 2 {
			return ended
		}
		// A file that cannot be read for a while changes nothing.
		if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
			t.Error(err)
		}
		select {
		case <-ctx.Done():
			t.Error("stopped by a broken file")
		case <-time.After(50 * time.Millisecond):
		}
		if err := Save(path, second); err != nil {
			t.Error(err)
		}
		select {
		case <-ctx.Done():
		case <-time.After(10 * time.Second):
			t.Error("the new config was not noticed")
		}
		return nil
	})
	if !errors.Is(err, ended) || len(seen) != 2 || seen[0] != first || seen[1] != second {
		t.Errorf("%v, seen %+v", err, seen)
	}
}

func TestFollowEndsWithItsContext(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agent.json")
	if err := Save(path, Config{Hub: "http://localhost:7420", Token: "one"}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	runs := 0
	err := Follow(ctx, path, time.Millisecond, func(ctx context.Context, _ Config) error {
		runs++
		cancel()
		<-ctx.Done()
		return nil
	})
	if err != nil || runs != 1 {
		t.Errorf("%v after %d runs", err, runs)
	}
}
