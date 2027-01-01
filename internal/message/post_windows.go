package message

import (
	"context"
	"errors"
	"os"
	"strings"
	"time"

	"golang.org/x/sys/windows"

	"github.com/chrismoussounda/control-room/internal/session"
)

const pipes = `\\.\pipe\`

func post(ctx context.Context, inbox session.Inbox, data []byte) error {
	// Any other path would be a file to overwrite, or another machine.
	if !strings.HasPrefix(inbox.Path, pipes) {
		return session.ErrNoInbox
	}
	for {
		pipe, err := os.OpenFile(inbox.Path, os.O_WRONLY, 0)
		if err == nil {
			_, err = pipe.Write(data)
			return errors.Join(err, pipe.Close())
		}
		if !errors.Is(err, windows.ERROR_PIPE_BUSY) {
			return err
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(pause):
		}
	}
}
