package main

import (
	"context"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/chrismoussounda/control-room/internal/approvals"
	"github.com/chrismoussounda/control-room/internal/checks"
	"github.com/chrismoussounda/control-room/internal/session"
)

const (
	saidNo     = 3
	askedStale = 4
)

var errSaidNo = errors.New("the user said no")

func askCommand(ctx context.Context, args []string, output io.Writer) error {
	usage := errors.New("usage: agent ask <push|pr|merge> [-base name] [-title text] [-body-file file] [-checks text]\n" + adminUsage)
	if len(args) == 0 {
		return usage
	}
	if args[0] == string(approvals.Admin) {
		return askAdmin(ctx, args[1:], output)
	}
	action := approvals.Action(args[0])
	switch action {
	case approvals.Push, approvals.PullRequest, approvals.Merge:
	default:
		return usage
	}
	flags := flag.NewFlagSet("ask "+args[0], flag.ContinueOnError)
	config := configFlag(flags)
	base := flags.String("base", "", "what the work is compared with; found by itself when empty")
	title := flags.String("title", "", "title of the pull request, or what this is about; the last commit's when empty")
	bodyFile := flags.String("body-file", "", "file that holds the text of the pull request")
	told := flags.String("checks", "", "the checks that were run besides those of agent check, and their results")
	if help, err := parse(flags, args[1:]); err != nil {
		if help {
			return nil
		}
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("%q is not expected; %w", flags.Arg(0), usage)
	}
	place, err := approvals.Look(ctx, ".", action, *base)
	if err != nil {
		return err
	}
	commits, err := place.Commits(ctx)
	if err != nil {
		return err
	}
	counts, err := place.Counts(ctx)
	if err != nil {
		return err
	}
	if len(commits) == 0 {
		return fmt.Errorf("%s has nothing more than %s", place.Branch, place.Base)
	}
	wants, err := wantsOf(ctx, place)
	if err != nil {
		return err
	}
	request := approvals.Request{
		ID: rand.Text(), Action: action, Place: place, Title: *title, Checks: *told, Wants: wants,
		Process: processOf(os.Getpid()), Session: surroundingSession(), AskedAt: time.Now().UTC(),
	}
	if request.Title == "" {
		request.Title = commits[0].Subject
	}
	if *bodyFile != "" {
		body, err := os.ReadFile(*bodyFile)
		if err != nil {
			return err
		}
		request.Body = string(body)
	}

	book := openApprovals(*config)
	if err := book.Ask(ctx, request); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "asked the user in Régie: %s %s at %.10s, %d commits; waiting for the answer\n", action, place.Branch, place.Commit, counts.Commits)
	if counts.Replaces > 0 {
		fmt.Fprintf(os.Stderr, "the user is told that this push takes %d commits away from origin\n", counts.Replaces)
	}
	if err := waitForYes(ctx, book, request.ID, output); err != nil {
		return err
	}
	_, err = fmt.Fprintf(output, "the user said yes in Régie: %s %s at %s, and nothing else\n", action, place.Branch, place.Commit)
	return err
}

func waitForYes(ctx context.Context, book *approvals.Book, id string, output io.Writer) error {
	answer, err := book.Wait(ctx, id)
	if err != nil {
		return err
	}
	if answer.Word != "" {
		fmt.Fprintf(output, "the user's words: %s\n", answer.Word) //nolint:errcheck // the exit code tells the answer
	}
	if !answer.Yes {
		return errSaidNo
	}
	return nil
}

// wantsOf gives nothing for a project that lists no checks.
func wantsOf(ctx context.Context, place approvals.Place) ([]checks.Want, error) {
	work, err := checks.ReadWork(ctx, place.Folder, place.BaseCommit, place.Commit)
	if errors.Is(err, checks.ErrNoPlan) {
		return nil, nil
	}
	return work.Wants(), err
}

// asksOf reads nothing when it fails: the sessions are listed all the same.
func asksOf(book *approvals.Book) map[int][]session.Ask {
	asks := map[int][]session.Ask{}
	requests, _ := book.Waiting()
	for _, request := range requests {
		asks[request.Session.PID] = append(asks[request.Session.PID], session.Ask{
			ID: request.ID, Action: string(request.Action), Title: request.Title, Project: request.Project(), AskedAt: request.AskedAt,
		})
	}
	return asks
}

func openApprovals(config string) *approvals.Book {
	book := approvals.Beside(config)
	book.Alive, book.Head = session.Alive, approvals.Head
	return book
}
