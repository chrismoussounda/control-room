//go:build !linux

package box

import (
	"context"
	"errors"
	"os/exec"
)

func wrap(context.Context, *exec.Cmd, string, Limits) (func() bool, error) {
	return nil, errors.ErrUnsupported
}
