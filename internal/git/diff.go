package git

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"
)

// Diff stops at the last whole line under the limit.
func Diff(ctx context.Context, folder string, limit int, args ...string) (text string, cut bool, err error) {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	command := Command(ctx, folder, append([]string{"--no-optional-locks", "-c", "core.quotePath=false", "diff", "--no-color", "--no-ext-diff", "--no-textconv",
		"--src-prefix=a/", "--dst-prefix=b/"}, args...)...)
	output, err := command.StdoutPipe()
	if err != nil {
		return "", false, err
	}
	if err := command.Start(); err != nil {
		return "", false, fmt.Errorf("run git: %w", err)
	}
	read, err := io.ReadAll(io.LimitReader(output, int64(limit)+1))
	cut = len(read) > limit
	if cut {
		read = read[:bytes.LastIndexByte(read[:limit], '\n')+1]
		stop()
	}
	if ended := command.Wait(); err == nil && !cut {
		err = ended
	}
	if err != nil {
		return "", false, fmt.Errorf("read the diff: %v", err) //nolint:errorlint // as Failure
	}
	return strings.ToValidUTF8(string(read), "\uFFFD"), cut, nil
}
