package main

import (
	"context"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"text/tabwriter"
	"time"

	"github.com/chrismoussounda/control-room/internal/approvals"
	"github.com/chrismoussounda/control-room/internal/checks"
	"github.com/chrismoussounda/control-room/internal/session"
)

var errNotPassed = errors.New("not all the checks have passed")

func checkCommand(ctx context.Context, args []string, output io.Writer) error {
	usage := errors.New("usage: agent check [status] [-base name] [-wait time]")
	status := len(args) > 0 && args[0] == "status"
	if status {
		args = args[1:]
	}
	flags := flag.NewFlagSet("check", flag.ContinueOnError)
	config := configFlag(flags)
	base := flags.String("base", "", "what the work is compared with; the main branch of origin when empty")
	wait := new(time.Duration)
	if !status {
		wait = flags.Duration("wait", defaultWait, waitHelp+" of each check")
	}
	if help, err := parse(flags, args); err != nil {
		if help {
			return nil
		}
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("%q is not expected; %w", flags.Arg(0), usage)
	}

	place, err := approvals.Look(ctx, ".", approvals.PullRequest, *base)
	if err != nil {
		return err
	}
	work, err := checks.ReadWork(ctx, place.Folder, place.BaseCommit, place.Commit)
	if err != nil {
		return err
	}
	results := openResults(*config)
	if status {
		return writeWants(output, results, work)
	}

	letGo, err := endWithThisProcess()
	if err != nil {
		return err
	}
	book := openBook(*config)
	runner := checks.Runner{
		Results: results,
		Process: processOf(os.Getpid()),
		Turn: func(ctx context.Context, check checks.Check) (func(), error) {
			job := newJob(check.Name+" of "+place.Branch, "")
			job.Memory, job.Disk = check.Memory<<20, check.Disk<<20
			return startInTurn(ctx, book, job, *wait, func(reason string) { tellWaiting(check.Name + ", " + reason) })
		},
		// What a check asks is a guess: killed at that size, it would pass for one that failed.
		Box: func(ctx context.Context, command *exec.Cmd) func() bool { return inBox(ctx, command, rand.Text(), 0) },
		Tell: func(check checks.Check, result checks.Result) {
			fmt.Fprintf(output, "%s %-7s %s%s  %s\n", time.Now().Format("15:04"), result.State, check.Name, took(result), result.Log) //nolint:errcheck // the exit code tells the verdict
		},
	}
	passed, err := runner.RunAll(ctx, work)
	if ctx.Err() != nil {
		// What the checks started ends with this process.
		return ctx.Err()
	}
	letGo()
	if err == nil && !passed {
		err = errNotPassed
	}
	return err
}

func openResults(config string) *checks.Results {
	results := checks.Beside(config)
	results.Alive = session.Alive
	return results
}

func took(result checks.Result) string {
	if result.State == checks.Running || result.Took == 0 {
		return ""
	}
	return " (" + result.Took.Round(time.Second).String() + ")"
}

func writeWants(output io.Writer, results *checks.Results, work checks.Work) error {
	table := tabwriter.NewWriter(output, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "STATE\tCOMMIT\tCHECK\tLOG") //nolint:errcheck // Flush tells
	for _, want := range work.Wants() {
		result, found, err := results.Get(want.Key)
		if err != nil {
			return err
		}
		if !found {
			result.State = "not run"
		}
		fmt.Fprintf(table, "%s\t%.7s\t%s%s\t%s\n", result.State, want.Commit, want.Check, took(result), result.Log) //nolint:errcheck // as above
	}
	return table.Flush()
}
