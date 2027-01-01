package box

import (
	"context"
	"os/exec"

	"github.com/chrismoussounda/control-room/internal/load"
)

type Limits struct {
	Memory uint64
	Spare  uint64
	Room   func() (load.Room, error)
}

// An error leaves the command as it was, without a box.
func Wrap(ctx context.Context, command *exec.Cmd, id string, limits Limits) (over func() bool, err error) {
	return wrap(ctx, command, id, limits)
}
