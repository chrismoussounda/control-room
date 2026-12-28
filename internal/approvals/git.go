package approvals

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
)

const (
	commitsShown = "200"
	diffLimit    = 512 << 10
)

type Action string

const (
	Push        Action = "push"
	PullRequest Action = "pr"
	Merge       Action = "merge"
)

// Place is where the work of a request is.
type Place struct {
	Folder string `json:"folder"`
	Branch string `json:"branch"`
	Commit string `json:"commit"`
	// Base is what the work is compared with, BaseCommit where it was when asked.
	Base       string `json:"base"`
	BaseCommit string `json:"baseCommit"`
	// RemoteCommit is where the remote has the branch, for a push that is not the first.
	RemoteCommit string `json:"remoteCommit,omitempty"`
}

// Counts are of the whole work, of which only a part may be shown.
type Counts struct {
	Commits int `json:"commitCount"`
	Files   int `json:"fileCount"`
	// Replaces is how many commits the remote would lose, when the history was rewritten.
	Replaces int `json:"replaces"`
}

var errNoCommit = errors.New("no such commit")

type Commit struct {
	Hash    string `json:"hash"`
	Subject string `json:"subject"`
}

type Diff struct {
	Text string `json:"text"`
	// Cut tells that the diff was longer.
	Cut bool `json:"cut,omitempty"`
}

// Look reads the checked out branch. Without a base, a push is compared with what the remote already has
// of the branch, and all else with the remote's main branch.
func Look(ctx context.Context, folder string, action Action, base string) (Place, error) {
	place := Place{Base: base}
	var err error
	if place.Folder, err = git(ctx, folder, "rev-parse", "--show-toplevel"); err != nil {
		return Place{}, err
	}
	ref, err := git(ctx, folder, "symbolic-ref", "HEAD")
	if err != nil {
		return Place{}, errors.New("no branch is checked out here")
	}
	// Its short form is another one when a tag has the same name.
	place.Branch = strings.TrimPrefix(ref, "refs/heads/")
	if place.Commit, err = Head(ctx, folder, place.Branch); err != nil {
		return Place{}, err
	}
	if place.Commit == "" {
		return Place{}, fmt.Errorf("%s has no commit yet", place.Branch)
	}
	if action == Push {
		if place.RemoteCommit, err = commitOf(ctx, folder, "refs/remotes/origin/"+place.Branch); err != nil && !errors.Is(err, errNoCommit) {
			return Place{}, err
		}
	}
	candidates := []string{base}
	if base == "" {
		candidates = []string{"origin/HEAD", "origin/main", "origin/master"}
		if action == Push {
			candidates = append([]string{"origin/" + place.Branch}, candidates...)
		}
	}
	for _, candidate := range candidates {
		place.BaseCommit, err = commitOf(ctx, folder, candidate)
		if errors.Is(err, errNoCommit) {
			continue
		}
		if err != nil {
			return Place{}, err
		}
		place.Base = candidate
		if _, err := git(ctx, folder, "merge-base", place.BaseCommit, place.Commit); err != nil {
			return Place{}, fmt.Errorf("%s has no history in common with %s: name another one with -base", place.Branch, candidate)
		}
		return place, nil
	}
	return Place{}, fmt.Errorf("nothing to compare %s with: name it with -base", place.Branch)
}

// Head gives nothing for a branch that is no longer there, or has no commit yet.
func Head(ctx context.Context, folder, branch string) (string, error) {
	commit, err := commitOf(ctx, folder, "refs/heads/"+branch)
	if errors.Is(err, errNoCommit) {
		return "", nil
	}
	return commit, err
}

func (p Place) Counts(ctx context.Context) (Counts, error) {
	var counts Counts
	var err error
	if counts.Commits, err = p.count(ctx, p.BaseCommit+".."+p.Commit); err != nil {
		return Counts{}, err
	}
	if p.RemoteCommit != "" {
		if counts.Replaces, err = p.count(ctx, p.Commit+".."+p.RemoteCommit); err != nil {
			return Counts{}, err
		}
	}
	names, err := git(ctx, p.Folder, "diff", "--name-only", "-z", p.BaseCommit+"..."+p.Commit)
	counts.Files = strings.Count(names, "\x00")
	return counts, err
}

func (p Place) count(ctx context.Context, commits string) (int, error) {
	number, err := git(ctx, p.Folder, "rev-list", "--count", commits)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(number)
}

func (p Place) Commits(ctx context.Context) ([]Commit, error) {
	list, err := git(ctx, p.Folder, "log", "--max-count="+commitsShown, "--format=%h %s", p.BaseCommit+".."+p.Commit)
	if err != nil {
		return nil, err
	}
	commits := []Commit{}
	for line := range strings.Lines(list) {
		hash, subject, _ := strings.Cut(strings.TrimSpace(line), " ")
		commits = append(commits, Commit{Hash: hash, Subject: subject})
	}
	return commits, nil
}

func (p Place) Diff(ctx context.Context) (Diff, error) {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	command := gitCommand(ctx, p.Folder, "-c", "core.quotePath=false", "diff", "--no-color", "--no-ext-diff", "--no-textconv",
		"--src-prefix=a/", "--dst-prefix=b/", p.BaseCommit+"..."+p.Commit)
	output, err := command.StdoutPipe()
	if err != nil {
		return Diff{}, err
	}
	if err := command.Start(); err != nil {
		return Diff{}, fmt.Errorf("run git: %w", err)
	}
	text, err := io.ReadAll(io.LimitReader(output, diffLimit+1))
	cut := len(text) > diffLimit
	if cut {
		text = text[:bytes.LastIndexByte(text[:diffLimit], '\n')+1]
		stop()
	}
	if ended := command.Wait(); err == nil && !cut {
		err = ended
	}
	if err != nil {
		return Diff{}, fmt.Errorf("read the diff: %v", err) //nolint:errorlint // as gitFailure
	}
	return Diff{Text: strings.ToValidUTF8(string(text), "\uFFFD"), Cut: cut}, nil
}

func commitOf(ctx context.Context, folder, name string) (string, error) {
	commit, err := git(ctx, folder, "rev-parse", "--verify", "--quiet", "--end-of-options", name+"^{commit}")
	var failed gitFailure
	if errors.As(err, &failed) && failed.code == 1 {
		return "", errNoCommit
	}
	return commit, err
}

// gitFailure keeps no *exec.ExitError, which the agent takes for the end of a command it runs for the user.
type gitFailure struct {
	command, words string
	code           int
}

func (f gitFailure) Error() string {
	if f.words == "" {
		return fmt.Sprintf("git %s failed with exit code %d", f.command, f.code)
	}
	return fmt.Sprintf("git %s: %s", f.command, f.words)
}

func git(ctx context.Context, folder string, args ...string) (string, error) {
	output, err := gitCommand(ctx, folder, args...).Output()
	if err != nil {
		var ended *exec.ExitError
		if errors.As(err, &ended) {
			return "", gitFailure{command: args[0], words: strings.TrimSpace(string(ended.Stderr)), code: ended.ExitCode()}
		}
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return strings.TrimSpace(string(output)), nil
}

func gitCommand(ctx context.Context, folder string, args ...string) *exec.Cmd {
	command := exec.CommandContext(ctx, "git", append([]string{"-C", folder}, args...)...) //nolint:gosec // git is given hashes and names it has checked
	withoutWindow(command)
	return command
}
