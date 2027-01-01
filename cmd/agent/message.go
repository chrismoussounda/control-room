package main

import (
	"context"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/chrismoussounda/control-room/internal/message"
	"github.com/chrismoussounda/control-room/internal/session"
)

func messageCommand(ctx context.Context, args []string, output io.Writer) error {
	usage := errors.New("usage: agent message [-file file] <name or id of the session> [text]")
	flags := flag.NewFlagSet("message", flag.ContinueOnError)
	file := flags.String("file", "", "file that holds the text")
	if help, err := parse(flags, args); err != nil {
		if help {
			return nil
		}
		return err
	}
	text := strings.Join(flags.Args()[min(1, flags.NArg()):], " ")
	if *file != "" {
		data, err := os.ReadFile(*file)
		if err != nil {
			return err
		}
		text = string(data)
	}
	if flags.NArg() == 0 || strings.TrimSpace(text) == "" || *file != "" && flags.NArg() > 1 {
		return usage
	}
	lister, err := newLister()
	if err != nil {
		return err
	}
	sessions, err := lister.List(ctx)
	if err != nil {
		return fmt.Errorf("list the sessions: %w", err)
	}
	sender, err := session.Named(sessions, os.Getenv("CLAUDE_CODE_SESSION_ID"))
	if err != nil {
		return errors.New("a message is sent by a Claude session, and this command runs in none")
	}
	to, err := session.Named(sessions, flags.Arg(0))
	if err != nil {
		return err
	}
	transcript, err := lister.Transcript(ctx, sender.ID)
	if err != nil {
		return err
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	err = message.Service{Inbox: lister.Inbox, Transcript: lister.Transcript}.Send(ctx, to.ID, message.Message{
		ID: rand.Text(), From: sender.ID, Name: sender.Name, Bypass: session.Bypasses(transcript), Text: text,
		Answer: fmt.Sprintf("%q message %s \"…\"", strings.ReplaceAll(self, `\`, "/"), sender.ID),
	})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(output, "%s has the message\n", to.Name)
	return err
}
