package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/chrismoussounda/control-room/internal/agent"
	"github.com/chrismoussounda/control-room/internal/approvals"
	"github.com/chrismoussounda/control-room/internal/aside"
	"github.com/chrismoussounda/control-room/internal/autostart"
	"github.com/chrismoussounda/control-room/internal/background"
	"github.com/chrismoussounda/control-room/internal/browser"
	"github.com/chrismoussounda/control-room/internal/busy"
	"github.com/chrismoussounda/control-room/internal/commands"
	"github.com/chrismoussounda/control-room/internal/limits"
	"github.com/chrismoussounda/control-room/internal/load"
	"github.com/chrismoussounda/control-room/internal/projects"
	"github.com/chrismoussounda/control-room/internal/relay"
	"github.com/chrismoussounda/control-room/internal/reply"
	"github.com/chrismoussounda/control-room/internal/server"
	"github.com/chrismoussounda/control-room/internal/session"
	"github.com/chrismoussounda/control-room/internal/takeover"
	"github.com/chrismoussounda/control-room/internal/terminal"
	"github.com/chrismoussounda/control-room/internal/turns"
)

var version = "dev"

const (
	sessionRefresh = 5 * time.Second
	configRefresh  = 5 * time.Second
	autostartName  = "Regie agent"
)

func main() {
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: agent [-version] <sessions|serve|enrol|connect|autostart|status-line|busy-hook|run|turn|turn-hook|question-hook|rules-hook|ask|check|best-profile|message> [flags]")
	}
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	var err error
	if strings.HasSuffix(flag.Arg(0), "-hook") && os.Getenv(aside.Marker) != "" {
		if flag.Arg(0) == "aside-hook" {
			err = json.NewEncoder(os.Stdout).Encode(aside.Refusal())
		}
		stop()
		if err != nil {
			os.Exit(2)
		}
		return
	}
	switch flag.Arg(0) {
	case "sessions":
		err = printSessions(ctx)
	case "serve":
		err = serve(ctx, flag.Args()[1:])
	case "enrol":
		err = enrol(ctx, flag.Args()[1:])
	case "connect":
		err = connect(ctx, flag.Args()[1:])
	case "autostart":
		err = autostartCommand(flag.Args()[1:])
	case "status-line":
		err = statusLine(flag.Args()[1:], os.Stdin, os.Stdout)
	case "busy-hook":
		err = busyHook(flag.Args()[1:], os.Stdin, os.Stdout)
	case "run":
		err = runInTurn(ctx, flag.Args()[1:])
	case "rules-hook":
		err = rulesHook(ctx, flag.Args()[1:], os.Stdin, os.Stdout)
	case "question-hook":
		err = questionHook(ctx, flag.Args()[1:], os.Stdin, os.Stdout)
	case "turn-hook":
		err = turnHook(ctx, flag.Args()[1:], os.Stdin, os.Stdout)
	case "turn":
		err = turnCommand(ctx, flag.Args()[1:], os.Stdout)
	case "ask":
		err = askCommand(ctx, flag.Args()[1:], os.Stdout)
	case "check":
		err = checkCommand(ctx, flag.Args()[1:], os.Stdout)
	case "message":
		err = messageCommand(ctx, flag.Args()[1:], os.Stdout)
	case "best-profile":
		err = bestProfile(ctx, os.Stdout)
	default:
		stop()
		flag.Usage()
		os.Exit(2)
	}
	stop()
	var ended *exec.ExitError
	if errors.As(err, &ended) {
		os.Exit(ended.ExitCode())
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(exitCode(err))
	}
}

func exitCode(err error) int {
	switch {
	case errors.Is(err, errSaidNo), errors.Is(err, errStopped):
		return saidNo
	case errors.Is(err, approvals.ErrMoved):
		return askedStale
	case errors.Is(err, turns.ErrWaitedTooLong):
		return waitedTooLong
	}
	return 1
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

func statusLine(args []string, input io.Reader, output io.Writer) error {
	flags := flag.NewFlagSet("status-line", flag.ContinueOnError)
	handoffAt := flags.Int("handoff", 0, "tokens of context at which you hand a session over to a new one")
	if help, err := parse(flags, args); err != nil {
		if help {
			return nil
		}
		return err
	}
	profileDir := os.Getenv("CLAUDE_CONFIG_DIR")
	if profileDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("find the home folder: %w", err)
		}
		profileDir = filepath.Join(home, "."+terminal.DefaultProfile)
	}
	line, err := limits.StatusLine(profileDir, input, *handoffAt, time.Now())
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(output, line)
	return err
}

func bestProfile(ctx context.Context, output io.Writer) error {
	lister, err := newLister()
	if err != nil {
		return err
	}
	best, err := server.BestProfile(ctx, server.Deps{Profiles: lister.Profiles, Limits: limitsUnder(lister.Home), Working: lister.Working})
	if err != nil {
		return err
	}
	if best == "" {
		return errors.New("no profile has known limits and room left")
	}
	_, err = fmt.Fprintln(output, best)
	return err
}

