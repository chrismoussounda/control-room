package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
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
		if _, missing := agent.Load(config); errors.Is(missing, agent.ErrNotEnrolled) {
			continue
		}
		// The other machine counts only what comes to it.
		book, entry := message.Beside(config), message.Entry{At: time.Now().UTC(), From: in.From, Name: in.Name, Machine: machine, To: in.To}
		if full, err := book.Full(entry); err != nil || full {
			return errors.Join(err, message.ErrTooMany)
		}
		to, tried := sendThrough(ctx, config, machine, in)
		if tried == nil {
			entry.Typed, entry.To = in.To, cmp.Or(to, in.To)
			return book.Note(ctx, entry)
		}
		if !errors.Is(tried, message.ErrUnknownMachine) && !errors.Is(tried, errHubAway) {
			return tried
		}
		// A hub that does not answer says more than one that does not know the machine.
		if !errors.Is(err, errHubAway) {
			err = tried
		}
	}
	return err
}

var errHubAway = errors.New("reach the hub")

// A hub that is asleep must leave time to ask the next one, and its silence be told from a lost answer.
var hubClient = &http.Client{Transport: &http.Transport{
	Proxy:               http.ProxyFromEnvironment,
	DialContext:         (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
	TLSHandshakeTimeout: 5 * time.Second,
}}

func sendThrough(ctx context.Context, config, machine string, in message.Incoming) (to string, err error) {
	cfg, err := agent.Load(config)
	if err != nil {
		return "", err
	}
	address, err := cfg.MessageURL(machine)
	if err != nil {
		return "", err
	}
	body, err := json.Marshal(in)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, messageWait)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, address, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := hubClient.Do(req)
	if err != nil {
		// Later than the dialling, the message may have arrived: another hub would bring it twice.
		if dialling := new(net.OpError); errors.As(err, &dialling) && dialling.Op == "dial" {
			return "", fmt.Errorf("%w: %w", errHubAway, err)
		}
		return "", fmt.Errorf("pass the message to the hub: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck
	if resp.StatusCode == http.StatusNoContent {
		return "", nil
	}
	var answer struct {
		To    string `json:"to"`
		Error string `json:"error"`
	}
	unread := json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&answer)
	switch {
	case resp.StatusCode == http.StatusOK:
		return answer.To, nil
	// An older hub does not know the route.
	case resp.StatusCode == http.StatusNotFound && (unread != nil || answer.Error == ""):
		return "", fmt.Errorf("%w: it answered %s", errHubAway, resp.Status)
	case unread != nil || answer.Error == "":
		return "", fmt.Errorf("the hub answered %s", resp.Status)
	}
	if answer.Error == message.ErrUnknownMachine.Error() {
		return "", message.ErrUnknownMachine
	}
	return "", errors.New(answer.Error)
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
