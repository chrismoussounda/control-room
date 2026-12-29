package browser

import (
	"bufio"
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	pictureLimit = 8 << 20
	// A page asks again as soon as it has a picture: one that has not asked for this long has left.
	watchLimit = 15 * time.Second
)

// errUnwatched ends a watch that no page asked for in time.
var errUnwatched = errors.New("nobody watches the space")

// Picture is a JPEG of a space; At grows with each one.
type Picture struct {
	At   int64
	JPEG []byte
}

// watch follows a space and keeps its latest picture only: a slow page skips the ones in between.
type watch struct {
	cancel context.CancelFunc
	idle   *time.Timer

	mu     sync.Mutex
	latest Picture
	err    error
	// changed is closed, and replaced, at each new picture.
	changed chan struct{}
}

// Picture waits for one newer than after, until ctx ends; it then gives none, and no error.
func (s *Shared) Picture(ctx context.Context, space string, after int64) (Picture, error) {
	w := s.watch(space)
	for {
		w.mu.Lock()
		latest, err, changed := w.latest, w.err, w.changed
		w.mu.Unlock()
		// The numbers of an earlier watch may be ahead of this one's: only the same number is not new.
		if latest.JPEG != nil && latest.At != after {
			return latest, nil
		}
		if errors.Is(err, errUnwatched) {
			w = s.watch(space)
			continue
		}
		if err != nil {
			return Picture{}, err
		}
		select {
		case <-ctx.Done():
			return Picture{}, nil
		case <-changed:
		}
	}
}

func (s *Shared) watch(space string) *watch {
	s.mu.Lock()
	defer s.mu.Unlock()
	if w := s.watches[space]; w != nil {
		w.idle.Reset(watchLimit)
		return w
	}
	ctx, cancel := context.WithCancel(context.Background())
	w := &watch{cancel: cancel, idle: time.AfterFunc(watchLimit, cancel), changed: make(chan struct{})}
	s.watches[space] = w
	go func() {
		err := s.follow(ctx, space, w)
		s.mu.Lock()
		delete(s.watches, space)
		s.mu.Unlock()
		w.idle.Stop()
		cancel()
		w.tell(Picture{}, err)
	}()
	return w
}

func (w *watch) tell(picture Picture, err error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.latest, w.err = picture, err
	close(w.changed)
	w.changed = make(chan struct{})
}

// follow reads the pictures, sent as server-sent events, until the space closes or nobody watches.
func (s *Shared) follow(ctx context.Context, space string, w *watch) error {
	resp, err := s.ask(ctx, http.MethodGet, streamPath(space), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close() //nolint:errcheck
	lines := bufio.NewScanner(resp.Body)
	lines.Buffer(nil, pictureLimit)
	var at int64
	for lines.Scan() {
		encoded, found := strings.CutPrefix(lines.Text(), "data: ")
		if !found {
			continue
		}
		jpeg, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			continue
		}
		// In milliseconds, which JavaScript can hold exactly.
		at = max(at+1, time.Now().UnixMilli())
		w.tell(Picture{At: at, JPEG: jpeg}, nil)
	}
	if ctx.Err() != nil {
		return errUnwatched
	}
	if lines.Err() != nil {
		return ErrOff
	}
	return ErrGone
}
