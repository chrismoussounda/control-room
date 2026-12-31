package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/chrismoussounda/control-room/internal/box"
	"github.com/chrismoussounda/control-room/internal/load"
	"github.com/chrismoussounda/control-room/internal/session"
	"github.com/chrismoussounda/control-room/internal/turns"
)

const (
	// waitedTooLong is EX_TEMPFAIL: the command did not run, and may later.
	waitedTooLong = 75

	// heldVariable tells the commands of a job what it holds.
	heldVariable = "REGIE_TURN_NEEDS"

	defaultWait = 30 * time.Minute
	// timeToEnd is what a command that was stopped has before it is killed.
	timeToEnd = 5 * time.Second
	whatLimit = 2000
	needsHelp = "what only one job can hold, separated by commas, for example phone,port-3000"
	whatHelp  = "what the job is, for those who wait"
	waitHelp  = "longest wait"
)

var errStopped = errors.New("the user stopped this job from Régie: do not start it again without asking them")

func runInTurn(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	config := configFlag(flags)
	memory := flags.Uint64("memory", 1000, "memory the job needs, in MB; on Linux it is killed past that")
	needs := flags.String("needs", "", needsHelp)
	what := flags.String("what", "", whatHelp)
	wait := flags.Duration("wait", defaultWait, waitHelp)
	if help, err := parse(flags, args); err != nil {
		if help {
			return nil
		}
		return err
	}
	if flags.NArg() == 0 {
		return errors.New("usage: agent run [-memory MB] [-needs names] [-what text] [-wait time] -- <command>")
	}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	command, err := commandOf(ctx, flags.Args())
	if err != nil {
		return err
	}
	if *what == "" {
		*what = strings.Join(flags.Args(), " ")
		if whole := []rune(*what); len(whole) > whatLimit {
			*what = string(whole[:whatLimit]) + "…"
		}
	}

	letGo, err := endWithThisProcess()
	if err != nil {
		return err
	}
	defer func() {
		// A job that was stopped may leave programs behind: they end with this process.
		if ctx.Err() == nil {
			letGo()
		}
	}()
	job := newJob(*what, *needs)
	job.Memory, job.Stoppable = *memory<<20, true
	outer, nested := os.LookupEnv(heldVariable)
	if nested {
		// It is part of a job that has its turn, and would wait for it without end.
		held := names(outer)
		job.Memory = 0
		job.Needs = slices.DeleteFunc(job.Needs, func(need string) bool { return slices.Contains(held, need) })
		command.Env = append(os.Environ(), heldVariable+"="+strings.Join(append(held, job.Needs...), ","))
	} else {
		command.Env = append(os.Environ(), heldVariable+"="+strings.Join(job.Needs, ","))
	}
	book := openBook(*config)
	done, err := startInTurn(ctx, book, job, *wait, tellWaiting)
	if err != nil {
		return err
	}
	defer done()
	over := func() bool { return false }
	if !nested {
		over = inBox(ctx, command, job.ID, job.Memory)
	}
	go func() {
		if book.Stopped(ctx, job.ID) {
			cancel(errStopped)
		}
	}()
	err = command.Run()
	if errors.Is(context.Cause(ctx), errStopped) {
		return errStopped
	}
	if err != nil && over() {
		fmt.Fprintf(os.Stderr, "Régie: this job was killed, it took more than its %d MB or than the machine has left for jobs\n", *memory)
	}
	return err
}

// inBox lets the command run without a box where there can be none, and says so on Linux.
func inBox(ctx context.Context, command *exec.Cmd, id string, memory uint64) (over func() bool) {
	over, err := box.Wrap(ctx, command, id, box.Limits{Memory: memory, Spare: turns.Spare, Room: load.Memory})
	if err == nil {
		return over
	}
	if ctx.Err() == nil && runtime.GOOS == "linux" {
		fmt.Fprintln(os.Stderr, "running without a memory limit:", err)
	}
	return func() bool { return false }
}

