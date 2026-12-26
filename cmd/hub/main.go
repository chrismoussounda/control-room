package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/chrismoussounda/control-room/internal/auth"
	"github.com/chrismoussounda/control-room/internal/hub"
	"github.com/chrismoussounda/control-room/internal/server"
	"github.com/chrismoussounda/control-room/internal/store"
)

var version = "dev"

func main() {
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: hub [-version] <serve|enrol> [flags]")
	}
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	var err error
	switch flag.Arg(0) {
	case "serve":
		err = serve(ctx, flag.Args()[1:])
	case "enrol":
		err = printCode(ctx, flag.Args()[1:], auth.PurposeMachine)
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

func defaultDatabase() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "hub.db"
	}
	return filepath.Join(dir, "regie", "hub.db")
}

func openStore(ctx context.Context, path string) (*store.Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("create the folder of %s: %w", path, err)
	}
	return store.Open(ctx, path)
}

func parse(flags *flag.FlagSet, args []string) (help bool, err error) {
	if err := flags.Parse(args); err != nil {
		return errors.Is(err, flag.ErrHelp), err
	}
	return false, nil
}

func serve(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := flags.String("addr", "127.0.0.1:7420", "loopback address to listen on")
	database := flags.String("db", defaultDatabase(), "database file")
	if help, err := parse(flags, args); err != nil {
		if help {
			return nil
		}
		return err
	}
	db, err := openStore(ctx, *database)
	if err != nil {
		return err
	}
	defer db.Close() //nolint:errcheck
	h, err := hub.New(ctx, hub.Config{Store: db, Codes: auth.NewCodes(db, time.Now), Now: time.Now})
	if err != nil {
		return err
	}
	return server.Run(ctx, *addr, h.Handler(), func(listening net.Addr) {
		fmt.Printf("listening on http://%s\n", listening)
	})
}

func printCode(ctx context.Context, args []string, purpose string) error {
	flags := flag.NewFlagSet(purpose, flag.ContinueOnError)
	database := flags.String("db", defaultDatabase(), "database file")
	if help, err := parse(flags, args); err != nil {
		if help {
			return nil
		}
		return err
	}
	db, err := openStore(ctx, *database)
	if err != nil {
		return err
	}
	defer db.Close() //nolint:errcheck
	code, expiresAt, err := auth.NewCodes(db, time.Now).Issue(ctx, purpose)
	if err != nil {
		return err
	}
	fmt.Printf("%s (valid until %s)\n", code, expiresAt.Local().Format("15:04"))
	return nil
}
