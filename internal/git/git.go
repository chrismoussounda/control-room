package git

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

var ErrNoCommit = errors.New("no such commit")

// Failure keeps no *exec.ExitError, which the agent takes for the end of a command it runs for the user.
type Failure struct {
	Command, Words string
	Code           int
}

func (f Failure) Error() string {
	if f.Words == "" {
		return fmt.Sprintf("git %s failed with exit code %d", f.Command, f.Code)
	}
	return fmt.Sprintf("git %s: %s", f.Command, f.Words)
}

func Output(ctx context.Context, folder string, args ...string) (string, error) {
	output, err := Command(ctx, folder, args...).Output()
	if err != nil {
		var ended *exec.ExitError
		if errors.As(err, &ended) {
			return "", Failure{Command: args[0], Words: strings.TrimSpace(string(ended.Stderr)), Code: ended.ExitCode()}
		}
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return strings.TrimSpace(string(output)), nil
}

func Command(ctx context.Context, folder string, args ...string) *exec.Cmd {
	command := exec.CommandContext(ctx, "git", append([]string{"-C", folder}, args...)...) //nolint:gosec // git is given hashes and names it has checked
	WithoutWindow(command)
	// What git starts, such as git-remote-https, can keep the output open after it is stopped.
	command.WaitDelay = time.Second
	return command
}

func CommitOf(ctx context.Context, folder, name string) (string, error) {
	commit, err := Output(ctx, folder, "rev-parse", "--verify", "--quiet", "--end-of-options", name+"^{commit}")
	var failed Failure
	if errors.As(err, &failed) && failed.Code == 1 {
		return "", ErrNoCommit
	}
	return commit, err
}
