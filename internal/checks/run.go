package checks

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/chrismoussounda/control-room/internal/agent"
	"github.com/chrismoussounda/control-room/internal/git"
	"github.com/chrismoussounda/control-room/internal/turns"
)

// ErrNotClean tells that a result would be of files no commit holds.
var ErrNotClean = errors.New("commit or put away the changes first: a result is kept for a commit")

const lookEvery = 500 * time.Millisecond

type Runner struct {
	Results *Results
	Process turns.Process
	// Turn waits until the check has room, and gives what frees it.
	Turn func(ctx context.Context, check Check) (done func(), err error)
	// Box keeps the command within the memory of the machine; over tells whether it was killed for want of it.
	Box  func(ctx context.Context, command *exec.Cmd) (over func() bool)
	Tell func(check Check, result Result)
}

// Wanted keeps the checks that the changes from base to commit call for, where the commit has their folder.
func Wanted(ctx context.Context, root, base, commit string, checks []Check) ([]Check, error) {
	var wanted []Check
	for _, check := range checks {
		if folder := filepath.ToSlash(filepath.Clean(check.Folder)); folder != "." {
			if there, err := has(ctx, root, commit, folder); err != nil {
				return nil, err
			} else if !there {
				continue
			}
		}
		if len(check.Paths) > 0 {
			args := append([]string{"diff", "--name-only", base + "..." + commit, "--"}, check.Paths...)
			touched, err := git.Output(ctx, root, args...)
			if err != nil {
				return nil, err
			}
			if touched == "" {
				continue
			}
		}
		wanted = append(wanted, check)
	}
	return wanted, nil
}

// Tree names the content of the last commit.
func Tree(ctx context.Context, root string) (string, error) {
	return git.Output(ctx, root, "rev-parse", "HEAD^{tree}")
}

// Run starts together all the checks that have not passed on the last commit, each when it has room. It
// tells whether all have passed now.
func (r Runner) Run(ctx context.Context, root string, checks []Check) (passed bool, err error) {
	tree, err := cleanTree(ctx, root)
	if err != nil {
		return false, err
	}
	if err := os.MkdirAll(r.Results.folder, 0o700); err != nil {
		return false, fmt.Errorf("keep the results: %w", err)
	}
	failures := make([]error, len(checks))
	states := make([]State, len(checks))
	var all sync.WaitGroup
	for i, check := range checks {
		all.Go(func() { states[i], failures[i] = r.one(ctx, root, tree, check) })
	}
	all.Wait()
	passed = true
	for _, state := range states {
		passed = passed && state == Passed
	}
	return passed, errors.Join(failures...)
}

func (r Runner) one(ctx context.Context, root, tree string, check Check) (State, error) {
	release, waited, err := r.alone(ctx, tree, check)
	if err != nil {
		return Cut, err
	}
	defer release()
	known, found, err := r.Results.Of(tree, check)
	if err != nil {
		return Cut, err
	}
	if found && (known.State == Passed || waited && known.State == Failed) {
		r.Tell(check, known)
		return known.State, nil
	}
	done, err := r.Turn(ctx, check)
	if err != nil {
		return Cut, fmt.Errorf("%s: %w", check.Name, err)
	}
	defer done()
	result := Result{
		Check: check.Name, Run: check.Run, State: Running, StartedAt: time.Now().UTC(),
		Log: r.Results.path(tree, check, ".log"), Process: r.Process,
	}
	if err := r.Results.keep(tree, check, result); err != nil {
		return Cut, err
	}
	r.Tell(check, result)
	result.State, err = r.verdict(ctx, root, tree, check, result.Log)
	result.Took = time.Since(result.StartedAt)
	r.Tell(check, result)
	return result.State, errors.Join(err, r.Results.keep(tree, check, result))
}

// alone waits for another command, or another part of this one, that runs the same check on the same content.
func (r Runner) alone(ctx context.Context, tree string, check Check) (release func(), waited bool, err error) {
	for {
		release, err := agent.Lock(r.Results.path(tree, check, ""))
		if !errors.Is(err, agent.ErrRunning) {
			return release, waited, err
		}
		if known, _, err := r.Results.Of(tree, check); err == nil && !waited && known.State == Running {
			r.Tell(check, known)
		}
		waited = true
		select {
		case <-ctx.Done():
			return nil, waited, ctx.Err()
		case <-time.After(lookEvery):
		}
	}
}

func (r Runner) verdict(ctx context.Context, root, tree string, check Check, path string) (State, error) {
	log, err := os.Create(path) //nolint:gosec // named by this package
	if err != nil {
		return Cut, fmt.Errorf("write the log of %s: %w", check.Name, err)
	}
	defer log.Close() //nolint:errcheck
	command := shell(ctx, check.Run)
	command.Dir = filepath.Join(root, check.Folder)
	command.Env = os.Environ()
	for name, value := range check.Env {
		command.Env = append(command.Env, name+"="+value)
	}
	command.Stdout, command.Stderr = log, log
	over := func() bool { return false }
	if r.Box != nil {
		over = r.Box(ctx, command)
	}
	err = command.Run()
	if ctx.Err() != nil {
		return Cut, nil
	}
	if err != nil && over() {
		return Cut, fmt.Errorf("%s was killed: the jobs took all the memory they can have", check.Name)
	}
	var ended *exec.ExitError
	if err != nil && !errors.As(err, &ended) {
		return Cut, fmt.Errorf("run %s: %w", check.Name, err)
	}
	if after, moved := cleanTree(ctx, root); moved != nil || after != tree {
		return Cut, fmt.Errorf("%s: the files changed while it ran", check.Name)
	}
	if err != nil {
		return Failed, nil
	}
	return Passed, nil
}

func cleanTree(ctx context.Context, root string) (string, error) {
	changes, err := git.Output(ctx, root, "status", "--porcelain")
	if err != nil {
		return "", err
	}
	if changes != "" {
		return "", ErrNotClean
	}
	return Tree(ctx, root)
}
