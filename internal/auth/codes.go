package auth

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/chrismoussounda/control-room/internal/store"
)

const (
	PurposeMachine = "machine"
	PurposePasskey = "passkey"

	codeLife = 10 * time.Minute
	// A code has about 40 bits; at this rate guessing one within its life is out of reach.
	triesPerWindow = 5
	tryWindow      = time.Minute
)

var (
	ErrBadCode      = errors.New("the code is wrong or has expired")
	ErrTooManyTries = errors.New("too many wrong codes, wait a minute")
)

// Codes issues and spends the one-time codes that let a machine or a new device in.
type Codes struct {
	store *store.Store
	now   func() time.Time

	mu     sync.Mutex
	failed []time.Time
}

func NewCodes(s *store.Store, now func() time.Time) *Codes {
	return &Codes{store: s, now: now}
}

func (c *Codes) Issue(ctx context.Context, purpose string) (string, time.Time, error) {
	code := newCode()
	expiresAt := c.now().Add(codeLife).UTC().Truncate(time.Second)
	if err := c.store.AddCode(ctx, hashCode(code), purpose, expiresAt); err != nil {
		return "", time.Time{}, err
	}
	return code, expiresAt, nil
}

func (c *Codes) Spend(ctx context.Context, purpose, code string) error {
	now := c.now()
	// The try is counted before the lookup, so that tries sent together cannot all slip past the limit.
	if !c.reserve(now) {
		return ErrTooManyTries
	}
	err := c.store.UseCode(ctx, hashCode(code), purpose, now)
	if errors.Is(err, store.ErrNotFound) {
		return ErrBadCode
	}
	c.release(now)
	return err
}

func (c *Codes) reserve(now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	recent := c.failed[:0]
	for _, at := range c.failed {
		if now.Sub(at) < tryWindow {
			recent = append(recent, at)
		}
	}
	c.failed = recent
	if len(recent) >= triesPerWindow {
		return false
	}
	c.failed = append(c.failed, now)
	return true
}

func (c *Codes) release(now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i, at := range c.failed {
		if at.Equal(now) {
			c.failed = append(c.failed[:i], c.failed[i+1:]...)
			return
		}
	}
}
