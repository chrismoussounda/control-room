package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/chrismoussounda/control-room/internal/server"
	"github.com/chrismoussounda/control-room/internal/session"
	"github.com/chrismoussounda/control-room/internal/terminal"
)

var version = "dev"

const sessionRefresh = 5 * time.Second

func main() {
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	var err error
	switch flag.Arg(0) {
	case "sessions":
		err = printSessions(ctx)
	case "serve":
		err = serve(ctx, flag.Args()[1:])
	default:
		stop()
		flag.Usage()
		os.Exit(2)
	}
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func newLister() (session.Lister, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return session.Lister{}, fmt.Errorf("find the home folder: %w", err)
	}
	return session.Lister{Home: home, Domain: session.HostDomain(), Alive: session.Alive}, nil
}

func printSessions(ctx context.Context) error {
	lister, err := newLister()
	if err != nil {
		return err
	}
	sessions, err := lister.List(ctx)
	if err != nil {
		return fmt.Errorf("list the sessions: %w", err)
	}
	return session.WriteTable(os.Stdout, session.WaitingFirst(sessions), time.Now())
}

func serve(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := flags.String("addr", "127.0.0.1:7421", "loopback address to listen on")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	lister, err := newLister()
	if err != nil {
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("find the home folder: %w", err)
	}
	terminals := terminal.NewManager()
	defer terminals.CloseAll()
	feed := session.NewFeed()
	go feed.Run(ctx, lister, sessionRefresh)
	handler := server.New(server.Deps{
		Sessions:  lister,
		Feed:      feed,
		Profiles:  lister.Profiles,
		Launcher:  terminal.Launcher{Home: home, Profiles: lister.Profiles, Environ: os.Environ, Shell: terminal.DefaultShell()},
		Terminals: terminals,
	})
	return server.Run(ctx, *addr, handler, func(listening net.Addr) {
		fmt.Printf("listening on http://%s\n", listening)
	})
}
