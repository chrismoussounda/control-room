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

const adminUsage = "       agent ask admin -title text (-command text | -command-file file) [-body-file file]"

func askAdmin(ctx context.Context, args []string, output io.Writer) error {
	flags := flag.NewFlagSet("ask admin", flag.ContinueOnError)
	config := configFlag(flags)
	title := flags.String("title", "", "what the command is for, in a few words")
	command := flags.String("command", "", "the command the user is to run")
	commandFile := flags.String("command-file", "", "file that holds the command, for one of several lines")
	bodyFile := flags.String("body-file", "", "file that holds the reason, and how to go back")
	if help, err := parse(flags, args); err != nil {
		if help {
			return nil
		}
		return err
	}
	if flags.NArg() > 0 || strings.TrimSpace(*title) == "" || (*command == "") == (*commandFile == "") {
		return errors.New("usage: " + strings.TrimSpace(adminUsage))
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
	request := approvals.Request{
		ID: rand.Text(), Action: approvals.Admin, Place: approvals.Place{Folder: filepath.ToSlash(folder)},
		Title: strings.TrimSpace(*title), Command: *command,
		Process: processOf(os.Getpid()), Session: surroundingSession(), AskedAt: time.Now().UTC(),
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
	fmt.Fprintln(os.Stderr, "asked the user in Régie to run the command; waiting for the answer")
	if err := waitForYes(ctx, book, request.ID, output); err != nil {
		return err
	}
	_, err = fmt.Fprintln(output, "the user says in Régie that the command was run; check its result")
	return err
}
