package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/chrismoussounda/control-room/internal/approvals"
	"github.com/chrismoussounda/control-room/internal/busy"
	"github.com/chrismoussounda/control-room/internal/git"
	"github.com/chrismoussounda/control-room/internal/rules"
)

const pullsLimit = 10 * time.Second

func rulesHook(ctx context.Context, args []string, input io.Reader, output io.Writer) error {
	flags := flag.NewFlagSet("rules-hook", flag.ContinueOnError)
	config := configFlag(flags)
	if help, err := parse(flags, args); err != nil {
		if help {
			return nil
		}
		return err
	}
	event, err := busy.ReadEvent(input)
	if err != nil {
		return err
	}
	book := rules.Book{
		Path: filepath.Join(filepath.Dir(*config), "rules.json"), Repository: repositoryOf, Pulls: openPulls,
		Remote: remoteOf, ByName: git.PushesByName, Commit: git.CommitOf, PullHead: pullHead, Branch: branchOf,
		HasYes: approvals.Beside(*config).HasYes, Holds: holds,
	}
	if event.Name == "SessionStart" {
		reminder, err := book.Remind(event)
		if reminder == nil {
			return err
		}
		if err != nil {
			// Claude Code drops the answer of a hook that fails, and one file out of two is worth having.
			fmt.Fprintln(os.Stderr, err)
		}
		return json.NewEncoder(output).Encode(reminder)
	}
	verdict, err := book.Judge(ctx, event)
	if err != nil {
		// A rule that cannot be checked must not stop every command.
		fmt.Fprintln(os.Stderr, err)
	}
	answer := verdict.Answer()
	if answer == nil {
		return nil
	}
	return json.NewEncoder(output).Encode(answer)
}

func remoteOf(ctx context.Context, folder, branch string) (git.Remote, error) {
	ctx, cancel := context.WithTimeout(ctx, pullsLimit)
	defer cancel()
	return git.RemoteOf(ctx, folder, branch)
}

func holds(ctx context.Context, folder, branch, base string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, pullsLimit)
	defer cancel()
	return git.Holds(ctx, folder, branch, base)
}

func branchOf(ctx context.Context, folder string) (string, error) {
	ref, err := git.Output(ctx, folder, "symbolic-ref", "HEAD")
	// Its short form is another one when a tag has the same name.
	return strings.TrimPrefix(ref, "refs/heads/"), err
}

func repositoryOf(folder string) string {
	checkout := git.CheckoutOf(folder)
	if checkout == nil {
		return ""
	}
	return checkout.Repository
}

func openPulls(ctx context.Context, folder, repository string) ([]rules.Pull, error) {
	var pulls []rules.Pull
	err := readPulls(ctx, folder, repository, &pulls, "list", "--state", "open", "--author", "@me", "--json", "number,title")
	return pulls, err
}

func pullHead(ctx context.Context, folder, repository, pull string) (rules.Head, error) {
	var found rules.Head
	err := readPulls(ctx, folder, repository, &found, "view", "--json", "headRefOid,baseRefName", "--", pull)
	return found, err
}

func readPulls(ctx context.Context, folder, repository string, into any, args ...string) error {
	ctx, cancel := context.WithTimeout(ctx, pullsLimit)
	defer cancel()
	args = append([]string{"pr"}, args...)
	if repository != "" {
		args = slices.Insert(args, 2, "--repo", repository)
	}
	command := exec.CommandContext(ctx, "gh", args...) //nolint:gosec // arguments, not a shell
	command.Dir = folder
	git.WithoutWindow(command)
	command.WaitDelay = time.Second
	answer, err := command.Output()
	if err != nil {
		return fmt.Errorf("read the pull requests: %w", err)
	}
	return json.Unmarshal(answer, into)
}
