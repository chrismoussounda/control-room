package box

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/chrismoussounda/control-room/internal/load"
)

const (
	// slice holds all the boxes. A dash in its name would put it inside another one.
	slice    = "regiejobs.slice"
	runtime  = "XDG_RUNTIME_DIR"
	askLimit = 10 * time.Second

	settleLimit = 2 * time.Second
	settleEvery = 20 * time.Millisecond
)

func wrap(ctx context.Context, command *exec.Cmd, id string, limits Limits) (func() bool, error) {
	run, err := exec.LookPath("systemd-run")
	if err != nil {
		return nil, errors.Join(errors.ErrUnsupported, err)
	}
	if err := limitAll(ctx, limits); err != nil {
		return nil, err
	}
	unit := "regie-job-" + strings.ToLower(id) + ".scope"
	box := []string{"--user", "--scope", "--quiet", "--slice=" + slice, "-p", "OOMPolicy=kill", "-p", "MemorySwapMax=0"}
	if limits.Memory > 0 {
		box = append(box, "-p", fmt.Sprintf("MemoryMax=%d", limits.Memory))
	}
	// A recent systemd replaces $NAME in the command unless told not to; one before 254 never does, and
	// does not know the option.
	literal := append([]string{"--expand-environment=no"}, box...)
	// An older systemd may refuse one of these: better known before the command than instead of it.
	if ask(ctx, run, append(literal, "--collect", "--", "true")...) == nil {
		box = literal
	} else if err := ask(ctx, run, append(box, "--collect", "--", "true")...); err != nil {
		return nil, err
	}
	command.Env = withRuntime(command.Environ())
	command.Args = append(append(append([]string{run}, box...), "--unit="+unit, "--", command.Path), command.Args[1:]...)
	command.Path = run
	return func() bool {
		ctx := context.WithoutCancel(ctx)
		if resultOf(ctx, unit) != "oom-kill" {
			return false
		}
		_, _ = systemctl(ctx, "reset-failed", unit)
		return true
	}, nil
}

// The command can be gone before systemd has closed the box: until then the result reads as a success.
func resultOf(ctx context.Context, unit string) string {
	for deadline := time.Now().Add(settleLimit); ; time.Sleep(settleEvery) {
		shown, err := systemctl(ctx, "show", unit, "-p", "ActiveState", "-p", "Result")
		if err != nil {
			return ""
		}
		state := map[string]string{}
		for line := range strings.Lines(shown) {
			name, value, _ := strings.Cut(strings.TrimSpace(line), "=")
			state[name] = value
		}
		if active := state["ActiveState"]; active == "failed" || active == "inactive" || time.Now().After(deadline) {
			return state["Result"]
		}
	}
}

// limitAll gives the boxes together what the other programs leave: each one had room when it started, but
// they may grow at the same time.
func limitAll(ctx context.Context, limits Limits) error {
	room, err := limits.Room()
	if err != nil {
		return err
	}
	left := room.Free - min(room.Free, limits.Spare)
	most := load.Used(fmt.Sprintf("/user.slice/user-%[1]d.slice/user@%[1]d.service/%[2]s", os.Getuid(), slice)) + max(left, limits.Memory)
	_, err = systemctl(ctx, "set-property", "--runtime", slice, fmt.Sprintf("MemoryMax=%d", most), "CPUWeight=20")
	return err
}

func systemctl(ctx context.Context, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, askLimit)
	defer cancel()
	command := exec.CommandContext(ctx, "systemctl", append([]string{"--user"}, args...)...) //nolint:gosec // names made here
	command.Env = withRuntime(os.Environ())
	output, err := command.Output()
	if err != nil {
		return "", fmt.Errorf("ask systemd for a box: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

func ask(ctx context.Context, program string, args ...string) error {
	ctx, cancel := context.WithTimeout(ctx, askLimit)
	defer cancel()
	command := exec.CommandContext(ctx, program, args...) //nolint:gosec // as above
	command.Env = withRuntime(os.Environ())
	if words, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("ask systemd for a box: %w: %s", err, strings.TrimSpace(string(words)))
	}
	return nil
}

// withRuntime tells where the systemd of the user listens: a service or a cron job may not know.
func withRuntime(environment []string) []string {
	if os.Getenv(runtime) != "" {
		return environment
	}
	return append(environment, fmt.Sprintf("%s=/run/user/%d", runtime, os.Getuid()))
}
