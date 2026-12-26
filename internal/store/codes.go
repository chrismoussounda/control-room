package store

import (
	"context"
	"fmt"
	"time"
)

func (s *Store) AddCode(ctx context.Context, hash []byte, purpose string, expiresAt time.Time) error {
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO codes (hash, purpose, expires_at) VALUES (?, ?, ?)", hash, purpose, expiresAt.Unix())
	if err != nil {
		return fmt.Errorf("add a %s code: %w", purpose, err)
	}
	return nil
}

// UseCode spends the code: a second call with the same code returns ErrNotFound.
func (s *Store) UseCode(ctx context.Context, hash []byte, purpose string, now time.Time) error {
	if _, err := s.db.ExecContext(ctx, "DELETE FROM codes WHERE expires_at <= ?", now.Unix()); err != nil {
		return fmt.Errorf("drop the expired codes: %w", err)
	}
	return s.changeOne(ctx, "use a "+purpose+" code",
		"DELETE FROM codes WHERE hash = ? AND purpose = ?", hash, purpose)
}