// startInTurn returns once the job may run, for as long as this process lives or until done.
func startInTurn(ctx context.Context, book *turns.Book, job turns.Job, wait time.Duration, tell func(reason string)) (done func(), err error) {
	done = func() {
		if err := book.Drop(context.WithoutCancel(ctx), job.ID); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
	err = book.Wait(ctx, job, job.Process, wait, tell)
	if err == nil {
		return done, nil
	}
	if ctx.Err() != nil {
		err = ctx.Err()
	} else if !errors.Is(err, turns.ErrWaitedTooLong) && !errors.Is(err, turns.ErrNeverFits) && len(job.Needs) == 0 {
		// The list helps jobs share the memory; without it they still have to run.
		fmt.Fprintln(os.Stderr, "running without a turn:", err)
		return done, nil
	}
	done()
	return nil, err
}

func commandOf(ctx context.Context, args []string) (*exec.Cmd, error) {
	command := exec.CommandContext(ctx, args[0], args[1:]...) //nolint:gosec // the command is the user's own
	if command.Err != nil {
		return nil, command.Err
	}
	switch strings.ToLower(filepath.Ext(command.Path)) {
	case ".cmd", ".bat":
		// cmd.exe takes a slash in the name of a file for an option.
		command.Args[0] = filepath.FromSlash(command.Args[0])
		quoted := slices.ContainsFunc(args[1:], func(arg string) bool { return arg == "" || strings.ContainsAny(arg, " \t") })
		if quoted && strings.Contains(command.Args[0], " ") {
			// cmd.exe drops the quotes around the path when others follow.
			return nil, fmt.Errorf("%s is a batch file with a space in its path, which takes no argument in quotes: start it from a shell, as in agent run -- bash -c '...'", command.Path)
		}
		// cmd.exe reads the arguments of a batch file once more, after Go has quoted them for a program.
		if slices.ContainsFunc(args[1:], func(arg string) bool { return strings.ContainsAny(arg, "&|<>^%\"()\r\n") }) {
			return nil, fmt.Errorf("%s is a batch file, which would misread one of these arguments: start it from a shell, as in agent run -- bash -c '...'", command.Path)
		}
	}
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	command.Cancel = func() error {
		if errors.Is(context.Cause(ctx), errStopped) {
			time.AfterFunc(timeToEnd, func() { _ = command.Process.Kill() })
		}
		return askToEnd(ctx, command.Process)
	}
	return command, nil
}

func turnCommand(ctx context.Context, args []string, output io.Writer) error {
	usage := errors.New("usage: agent turn <take -needs names -what text [-wait time] | free [-needs names] | status>")
	if len(args) == 0 {
		return usage
	}
	flags := flag.NewFlagSet("turn "+args[0], flag.ContinueOnError)
	config := configFlag(flags)
	needs, what, wait := new(string), new(string), new(time.Duration)
	switch args[0] {
	case "take":
		what = flags.String("what", "", whatHelp)
		wait = flags.Duration("wait", defaultWait, waitHelp)
		needs = flags.String("needs", "", needsHelp)
	case "free":
		needs = flags.String("needs", "", needsHelp+"; all when empty")
	case "status":
	default:
		return usage
	}
	if help, err := parse(flags, args[1:]); err != nil {
		if help {
			return nil
		}
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("%q is not expected; %w", flags.Arg(0), usage)
	}
	book := openBook(*config)
	if args[0] == "status" {
		jobs, err := book.Jobs()
		if err != nil {
			return err
		}
		return writeJobs(output, jobs, time.Now())
	}

	holder := surroundingSession()
	if holder.PID == 0 {
		return errors.New("a turn is held by a Claude session, and this command runs in none: use agent run")
	}
	if args[0] == "free" {
		freed, err := book.Release(ctx, holder, names(*needs)...)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(output, "freed: %s\n", strings.Join(freed, ", "))
		return err
	}
	job := newJob(*what, *needs)
	if job.What == "" || len(job.Needs) == 0 {
		return usage
	}
	if err := book.Wait(ctx, job, holder, *wait, tellWaiting); err != nil {
		return err
	}
	_, err := fmt.Fprintln(output, "taken until agent turn free, or the end of this session")
	return err
}

// turnHook reports its own failures without failing: a hook that does would be in the way of the command.
func turnHook(ctx context.Context, args []string, input io.Reader, output io.Writer) error {
	flags := flag.NewFlagSet("turn-hook", flag.ContinueOnError)
	config := configFlag(flags)
	wait := flags.Duration("wait", 9*time.Minute, waitHelp+", less than the timeout of the hook")
	if help, err := parse(flags, args); err != nil {
		if help {
			return nil
		}
		return err
	}
	holder := surroundingSession()
	if holder.PID == 0 {
		return nil
	}
	event, err := turns.ReadEvent(input)
	message := ""
	if err == nil {
		message, err = openBook(*config).Handle(ctx, event, processOf(os.Getpid()), holder, *wait)
	}
	if err != nil {
		message = "the hook for heavy commands failed: " + err.Error()
	}
	if message == "" {
		return nil
	}
	return json.NewEncoder(output).Encode(map[string]string{"systemMessage": "Régie: " + message})
}

func openBook(config string) *turns.Book {
	book := turns.Beside(config)
	book.Alive, book.Memory, book.End = session.Alive, load.Memory, session.End
	return book
}

func newJob(what, needs string) turns.Job {
	return turns.Job{ID: rand.Text(), What: what, Needs: names(needs), Process: processOf(os.Getpid()), Session: surroundingSession()}
}

func names(list string) []string {
	return strings.FieldsFunc(list, func(r rune) bool { return r == ',' || r == ' ' })
}

func processOf(pid int) turns.Process {
	return turns.Process{PID: pid, Start: session.Start(pid)}
}

// surroundingSession is the Claude session this command runs in: Claude Code gives its pid to all it starts.
func surroundingSession() turns.Process {
	pid, _ := strconv.Atoi(os.Getenv("CLAUDE_PID"))
	if !session.Alive(pid, "") {
		return turns.Process{}
	}
	return processOf(pid)
}

func tellWaiting(reason string) {
	fmt.Fprintf(os.Stderr, "%s waiting: %s\n", time.Now().Format("15:04"), reason)
}

func writeJobs(output io.Writer, jobs []turns.Job, now time.Time) error {
	table := tabwriter.NewWriter(output, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "STATE\tSINCE\tMEMORY\tNEEDS\tWHAT") //nolint:errcheck // Flush tells
	for _, job := range jobs {
		state, since := "waiting", job.AskedAt
		if job.StartedAt != nil {
			state, since = "running", *job.StartedAt
		}
		fmt.Fprintf(table, "%s\t%s\t%d MB\t%s\t%s\n", state, now.Sub(since).Round(time.Second), job.Memory>>20, strings.Join(job.Needs, ","), turns.Short(job.What)) //nolint:errcheck // as above
	}
	return table.Flush()
}