func limitsUnder(home string) func(profile string) (limits.Limits, error) {
	return func(profile string) (limits.Limits, error) {
		return limits.Read(filepath.Join(home, "."+profile), time.Now())
	}
}

func usesUnder(lister session.Lister) func(sessionID string) (limits.SessionUse, error) {
	return func(sessionID string) (limits.SessionUse, error) {
		profiles, err := lister.Profiles()
		if err != nil {
			return limits.SessionUse{}, err
		}
		for i, profile := range profiles {
			profiles[i] = filepath.Join(lister.Home, "."+profile)
		}
		return limits.ReadUse(profiles, sessionID)
	}
}

func busyHook(args []string, input io.Reader, output io.Writer) error {
	flags := flag.NewFlagSet("busy-hook", flag.ContinueOnError)
	config := configFlag(flags)
	if help, err := parse(flags, args); err != nil {
		if help {
			return nil
		}
		return err
	}
	keeper, err := openBusy(*config)
	if err != nil {
		return err
	}
	state, err := keeper.Read()
	if err != nil {
		return err
	}
	event, err := busy.ReadEvent(input)
	if err != nil {
		return err
	}
	handle := keeper.Back
	if state.Busy {
		handle = keeper.Handle
	}
	answer, err := handle(event, time.Now())
	if answer == nil {
		return err
	}
	if err != nil {
		// Claude Code drops the answer of a hook that fails.
		fmt.Fprintln(os.Stderr, err)
	}
	return json.NewEncoder(output).Encode(answer)
}

func openBusy(config string) (*busy.Keeper, error) {
	shared, err := agent.SharedPath(config)
	if err != nil {
		return nil, err
	}
	return busy.Beside(shared), nil
}

func parse(flags *flag.FlagSet, args []string) (help bool, err error) {
	if err := flags.Parse(args); err != nil {
		return errors.Is(err, flag.ErrHelp), err
	}
	return false, nil
}

func newDeps(ctx context.Context, config string, finder projects.Finder) (deps server.Deps, stop func(), err error) {
	lister, err := newLister()
	if err != nil {
		return server.Deps{}, nil, err
	}
	terminals := terminal.NewManager()
	lister.TerminalOf = terminals.Holding
	requests := openApprovals(config)
	asked, err := openQuestions()
	if err != nil {
		return server.Deps{}, nil, err
	}
	keeper, err := openBusy(config)
	if err != nil {
		return server.Deps{}, nil, err
	}
	lister.Asks = func() map[int][]session.Ask { return asksOf(requests) }
	feed := session.NewFeed()
	go feed.Run(ctx, lister, sessionRefresh)
	launcher := terminal.Launcher{Home: lister.Home, Profiles: lister.Profiles, Environ: os.Environ, Shell: terminal.DefaultShell()}
	taker := &takeover.Service{Find: lister.Original, End: session.End, Launcher: launcher, Terminals: terminals, Past: lister.PastOne, ListedIn: lister.InTerminal}
	return server.Deps{
		Sessions: lister,
		Messages: lister,
		Feed:     feed,
		Profiles: lister.Profiles,
		Limits:   limitsUnder(lister.Home),
		SignedIn: func(profile string) (bool, error) {
			return limits.SignedIn(filepath.Join(lister.Home, "."+profile))
		},
		Working: lister.Working,
		Load: func(ctx context.Context) (load.Machine, error) {
			sessions, err := lister.List(ctx)
			if err != nil {
				return load.Machine{}, err
			}
			open := make(map[int]string, len(sessions))
			for _, s := range sessions {
				open[s.PID] = s.ID
			}
			return load.Read(lister.Home, open)
		},
		Takeover:  taker,
		Resumer:   taker,
		Past:      lister,
		Usage:     usesUnder(lister),
		Reply:     &reply.Service{Find: lister.Original, Type: terminals.Type, Screen: terminals.Screen, Inbox: messageService(lister).Say, Subagents: lister.Subagents},
		Launcher:  launcher,
		Terminals: terminals,
		Busy:      keeper,
		Turns:     openBook(config),
		Approvals: requests,
		Questions: asked,
		Aside:     sideQuestions(lister, launcher.Spec),
		Checks:    openResults(config),
		Browser:   browser.New(),
		Commands:  &commands.Book{Sessions: lister.List, Spec: launcher.Spec, Ask: commands.AskClaude},
		Incoming:  messageGate(lister, config),
		Projects:  projects.NewBook(finder),
	}, terminals.CloseAll, nil
}

func serve(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := flags.String("addr", "127.0.0.1:7421", "loopback address to listen on")
	config, finder := configFlag(flags), projectFlags(flags)
	if help, err := parse(flags, args); err != nil {
		if help {
			return nil
		}
		return err
	}
	deps, stop, err := newDeps(ctx, *config, finder())
	if err != nil {
		return err
	}
	defer stop()
	return server.Run(ctx, *addr, server.New(deps), func(listening net.Addr) {
		fmt.Printf("listening on http://%s\n", listening)
	})
}

