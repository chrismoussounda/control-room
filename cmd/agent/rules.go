package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/chrismoussounda/control-room/internal/agent"
	"github.com/chrismoussounda/control-room/internal/busy"
	"github.com/chrismoussounda/control-room/internal/git"
	"github.com/chrismoussounda/control-room/internal/rules"
)

const pullsLimit = 10 * time.Second

func rulesHook(ctx context.Context, args []string, input io.Reader, output io.Writer) error {
	if len(args) > 0 {
		return errors.New("usage: agent rules-hook")
	}
	event, err := busy.ReadEvent(input)
	if err != nil {
		return err
	}
	config, err := agent.DefaultConfigPath()
	if err != nil {
		return err
	}
	book := rules.Book{Path: filepath.Join(filepath.Dir(config), "rules.json"), Repository: repositoryOf, Pulls: openPulls}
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

func repositoryOf(folder string) string {
	checkout := git.CheckoutOf(folder)
	if checkout == nil {
		return ""
	}
	return checkout.Repository
}

func openPulls(ctx context.Context, folder, repository string) ([]rules.Pull, error) {
	ctx, cancel := context.WithTimeout(ctx, pullsLimit)
	defer cancel()
	args := []string{"pr", "list", "--state", "open", "--author", "@me", "--json", "number,title"}
	if repository != "" {
		args = append(args, "--repo", repository)
	}
	command := exec.CommandContext(ctx, "gh", args...) //nolint:gosec // arguments, not a shell
	command.Dir = folder
	git.WithoutWindow(command)
	answer, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("list the open pull requests: %w", err)
	}
	var pulls []rules.Pull
	return pulls, json.Unmarshal(answer, &pulls)
}
