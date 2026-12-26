package store

import (
	"context"
	"fmt"
	"time"
)

// A passkey's credential is kept as the JSON the WebAuthn library reads and writes.
func (s *Store) AddPasskey(ctx context.Context, id, credential []byte, at time.Time) error {
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO passkeys (id, credential, created_at) VALUES (?, ?, ?)", id, string(credential), at.Unix())
	if err != nil {
		return fmt.Errorf("add a passkey: %w", err)
	}
	return nil
}

func (s *Store) UpdatePasskey(ctx context.Context, id, credential []byte) error {
	return s.changeOne(ctx, "update a passkey",
		"UPDATE passkeys SET credential = ? WHERE id = ?", string(credential), id)
}

func (s *Store) Passkeys(ctx context.Context) ([][]byte, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT credential FROM passkeys ORDER BY created_at, id")
	if err != nil {
		return nil, fmt.Errorf("list the passkeys: %w", err)
	}
	defer rows.Close() //nolint:errcheck
	var list [][]byte
	for rows.Next() {
		var credential string
		if err := rows.Scan(&credential); err != nil {
			return nil, fmt.Errorf("list the passkeys: %w", err)
		}
		list = append(list, []byte(credential))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list the passkeys: %w", err)
	}
	return list, nil
}

func (s *Store) AddLogin(ctx context.Context, tokenHash []byte, expiresAt, now time.Time) error {
	if _, err := s.db.ExecContext(ctx, "DELETE FROM logins WHERE expires_at <= ?", now.Unix()); err != nil {
		return fmt.Errorf("drop the expired logins: %w", err)
	}
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO logins (token_hash, expires_at) VALUES (?, ?)", tokenHash, expiresAt.Unix())
	if err != nil {
		return fmt.Errorf("add a login: %w", err)
	}
	return nil
}

func (s *Store) LoginValid(ctx context.Context, tokenHash []byte, now time.Time) (bool, error) {
	var found int
	err := s.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM logins WHERE token_hash = ? AND expires_at > ?", tokenHash, now.Unix()).Scan(&found)
	if err != nil {
		return false, fmt.Errorf("check a login: %w", err)
	}
	return found == 1, nil
}

func (s *Store) RemoveLogin(ctx context.Context, tokenHash []byte) error {
	if _, err := s.db.ExecContext(ctx, "DELETE FROM logins WHERE token_hash = ?", tokenHash); err != nil {
		return fmt.Errorf("remove a login: %w", err)
	}
	return nil
}
