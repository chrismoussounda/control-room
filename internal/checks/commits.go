package checks

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/chrismoussounda/control-room/internal/agent"
	"github.com/chrismoussounda/control-room/internal/git"
)

// ErrTaken tells that the folder in which commits are checked is in use.
var ErrTaken = errors.New("another command checks the commits of this project")

// Step is a commit with the checks it calls for.
type Step struct {
	Commit, Tree string
	Checks       []Check
}

// Steps lists the commits since base that call for a check, the oldest first.
func Steps(ctx context.Context, root, base, last string, checks []Check) ([]Step, error) {
	if len(checks) == 0 {
		return nil, nil
	}
	list, err := git.Output(ctx, root, "log", "--reverse", "--no-merges", "--format=%H %T", base+".."+last)
	if err != nil {
		return nil, err
	}
	var steps []Step
	for line := range strings.Lines(list) {
		commit, tree, _ := strings.Cut(strings.TrimSpace(line), " ")
		wanted, err := Wanted(ctx, root, commit+"^", commit, checks)
		if err != nil {
			return nil, err
		}
		if len(wanted) > 0 {
			steps = append(steps, Step{Commit: commit, Tree: tree, Checks: wanted})
		}
	}
	return steps, nil
}

// RunSteps checks each commit in a folder beside the results, so that the work goes on in root. It lends
// that folder what git does not hold, as the installed packages are.
func (r Runner) RunSteps(ctx context.Context, root string, lend []string, steps []Step) (passed bool, err error) {
	var left []Step
	for _, step := range steps {
		for _, check := range step.Checks {
			known, _, err := r.Results.Of(step.Tree, check)
			if err != nil {
				return false, err
			}
			if known.State != Passed {
				left = append(left, step)
				break
			}
		}
	}
	if len(left) == 0 {
		return true, nil
	}
	folder := filepath.Join(r.Results.folder, "commits-"+hash(root))
	release, err := agent.Lock(folder)
	if errors.Is(err, agent.ErrRunning) {
		return false, ErrTaken
	}
	if err != nil {
		return false, err
	}
	defer release()
	// A command that was killed has left its folder.
	if err := removeWorktree(ctx, root, folder); err != nil {
		return false, err
	}
	defer func() { err = errors.Join(err, removeWorktree(context.WithoutCancel(ctx), root, folder)) }()
	// The hooks of a project may install packages, here into those that are lent.
	// Forced, for a folder that is gone and that git still lists.
	if _, err := git.Output(ctx, root, "-c", "core.hooksPath=/dev/null", "worktree", "add", "--force", "--detach", "--no-checkout", folder, left[0].Commit); err != nil {
		return false, fmt.Errorf("make a folder for the commits: %w", err)
	}
	passed = true
	var failures []error
	for _, step := range left {
		if _, err := git.Output(ctx, folder, "-c", "core.hooksPath=/dev/null", "checkout", "--quiet", "--force", "--detach", step.Commit); err != nil {
			return false, errors.Join(append(failures, fmt.Errorf("check out %.7s: %w", step.Commit, err))...)
		}
		if err := sweep(ctx, folder); err != nil {
			return false, errors.Join(append(failures, err)...)
		}
		for _, name := range lend {
			if err := lendFolder(ctx, filepath.Join(root, name), filepath.Join(folder, name)); err != nil {
				return false, errors.Join(append(failures, err)...)
			}
		}
		at := r
		at.Tell = func(check Check, result Result) {
			check.Name = fmt.Sprintf("%.7s %s", step.Commit, check.Name)
			r.Tell(check, result)
		}
		good, err := at.Run(ctx, folder, step.Checks)
		if err != nil {
			failures = append(failures, fmt.Errorf("%.7s: %w", step.Commit, err))
		}
		if ctx.Err() != nil {
			break
		}
		passed = passed && good
	}
	return passed && len(failures) == 0, errors.Join(failures...)
}

// sweep removes what the commit before left. It is not done by git clean, which may follow a link.
func sweep(ctx context.Context, folder string) error {
	left, err := git.Output(ctx, folder, "status", "--porcelain", "--ignored", "-z")
	if err != nil {
		return err
	}
	for entry := range strings.SplitSeq(left, "\x00") {
		if len(entry) < 4 {
			continue
		}
		if err := os.RemoveAll(filepath.Join(folder, entry[3:])); err != nil {
			return fmt.Errorf("clean the folder of the commits: %w", err)
		}
	}
	return nil
}

func lendFolder(ctx context.Context, from, to string) error {
	if _, err := os.Stat(from); err != nil {
		return nil //nolint:nilerr // nothing to lend
	}
	if _, err := os.Stat(filepath.Dir(to)); err != nil {
		return nil //nolint:nilerr // this commit has no such place yet
	}
	if _, err := os.Lstat(to); err == nil {
		return nil
	}
	if err := link(ctx, from, to); err != nil {
		return fmt.Errorf("lend %s: %w", from, err)
	}
	return nil
}

// removeWorktree does not leave the files to git, which follows a link on Windows and empties the folder
// that was lent.
func removeWorktree(ctx context.Context, root, folder string) error {
	if _, err := os.Lstat(folder); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err := os.RemoveAll(folder); err != nil {
		return fmt.Errorf("remove the folder of the commits: %w", err)
	}
	if _, err := git.Output(ctx, root, "worktree", "remove", "--force", folder); err != nil {
		return fmt.Errorf("remove the folder of the commits: %w", err)
	}
	return nil
}
