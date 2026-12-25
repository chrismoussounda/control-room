package session

import (
	"context"
	"path/filepath"
	"reflect"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

const fileChangeSettle = 200 * time.Millisecond

type Source interface {
	List(ctx context.Context) ([]Session, error)
	SessionDirs() ([]string, error)
}

type Feed struct {
	mu          sync.Mutex
	latest      []Session
	known       bool
	subscribers map[chan []Session]struct{}
}

func NewFeed() *Feed {
	return &Feed{subscribers: map[chan []Session]struct{}{}}
}

// Run refreshes the list when a session file changes and on every tick: a process that dies and a
// context that grows leave the session files untouched.
func (f *Feed) Run(ctx context.Context, source Source, every time.Duration) {
	changed := make(chan struct{}, 1)
	if watcher, err := fsnotify.NewWatcher(); err == nil {
		defer watcher.Close() //nolint:errcheck
		dirs, _ := source.SessionDirs()
		for _, dir := range dirs {
			_ = watcher.Add(dir)
		}
		go forwardChanges(ctx, watcher, changed)
	}
	ticker := time.NewTicker(every)
	defer ticker.Stop()

	for {
		if list, err := source.List(ctx); err == nil {
			f.Publish(list)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-changed:
		}
	}
}

func forwardChanges(ctx context.Context, watcher *fsnotify.Watcher, changed chan<- struct{}) {
	var settle <-chan time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case event, open := <-watcher.Events:
			if !open {
				return
			}
			// Claude Code rewrites a session file in several steps; one refresh after the last is enough.
			if filepath.Ext(event.Name) == ".json" {
				settle = time.After(fileChangeSettle)
			}
		case _, open := <-watcher.Errors:
			if !open {
				return
			}
		case <-settle:
			settle = nil
			select {
			case changed <- struct{}{}:
			default:
			}
		}
	}
}

func (f *Feed) Publish(list []Session) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.known && reflect.DeepEqual(f.latest, list) {
		return
	}
	f.latest, f.known = list, true
	for ch := range f.subscribers {
		// A subscriber only needs the newest list: one it has not read yet is replaced.
		select {
		case <-ch:
		default:
		}
		ch <- list
	}
}

func (f *Feed) Subscribe() (current []Session, known bool, updates <-chan []Session, cancel func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	ch := make(chan []Session, 1)
	f.subscribers[ch] = struct{}{}
	return f.latest, f.known, ch, func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		delete(f.subscribers, ch)
	}
}
