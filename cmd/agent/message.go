package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/chrismoussounda/control-room/internal/agent"
	"github.com/chrismoussounda/control-room/internal/message"
	"github.com/chrismoussounda/control-room/internal/session"
)

const messageWait = 20 * time.Second

func messageCommand(ctx context.Context, args []string, output io.Writer) error {
	usage := errors.New("usage: agent message [-file file] <session, or machine/session> [text]\n" +
		"       agent message -open <folder> | -close <folder>")
	flags := flag.NewFlagSet("message", flag.ContinueOnError)
	config := configFlag(flags)
	file := flags.String("file", "", "file that holds the text")
	open := flags.String("open", "", "project whose sessions take messages from other machines")
	shut := flags.String("close", "", "project whose sessions no longer do")
	if help, err := parse(flags, args); err != nil {
		if help {
			return nil
		}
		return err
	}
	configs := []string{*config}
	given := false
	flags.Visit(func(f *flag.Flag) { given = given || f.Name == "config" })
	if !given {
		all, err := agent.ConfigPaths()
		if err != nil {
			return err
		}
		configs = all
	}
	if *open != "" || *shut != "" {
		if flags.NArg() > 0 || *file != "" || *open != "" && *shut != "" {
			return usage
		}
		return openProject(ctx, configs, *open, *shut, output)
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
	transcript, err := lister.Transcript(ctx, sender.ID)
	if err != nil {
		return err
	}
	name, bypass := flags.Arg(0), session.Bypasses(transcript)
	to, err := session.Named(sessions, name)
	machine, there, remote := strings.Cut(name, "/")
	if errors.Is(err, session.ErrNotOpen) && remote {
		err = sendFar(ctx, configs, machine, message.Incoming{
			ID: rand.Text(), From: sender.ID, Name: sender.Name, To: there, Bypass: bypass, Text: text,
		})
		to.Name = name
	} else if err == nil {
		err = sendHere(ctx, lister, message.Beside(configs[0]), sender, to, bypass, text)
	}
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(output, "%s has the message\n", to.Name)
	return err
}

func sendHere(ctx context.Context, lister session.Lister, book *message.Book, sender, to session.Session, bypass bool, text string) error {
	if err := book.Count(ctx, message.Entry{At: time.Now().UTC(), From: sender.ID, Name: sender.Name, To: to.ID}); err != nil {
		return err
	}
	return messageService(lister).Send(ctx, to.ID, message.Message{
		ID: rand.Text(), From: sender.ID, Name: sender.Name, Bypass: bypass, Text: text,
		Answer: fmt.Sprintf("%s message %s \"…\"", selfCommand(), sender.ID),
	})
}

func sendFar(ctx context.Context, configs []string, machine string, in message.Incoming) error {
	err := agent.ErrNotEnrolled
	for _, config := range configs {
		tried := sendThrough(ctx, config, machine, in)
		if errors.Is(tried, agent.ErrNotEnrolled) {
			continue
		}
		if err = tried; !errors.Is(err, message.ErrUnknownMachine) {
			return err
		}
	}
	return err
}

func sendThrough(ctx context.Context, config, machine string, in message.Incoming) error {
	cfg, err := agent.Load(config)
	if err != nil {
		return err
	}
	address, err := cfg.MessageURL(machine)
	if err != nil {
		return err
	}
	body, err := json.Marshal(in)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, messageWait)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, address, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("reach the hub: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck
	if resp.StatusCode == http.StatusNoContent {
		return nil
	}
	var refusal struct {
		Error string `json:"error"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&refusal) != nil || refusal.Error == "" {
		return fmt.Errorf("the hub answered %s", resp.Status)
	}
	if refusal.Error == message.ErrUnknownMachine.Error() {
		return message.ErrUnknownMachine
	}
	return errors.New(refusal.Error)
}

func openProject(ctx context.Context, configs []string, open, shut string, output io.Writer) error {
	for _, config := range configs {
		if _, err := agent.Load(config); errors.Is(err, agent.ErrNotEnrolled) {
			continue
		}
		book := message.Beside(config)
		var err error
		if open != "" {
			err = book.Open(ctx, open)
		} else {
			err = book.Close(ctx, shut)
		}
		if err != nil {
			return err
		}
		folders, err := book.Folders()
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(output, "%s: open to other machines: %s\n", config, strings.Join(folders, ", ")); err != nil {
			return err
		}
	}
	return nil
}

func messageService(lister session.Lister) message.Service {
	return message.Service{Inbox: lister.Inbox, Transcript: lister.Transcript}
}

func messageGate(lister session.Lister, config string) message.Gate {
	return message.Gate{
		Sessions: lister.List, Book: message.Beside(config), Service: messageService(lister),
		Answer: func(machineID, sessionID string) string {
			return fmt.Sprintf("%s message -config %q %q \"…\"", selfCommand(), strings.ReplaceAll(config, `\`, "/"), machineID+"/"+sessionID)
		},
	}
}

func selfCommand() string {
	self, err := os.Executable()
	if err != nil {
		return "agent"
	}
	return fmt.Sprintf("%q", strings.ReplaceAll(self, `\`, "/"))
}
