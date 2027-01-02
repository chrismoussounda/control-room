package store

import (
	"context"
	"fmt"
	"time"
)

const (
	KindLogin           = "login"
	KindPasskeyAdded    = "passkey_added"
	KindMachineEnrolled = "machine_enrolled"
	KindMachineRevoked  = "machine_revoked"
	KindTerminalOpened  = "terminal_opened"
	KindTerminalClosed  = "terminal_closed"
	KindSessionTaken    = "session_taken"
	KindApprovalYes     = "approval_yes"
	KindApprovalNo      = "approval_no"
	KindMessageSent     = "message_sent"
	KindFileSent        = "file_sent"

	journalKept = 5000
)

// Entry keeps the machine's name, not its id: the line must still read after the machine is revoked.
type Entry struct {
	ID      int64     `json:"id"`
	At      time.Time `json:"at"`
	Kind    string    `json:"kind"`
	Machine string    `json:"machine"`
	Detail  string    `json:"detail"`
}

func (s *Store) Record(ctx context.Context, e Entry) error {
	result, err := s.db.ExecContext(ctx,
		"INSERT INTO journal (at, kind, machine, detail) VALUES (?, ?, ?, ?)", e.At.Unix(), e.Kind, e.Machine, e.Detail)
	if err != nil {
		return fmt.Errorf("record a %s in the journal: %w", e.Kind, err)
	}
	if id, err := result.LastInsertId(); err == nil {
		_, _ = s.db.ExecContext(ctx, "DELETE FROM journal WHERE id <= ?", id-journalKept)
	}
	return nil
}

func (s *Store) Journal(ctx context.Context, limit int) ([]Entry, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT id, at, kind, machine, detail FROM journal ORDER BY id DESC LIMIT ?", limit)
	if err != nil {
		return nil, fmt.Errorf("read the journal: %w", err)
	}
	defer rows.Close() //nolint:errcheck
	entries := []Entry{}
	for rows.Next() {
		var (
			e  Entry
			at int64
		)
		if err := rows.Scan(&e.ID, &at, &e.Kind, &e.Machine, &e.Detail); err != nil {
			return nil, fmt.Errorf("read the journal: %w", err)
		}
		e.At = time.Unix(at, 0).UTC()
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read the journal: %w", err)
	}
	return entries, nil
}
