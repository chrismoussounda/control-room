package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type Machine struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	CreatedAt  time.Time  `json:"createdAt"`
	LastSeenAt *time.Time `json:"lastSeenAt"`
}

func (s *Store) AddMachine(ctx context.Context, m Machine, tokenHash []byte) error {
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO machines (id, name, token_hash, created_at) VALUES (?, ?, ?, ?)",
		m.ID, m.Name, tokenHash, m.CreatedAt.Unix())
	if err != nil {
		return fmt.Errorf("add the machine %s: %w", m.Name, err)
	}
	return nil
}

func (s *Store) Machines(ctx context.Context) ([]Machine, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT id, name, created_at, last_seen_at FROM machines ORDER BY name, id")
	if err != nil {
		return nil, fmt.Errorf("list the machines: %w", err)
	}
	defer rows.Close() //nolint:errcheck
	list := []Machine{}
	for rows.Next() {
		m, err := scanMachine(rows)
		if err != nil {
			return nil, fmt.Errorf("list the machines: %w", err)
		}
		list = append(list, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list the machines: %w", err)
	}
	return list, nil
}

func (s *Store) MachineByToken(ctx context.Context, tokenHash []byte) (Machine, error) {
	row := s.db.QueryRowContext(ctx,
		"SELECT id, name, created_at, last_seen_at FROM machines WHERE token_hash = ?", tokenHash)
	m, err := scanMachine(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Machine{}, ErrNotFound
	}
	if err != nil {
		return Machine{}, fmt.Errorf("find the machine of a token: %w", err)
	}
	return m, nil
}

func (s *Store) RemoveMachine(ctx context.Context, id string) error {
	return s.changeOne(ctx, "remove the machine "+id, "DELETE FROM machines WHERE id = ?", id)
}

func (s *Store) TouchMachine(ctx context.Context, id string, at time.Time) error {
	return s.changeOne(ctx, "mark the machine "+id+" as seen",
		"UPDATE machines SET last_seen_at = ? WHERE id = ?", at.Unix(), id)
}

func (s *Store) changeOne(ctx context.Context, action, query string, args ...any) error {
	result, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	if changed == 0 {
		return ErrNotFound
	}
	return nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanMachine(row scanner) (Machine, error) {
	var (
		m        Machine
		created  int64
		lastSeen sql.NullInt64
	)
	if err := row.Scan(&m.ID, &m.Name, &created, &lastSeen); err != nil {
		return Machine{}, err
	}
	m.CreatedAt = time.Unix(created, 0).UTC()
	if lastSeen.Valid {
		seen := time.Unix(lastSeen.Int64, 0).UTC()
		m.LastSeenAt = &seen
	}
	return m, nil
}
