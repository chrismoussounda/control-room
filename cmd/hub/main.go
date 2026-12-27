package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/chrismoussounda/control-room/internal/auth"
	"github.com/chrismoussounda/control-room/internal/autostart"
	"github.com/chrismoussounda/control-room/internal/background"
	"github.com/chrismoussounda/control-room/internal/hub"
	"github.com/chrismoussounda/control-room/internal/push"
	"github.com/chrismoussounda/control-room/internal/server"
	"github.com/chrismoussounda/control-room/internal/store"
	"github.com/chrismoussounda/control-room/internal/webui"
)

var version = "dev"

const autostartName = "Regie hub"

func main() {
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: hub [-version] <serve|enrol|passkey|autostart> [flags]")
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
	case "passkey":
		err = printCode(ctx, flag.Args()[1:], auth.PurposePasskey)
	case "autostart":
		err = autostartCommand(ctx, flag.Args()[1:])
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

type serveOptions struct {
	addr, database, public *string
	quiet                  *bool
}

func serveFlags() (*flag.FlagSet, serveOptions) {
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	return flags, serveOptions{
		addr:     flags.String("addr", "127.0.0.1:7420", "loopback address to listen on"),
		database: flags.String("db", defaultDatabase(), "database file"),
		public:   flags.String("url", "", "address people type to reach the hub (default: http://localhost and the port of -addr)"),
		quiet:    flags.Bool("background", false, "write to a log file beside the database instead of the console"),
	}
}

func serve(ctx context.Context, args []string) error {
	flags, options := serveFlags()
	if help, err := parse(flags, args); err != nil {
		if help {
			return nil
		}
		return err
	}
	if *options.quiet {
		if err := background.LogBeside(*options.database); err != nil {
			return err
		}
	}
	publicURL, err := publicAddress(*options.public, *options.addr)
	if err != nil {
		return err
	}
	db, err := openStore(ctx, *options.database)
	if err != nil {
		return err
	}
	defer db.Close() //nolint:errcheck
	codes := auth.NewCodes(db, time.Now)
	passkeys, err := auth.New(auth.Config{Store: db, Codes: codes, Now: time.Now, URL: publicURL})
	if err != nil {
		return err
	}
	var web http.Handler
	if files := webui.Files(); files != nil {
		web = webui.Handler(files)
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	notifier, err := push.New(ctx, db, http.DefaultClient, time.Now)
	if err != nil {
		return err
	}
	h, err := hub.New(ctx, hub.Config{Store: db, Codes: codes, Auth: passkeys, Now: time.Now, URL: publicURL, Web: web, Notifier: notifier})
	if err != nil {
		return err
	}
	defer func() {
		cancel()
		h.Wait()
	}()
	registered, err := passkeys.Registered(ctx)
	if err != nil {
		return err
	}
	return server.Run(ctx, *options.addr, h.Handler(), func(listening net.Addr) {
		fmt.Printf("listening on http://%s for %s\n", listening, publicURL)
		if registered {
			return
		}
		// Whoever can read the log must not find a code in it.
		if *options.quiet {
			fmt.Printf("no passkey yet: run `%s` for a code, then open %s\n", passkeyCommand(*options.database), publicURL)
			return
		}
		code, _, err := codes.Issue(ctx, auth.PurposePasskey)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}
		fmt.Printf("no passkey yet: open %s and create one with the code %s (10 minutes; `hub passkey` gives another)\n", publicURL, code)
	})
}

// A code is only good for the hub that reads the database it was written to.
func passkeyCommand(database string) string {
	if database == defaultDatabase() {
		return "hub passkey"
	}
	if absolute, err := filepath.Abs(database); err == nil {
		database = absolute
	}
	return fmt.Sprintf(`hub passkey -db "%s"`, database)
}

// Passkeys are bound to the name in the address bar, so the hub has to know it.
func publicAddress(given, addr string) (*url.URL, error) {
	if given == "" {
		_, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, fmt.Errorf("read the address %q: %w", addr, err)
		}
		given = "http://" + net.JoinHostPort("localhost", port)
	}
	u, err := url.Parse(given)
	if err != nil {
		return nil, fmt.Errorf("read the address %q: %w", given, err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("the address %q must start with http:// or https://", given)
	}
	return &url.URL{Scheme: u.Scheme, Host: u.Host}, nil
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

func autostartCommand(ctx context.Context, args []string) error {
	switch {
	case len(args) == 1 && args[0] == "off":
		if err := autostart.Off(autostartName); err != nil {
			return err
		}
		fmt.Println("no longer starts at sign-in")
		return nil
	case len(args) > 0 && args[0] == "on":
	default:
		return errors.New("usage: hub autostart <on|off> [flags of serve]")
	}
	flags, options := serveFlags()
	if help, err := parse(flags, args[1:]); err != nil {
		if help {
			return nil
		}
		return err
	}
	if err := autostart.ForBackground(flags); err != nil {
		return err
	}
	if err := server.CheckAddr(ctx, *options.addr); err != nil {
		return err
	}
	if _, err := publicAddress(*options.public, *options.addr); err != nil {
		return err
	}
	given, err := autostart.GivenFlags(flags, "db")
	if err != nil {
		return err
	}
	program, err := autostart.Current(autostartName, append([]string{"serve"}, given...)...)
	if err != nil {
		return err
	}
	if err := autostart.On(program); err != nil {
		return err
	}
	fmt.Println("starts at the next sign-in; it writes to", *options.database+".log")
	return nil
}
