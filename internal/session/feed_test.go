package session

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

type fakeSource struct {
	dir string

	mu   sync.Mutex
	list []Session
}

func (s *fakeSource) List(context.Context) ([]Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.list, nil
}

func (s *fakeSource) SessionDirs() ([]string, error) { return []string{s.dir}, nil }

func (s *fakeSource) set(list []Session) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.list = list
}

func next(t *testing.T, updates <-chan []Session) []Session {
	t.Helper()
	select {
	case list := <-updates:
		return list
	case <-time.After(10 * time.Second):
		t.Fatal("no update from the feed")
		return nil
	}
}

func TestFeedRefreshesWhenASessionFileChanges(t *testing.T) {
	source := &fakeSource{dir: t.TempDir(), list: []Session{}}
	feed := NewFeed()
	_, _, updates, cancel := feed.Subscribe()
	defer cancel()
	go feed.Run(t.Context(), source, time.Hour)
	if first := next(t, updates); len(first) != 0 {
		t.Fatalf("first list %+v, want none", first)
	}

	source.set([]Session{{ID: "a", Status: StatusBusy}})
	if err := os.WriteFile(filepath.Join(source.dir, "100.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}

	if list := next(t, updates); len(list) != 1 || list[0].ID != "a" {
		t.Errorf("list after the file change = %+v", list)
	}
}

func TestFeedRefreshesOnEveryTick(t *testing.T) {
	source := &fakeSource{dir: t.TempDir(), list: []Session{}}
	feed := NewFeed()
	_, _, updates, cancel := feed.Subscribe()
	defer cancel()
	go feed.Run(t.Context(), source, 20*time.Millisecond)
	next(t, updates)

	source.set([]Session{{ID: "a", ContextTokens: 5}})

	if list := next(t, updates); len(list) != 1 || list[0].ContextTokens != 5 {
		t.Errorf("list after a tick = %+v", list)
	}
}

func TestFeedPublishesOnlyChangesAndKeepsTheNewestForASlowSubscriber(t *testing.T) {
	feed := NewFeed()
	feed.Publish([]Session{{ID: "a"}})
	current, known, updates, cancel := feed.Subscribe()
	defer cancel()
	if !known || len(current) != 1 {
		t.Fatalf("current = %+v (known %t), want the published list", current, known)
	}

	feed.Publish([]Session{{ID: "a"}})
	select {
	case list := <-updates:
		t.Fatalf("an unchanged list was sent again: %+v", list)
	default:
	}

	feed.Publish([]Session{{ID: "b"}})
	feed.Publish([]Session{{ID: "c"}})
	if list := next(t, updates); list[0].ID != "c" {
		t.Errorf("slow subscriber got %+v, want the newest list", list)
	}
}
