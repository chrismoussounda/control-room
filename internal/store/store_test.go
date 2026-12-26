package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(context.Background(), filepath.Join(t.TempDir(), "hub.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestOpenKeepsDataAcrossRuns(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "hub with space.db")
	first, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	created := time.Unix(1_800_000_000, 0).UTC()
	if err := first.AddMachine(ctx, Machine{ID: "m1", Name: "desk", CreatedAt: created}, []byte("hash")); err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}

	second, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close() //nolint:errcheck
	list, err := second.Machines(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != "m1" || !list[0].CreatedAt.Equal(created) || list[0].LastSeenAt != nil {
		t.Fatalf("machines after reopening = %+v", list)
	}
}

func TestMachines(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	created := time.Unix(1_800_000_000, 0).UTC()
	for _, m := range []Machine{{ID: "b", Name: "laptop", CreatedAt: created}, {ID: "a", Name: "desk", CreatedAt: created}} {
		if err := s.AddMachine(ctx, m, []byte("hash-"+m.ID)); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.AddMachine(ctx, Machine{ID: "c", Name: "other", CreatedAt: created}, []byte("hash-a")); err == nil {
		t.Fatal("two machines share one token")
	}

	found, err := s.MachineByToken(ctx, []byte("hash-b"))
	if err != nil || found.Name != "laptop" {
		t.Fatalf("MachineByToken = %+v, %v", found, err)
	}
	if _, err := s.MachineByToken(ctx, []byte("unknown")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown token: %v", err)
	}

	seen := created.Add(time.Hour)
	if err := s.TouchMachine(ctx, "a", seen); err != nil {
		t.Fatal(err)
	}
	list, err := s.Machines(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].Name != "desk" || list[0].LastSeenAt == nil || !list[0].LastSeenAt.Equal(seen) {
		t.Fatalf("machines = %+v", list)
	}

	if err := s.RemoveMachine(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	if err := s.RemoveMachine(ctx, "a"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("removing twice: %v", err)
	}
	if err := s.TouchMachine(ctx, "a", seen); !errors.Is(err, ErrNotFound) {
		t.Fatalf("touching a removed machine: %v", err)
	}
}

func TestCodes(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	now := time.Unix(1_800_000_000, 0)
	if err := s.AddCode(ctx, []byte("fresh"), "machine", now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := s.AddCode(ctx, []byte("old"), "machine", now); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		hash    string
		purpose string
		want    error
	}{
		{"wrong purpose", "fresh", "passkey", ErrNotFound},
		{"expired", "old", "machine", ErrNotFound},
		{"unknown", "nope", "machine", ErrNotFound},
		{"valid", "fresh", "machine", nil},
		{"spent", "fresh", "machine", ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := s.UseCode(ctx, []byte(tt.hash), tt.purpose, now); !errors.Is(err, tt.want) {
				t.Fatalf("UseCode = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestJournalReturnsTheNewestFirst(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	at := time.Unix(1_800_000_000, 0).UTC()
	for i, kind := range []string{KindLogin, KindMachineEnrolled, KindTerminalOpened} {
		entry := Entry{At: at.Add(time.Duration(i) * time.Minute), Kind: kind, Machine: "desk", Detail: "d"}
		if err := s.Record(ctx, entry); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := s.Journal(ctx, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Kind != KindTerminalOpened || entries[1].Kind != KindMachineEnrolled ||
		!entries[0].At.Equal(at.Add(2*time.Minute)) || entries[0].Machine != "desk" {
		t.Fatalf("journal = %+v", entries)
	}
}
