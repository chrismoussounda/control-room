//go:build !windows && !linux

package session

import (
	"context"
	"errors"
)

// End refuses here: Alive cannot tell a session's process from another program that was given its pid.
func End(context.Context, int, string) error {
	return errors.New("ending a session is only available on Windows and Linux")
}
