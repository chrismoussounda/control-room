package store

import (
	"context"
	"fmt"
	"time"
)

type Subscription struct {
	Endpoint string
	P256dh   string
	Auth     string
}

// Setting returns the value kept under name, after keeping value there if there was none.
func (s *Store) Setting(ctx context.Context, name, value string) (string, error) {
	if _, err := s.db.ExecContext(ctx,
		"INSERT INTO settings (name, value) VALUES (?, ?) ON CONFLICT DO NOTHING", name, value); err != nil {
		return "", fmt.Errorf("keep the setting %s: %w", name, err)
	}
	var kept string
	if err := s.db.QueryRowContext(ctx, "SELECT value FROM settings WHERE name = ?", name).Scan(&kept); err != nil {
		return "", fmt.Errorf("read the setting %s: %w", name, err)
	}
	return kept, nil
}

// PutSubscription ties the subscription to a login: it goes when the login does. A login has one.
func (s *Store) PutSubscription(ctx context.Context, sub Subscription, login []byte) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("keep a push subscription: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck
	if _, err := tx.ExecContext(ctx,
		"DELETE FROM push_subscriptions WHERE login = ? OR endpoint = ?", login, sub.Endpoint); err != nil {
		return fmt.Errorf("replace a push subscription: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		"INSERT INTO push_subscriptions (endpoint, p256dh, auth, login) VALUES (?, ?, ?, ?)",
		sub.Endpoint, sub.P256dh, sub.Auth, login); err != nil {
		return fmt.Errorf("keep a push subscription: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("keep a push subscription: %w", err)
	}
	return nil
}

func (s *Store) RemoveSubscriptionOf(ctx context.Context, login []byte) error {
	if _, err := s.db.ExecContext(ctx, "DELETE FROM push_subscriptions WHERE login = ?", login); err != nil {
		return fmt.Errorf("remove a push subscription: %w", err)
	}
	return nil
}

func (s *Store) RemoveSubscription(ctx context.Context, endpoint string) error {
	if _, err := s.db.ExecContext(ctx, "DELETE FROM push_subscriptions WHERE endpoint = ?", endpoint); err != nil {
		return fmt.Errorf("remove a push subscription: %w", err)
	}
	return nil
}

// Subscriptions leaves out those of a login that has expired.
func (s *Store) Subscriptions(ctx context.Context, now time.Time) ([]Subscription, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT endpoint, p256dh, auth FROM push_subscriptions
		JOIN logins ON token_hash = login WHERE expires_at > ? ORDER BY endpoint`, now.Unix())
	if err != nil {
		return nil, fmt.Errorf("list the push subscriptions: %w", err)
	}
	defer rows.Close() //nolint:errcheck
	var list []Subscription
	for rows.Next() {
		var sub Subscription
		if err := rows.Scan(&sub.Endpoint, &sub.P256dh, &sub.Auth); err != nil {
			return nil, fmt.Errorf("list the push subscriptions: %w", err)
		}
		list = append(list, sub)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list the push subscriptions: %w", err)
	}
	return list, nil
}
