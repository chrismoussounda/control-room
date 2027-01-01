package message

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/chrismoussounda/control-room/internal/session"
)

func TestAnExchangeIsStoppedWhicheverSideWrites(t *testing.T) {
	book, now := Beside(filepath.Join(t.TempDir(), "agent.json")), time.Now()
	for i := range perWindow {
		from, to := "a", "b"
		if i%2 == 1 {
			from, to = to, from
		}
		if err := book.Count(t.Context(), Entry{At: now, From: from, To: to}); err != nil {
			t.Fatalf("message %d: %v", i, err)
		}
	}
	if err := book.Count(t.Context(), Entry{At: now, From: "a", To: "b"}); !errors.Is(err, ErrTooMany) {
		t.Errorf("one too many: %v", err)
	}
	if err := book.Count(t.Context(), Entry{At: now, From: "a", To: "c"}); err != nil {
		t.Errorf("another session: %v", err)
	}
	if err := book.Count(t.Context(), Entry{At: now.Add(window), From: "a", To: "b"}); err != nil {
		t.Errorf("later: %v", err)
	}
}

func TestANameIsKnownByTheSessionItReached(t *testing.T) {
	book := Beside(filepath.Join(t.TempDir(), "agent.json"))
	now := time.Now()
	for i := range perWindow + 1 {
		e := Entry{At: now, From: "a", To: "id", Typed: "api", Machine: "cloud"}
		if i%2 == 0 {
			e = Entry{At: now, From: "id", To: "a", Machine: "cloud"}
		}
		if err := book.Note(t.Context(), e); err != nil {
			t.Fatal(err)
		}
	}
	for to, want := range map[string]bool{"api": true, "id": true, "other": false} {
		if full, err := book.Full(Entry{At: now, From: "a", To: to, Machine: "cloud"}); err != nil || full != want {
			t.Errorf("%s: %v, %v", to, full, err)
		}
	}
}

func TestOnlyOpenProjectsTakeMessages(t *testing.T) {
	root := t.TempDir()
	folder := func(name string) string {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(path, 0o700); err != nil {
			t.Fatal(err)
		}
		return path
	}
	shop, inside, beside := folder("shop"), folder("shop/web"), folder("shop-work")
	book := Beside(filepath.Join(root, "agent.json"))
	sent := 0
	gate := Gate{
		Book: book,
		Sessions: func(context.Context) ([]session.Session, error) {
			return []session.Session{{ID: "in", Cwd: inside}, {ID: "out", Cwd: beside}}, nil
		},
		Service: Service{Inbox: func(context.Context, string) (session.Inbox, error) {
			sent++
			return session.Inbox{}, session.ErrNoInbox
		}},
		Answer: func(string, string) string { return "" },
	}
	take := func(to, from string) error {
		_, err := gate.Take(t.Context(), Incoming{ID: "m", From: from, MachineID: "1", To: to, Text: "x"})
		return err
	}

	if err := take("in", "a"); !errors.Is(err, ErrClosed) || sent != 0 {
		t.Fatalf("closed at first: %v, sent %d", err, sent)
	}
	if err := book.Open(t.Context(), shop); err != nil {
		t.Fatal(err)
	}
	if err := take("in", "a"); !errors.Is(err, session.ErrNoInbox) || sent != 1 {
		t.Errorf("open: %v, sent %d", err, sent)
	}
	if err := take("out", "a"); !errors.Is(err, ErrClosed) {
		t.Errorf("a folder whose name begins the same: %v", err)
	}
	if err := take("in", `a" & calc`); !errors.Is(err, ErrInvalid) {
		t.Errorf("an id that is a command: %v", err)
	}
	if err := book.Close(t.Context(), shop); err != nil {
		t.Fatal(err)
	}
	if err := take("in", "a"); !errors.Is(err, ErrClosed) || sent != 1 {
		t.Errorf("closed again: %v, sent %d", err, sent)
	}
}