func configFlag(flags *flag.FlagSet) *string {
	path, err := agent.DefaultConfigPath()
	if err != nil {
		path = "agent.json"
	}
	return flags.String("config", path, "file that keeps this machine's hub and token; the busy state is kept beside it")
}

func enrol(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("enrol", flag.ContinueOnError)
	hub := flags.String("hub", "", "address of the hub, for example https://hub.example")
	code := flags.String("code", "", "one-time code given by the hub")
	host, _ := os.Hostname()
	name := flags.String("name", host, "name of this machine in the hub")
	config := configFlag(flags)
	if help, err := parse(flags, args); err != nil {
		if help {
			return nil
		}
		return err
	}
	if *hub == "" || *code == "" {
		return errors.New("enrol needs -hub and -code")
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cfg, err := agent.Enrol(ctx, http.DefaultClient, *hub, *code, *name)
	if err != nil {
		return err
	}
	if err := agent.Save(*config, cfg); err != nil {
		return err
	}
	release, err := agent.Lock(*config)
	if errors.Is(err, agent.ErrRunning) {
		fmt.Printf("enrolled as %q, the agent that runs here links to the hub in a moment\n", *name)
		return nil
	}
	if err == nil {
		release()
	}
	fmt.Printf("enrolled as %q, now run: agent connect\n", *name)
	return nil
}

// The names of -only are the user's choice of what this hub may show: without them every project goes.
func projectFlags(flags *flag.FlagSet) func() projects.Finder {
	root := flags.String("projects", "", "folder that holds your projects, to show their handoff, branch and pull requests; none without it")
	only := flags.String("only", "", "names of the only projects to show, separated by commas")
	return func() projects.Finder {
		names := projects.Names(*only)
		flags.Visit(func(given *flag.Flag) {
			// Given without a name, by a variable that is not set for example, it must not show everything.
			if given.Name == "only" && len(names) == 0 {
				names = []string{""}
			}
		})
		return projects.Finder{Root: *root, Only: names}
	}
}

func connectFlags() (flags *flag.FlagSet, config *string, quiet *bool, finder func() projects.Finder) {
	flags = flag.NewFlagSet("connect", flag.ContinueOnError)
	quiet = flags.Bool("background", false, "write to a log file beside the config instead of the console")
	return flags, configFlag(flags), quiet, projectFlags(flags)
}

func connect(ctx context.Context, args []string) error {
	flags, config, quiet, finder := connectFlags()
	if help, err := parse(flags, args); err != nil {
		if help {
			return nil
		}
		return err
	}
	if *quiet {
		if err := background.LogBeside(*config); err != nil {
			return err
		}
	}
	// Before the lock, so that a machine that is not enrolled is told so.
	if _, err := agent.Load(*config); err != nil {
		return err
	}
	release, err := agent.Lock(*config)
	if errors.Is(err, agent.ErrRunning) {
		return err
	}
	if err != nil {
		// The lock only guards against a mistake: a folder that cannot be written to is no reason to stop.
		fmt.Fprintln(os.Stderr, err)
	} else {
		defer release()
	}
	deps, stop, err := newDeps(ctx, *config, finder())
	if err != nil {
		return err
	}
	defer stop()
	api := server.API(deps)
	return agent.Follow(ctx, *config, configRefresh, func(ctx context.Context, cfg agent.Config) error {
		return link(ctx, cfg, api)
	})
}

func link(ctx context.Context, cfg agent.Config, api http.Handler) error {
	url, err := cfg.ConnectURL()
	if err != nil {
		return err
	}
	return relay.Agent{
		URL:     url,
		Token:   cfg.Token,
		Handler: api,
		Linked: func(up bool) {
			if up {
				fmt.Printf("linked to %s\n", cfg.Hub)
			} else {
				fmt.Printf("link to %s lost\n", cfg.Hub)
			}
		},
		Failed: func(err error, retry time.Duration) {
			fmt.Fprintf(os.Stderr, "%v, next try in %v\n", err, retry)
		},
	}.Run(ctx)
}

func autostartCommand(args []string) error {
	switch {
	case len(args) == 1 && args[0] == "off":
		if err := autostart.Off(autostartName); err != nil {
			return err
		}
		fmt.Println("no longer starts at sign-in")
		return nil
	case len(args) > 0 && args[0] == "on":
	default:
		return errors.New("usage: agent autostart <on|off> [flags of connect]")
	}
	flags, config, _, _ := connectFlags()
	if help, err := parse(flags, args[1:]); err != nil {
		if help {
			return nil
		}
		return err
	}
	if err := autostart.ForBackground(flags); err != nil {
		return err
	}
	if _, err := agent.Load(*config); err != nil {
		return err
	}
	given, err := autostart.GivenFlags(flags, "config", "projects")
	if err != nil {
		return err
	}
	program, err := autostart.Current(autostartName, append([]string{"connect"}, given...)...)
	if err != nil {
		return err
	}
	if err := autostart.On(program); err != nil {
		return err
	}
	fmt.Println("starts at the next sign-in; it writes to", *config+".log")
	return nil
}
