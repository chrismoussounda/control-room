package git

import (
	"context"
	"errors"
	"fmt"
)

// Holds tells whether a commit has all that a branch has on origin. It asks origin and changes nothing in the folder.
func Holds(ctx context.Context, folder, commit, base string) (bool, error) {
	if _, err := CommitOf(ctx, folder, commit); err != nil {
		return false, fmt.Errorf("%s: %w", commit, err)
	}
	remote, err := RemoteOf(ctx, folder, base)
	if err != nil {
		return false, err
	}
	if remote.Commit == "" {
		return false, fmt.Errorf("origin has no branch %s", base)
	}
	if _, err := CommitOf(ctx, folder, remote.Commit); errors.Is(err, ErrNoCommit) {
		return false, nil
	}
	_, err = Output(ctx, folder, "merge-base", "--is-ancestor", remote.Commit, commit)
	var failed Failure
	if errors.As(err, &failed) && failed.Code == 1 {
		return false, nil
	}
	return err == nil, err
}
