// Package box keeps a job within its memory: past it the job is killed, instead of slowing down all the
// programs of the user.
package box

import (
	"context"
	"os/exec"

	"github.com/chrismoussounda/control-room/internal/load"
)

type Limits struct {
	// Memory is the most the job can take, in bytes; none when zero.
	Memory uint64
	// Spare stays free for the programs that are not jobs.
	Spare uint64
	// Room measures what the user has left.
	Room func() (load.Room, error)
}

// Wrap makes a command that has not started run in a box of its own. Once it has ended, over tells
// whether it was killed for want of memory. With an error the command is left as it was, without a box.
func Wrap(ctx context.Context, command *exec.Cmd, id string, limits Limits) (over func() bool, err error) {
	return wrap(ctx, command, id, limits)
}
