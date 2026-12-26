package auth

import (
	"bytes"
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chrismoussounda/control-room/internal/store"
)

type clock struct{ at time.Time }

func (c *clock) now() time.Time { return c.at }

func newCodes(t *testing.T) (*Codes, *clock) {
	t.Helper()
	s, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "hub.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	c := &clock{at: time.Unix(1_800_000_000, 0)}
	return NewCodes(s, c.now), c
}

func TestCodeIsSpentOnce(t *testing.T) {
	ctx := context.Background()
	codes, c := newCodes(t)
	code, expiresAt, err := codes.Issue(ctx, PurposeMachine)
	if err != nil {
		t.Fatal(err)
	}
	if len(code) != 9 || code[4] != '-' || !expiresAt.Equal(c.at.Add(10*time.Minute)) {
		t.Fatalf("code %q expires at %v", code, expiresAt)
	}
	if err := codes.Spend(ctx, PurposePasskey, code); !errors.Is(err, ErrBadCode) {
		t.Fatalf("a machine code spent as a passkey code: %v", err)
	}
	typed := " " + strings.ToLower(strings.ReplaceAll(code, "-", " "))
	if err := codes.Spend(ctx, PurposeMachine, typed); err != nil {
		t.Fatalf("the code as a person types it: %v", err)
	}
	if err := codes.Spend(ctx, PurposeMachine, code); !errors.Is(err, ErrBadCode) {
		t.Fatalf("second use: %v", err)
	}
}

func TestCodeExpires(t *testing.T) {
	ctx := context.Background()
	codes, c := newCodes(t)
	code, _, err := codes.Issue(ctx, PurposeMachine)
	if err != nil {
		t.Fatal(err)
	}
	c.at = c.at.Add(10 * time.Minute)
	if err := codes.Spend(ctx, PurposeMachine, code); !errors.Is(err, ErrBadCode) {
		t.Fatalf("after its life: %v", err)
	}
}

func TestWrongCodesLockForAMinute(t *testing.T) {
	ctx := context.Background()
	codes, c := newCodes(t)
	code, _, err := codes.Issue(ctx, PurposeMachine)
	if err != nil {
		t.Fatal(err)
	}
	for range 5 {
		if err := codes.Spend(ctx, PurposeMachine, "AAAA-AAAA"); !errors.Is(err, ErrBadCode) {
			t.Fatalf("wrong code: %v", err)
		}
	}
	if err := codes.Spend(ctx, PurposeMachine, code); !errors.Is(err, ErrTooManyTries) {
		t.Fatalf("right code while locked: %v", err)
	}
	c.at = c.at.Add(time.Minute)
	if err := codes.Spend(ctx, PurposeMachine, code); err != nil {
		t.Fatalf("right code after the lock: %v", err)
	}
}

func TestWrongCodesSentTogetherStayLimited(t *testing.T) {
	codes, _ := newCodes(t)
	var looked atomic.Int32
	var tries sync.WaitGroup
	for range 40 {
		tries.Go(func() {
			switch err := codes.Spend(context.Background(), PurposeMachine, "AAAA-AAAA"); {
			case errors.Is(err, ErrBadCode):
				looked.Add(1)
			case !errors.Is(err, ErrTooManyTries):
				t.Errorf("wrong code: %v", err)
			}
		})
	}
	tries.Wait()
	if got := looked.Load(); got != triesPerWindow {
		t.Fatalf("%d codes were looked up, want %d", got, triesPerWindow)
	}
}

func TestRightCodesDoNotCountAsTries(t *testing.T) {
	ctx := context.Background()
	codes, _ := newCodes(t)
	for i := range triesPerWindow + 1 {
		code, _, err := codes.Issue(ctx, PurposeMachine)
		if err != nil {
			t.Fatal(err)
		}
		if err := codes.Spend(ctx, PurposeMachine, code); err != nil {
			t.Fatalf("right code %d: %v", i+1, err)
		}
	}
}

func TestTokens(t *testing.T) {
	first, firstHash := NewToken()
	second, secondHash := NewToken()
	if first == second || bytes.Equal(firstHash, secondHash) {
		t.Fatal("two tokens are the same")
	}
	if len(first) < 40 || !bytes.Equal(HashToken(first), firstHash) {
		t.Fatalf("token %q does not match its hash", first)
	}
}
