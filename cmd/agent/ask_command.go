package main

import (
	"context"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chrismoussounda/control-room/internal/approvals"
)

const commandUsage = "       agent ask admin -title text (-command text | -command-file file) [-body-file file]\n" +
	"       agent ask action -title text (-command text | -command-file file) -body-file file"

func askAboutCommand(ctx context.Context, action approvals.Action, args []string, output io.Writer) error {
	flags := flag.NewFlagSet("ask "+string(action), flag.ContinueOnError)
	config := configFlag(flags)
	title := flags.String("title", "", "what the command is for, in a few words")
	command := flags.String("command", "", "the command to run, by the user for admin and by the session for action")
	commandFile := flags.String("command-file", "", "file that holds the command, for one of several lines")
	bodyFile := flags.String("body-file", "", "file that holds the reason, and how to go back; an action needs it")
	if help, err := parse(flags, args); err != nil {
		if help {
			return nil
		}
		return err
	}
	if flags.NArg() > 0 || strings.TrimSpace(*title) == "" || (*command == "") == (*commandFile == "") || action == approvals.Act && *bodyFile == "" {
		return errors.New("usage: " + strings.TrimSpace(commandUsage))
	}
	if *commandFile != "" {
		text, err := os.ReadFile(*commandFile)
		if err != nil {
			return err
		}
		*command = strings.ReplaceAll(string(text), "\r\n", "\n")
	}
	*command = strings.TrimSpace(*command)
	if err := approvals.CheckCommand(*command); err != nil {
		return err
	}
	folder, err := os.Getwd()
	if err != nil {
		return err
	}
	if err := errors.Join(approvals.CheckShown(strings.TrimSpace(*title)), approvals.CheckShown(folder)); err != nil {
		return err
	}
	request := approvals.Request{
		ID: rand.Text(), Action: action, Place: approvals.Place{Folder: filepath.ToSlash(folder)},
		Title: strings.TrimSpace(*title), Command: *command,
		Process: processOf(os.Getpid()), Session: surroundingSession(), AskedAt: time.Now().UTC(),
	}
	if *bodyFile != "" {
		body, err := os.ReadFile(*bodyFile)
		if err != nil {
			return err
		}
		request.Body = string(body)
		if action == approvals.Act && strings.TrimSpace(request.Body) == "" {
			return errors.New("the file of the reason is empty: say why, and how to go back")
		}
	}
	book := openApprovals(*config)
	if err := book.Ask(ctx, request); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "asked the user in Régie: %s %s; waiting for the answer\n", action, request.Title)
	if err := waitForYes(ctx, book, request.ID, output); err != nil {
		return err
	}
	if action == approvals.Act {
		_, err = fmt.Fprintf(output, "the user said yes in Régie with their passkey: run this once in %s, as it is, and nothing else\n%s\n", request.Folder, request.Command)
		return err
	}
	_, err = fmt.Fprintln(output, "the user says in Régie that the command was run; check its result")
	return err
}
