//go:build !windows

package message

import (
	"context"
	"errors"
	"net"

	"github.com/chrismoussounda/control-room/internal/session"
)

func post(ctx context.Context, inbox session.Inbox, data []byte) error {
	conn, err := (&net.Dialer{Timeout: patience}).DialContext(ctx, "unix", inbox.Path)
	if err != nil {
		return err
	}
	_, err = conn.Write(data)
	return errors.Join(err, conn.Close())
}
