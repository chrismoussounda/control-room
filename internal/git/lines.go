package git

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"
)

const lineKept = 64 << 10

// Lines hands over each line of a command, its start only when it is very long, until each answers false.
// The words are what git complained of, even when it ends well: a file it could not read, for one.
func Lines(ctx context.Context, folder string, each func(line string) bool, args ...string) (words string, err error) {
	running, stop := context.WithCancel(ctx)
	defer stop()
	command := Command(running, folder, append([]string{"--no-optional-locks", "-c", "core.quotePath=false"}, args...)...)
	// On Windows git can be a launcher: what it starts outlives it and keeps the output open.
	command.WaitDelay = time.Second
	var complaints bytes.Buffer
	command.Stderr = &complaints
	output, err := command.StdoutPipe()
	if err != nil {
		return "", err
	}
	if err := command.Start(); err != nil {
		return "", fmt.Errorf("run git: %w", err)
	}
	stopped := false
	for reader := bufio.NewReaderSize(output, lineKept); !stopped; {
		line, more, err := reader.ReadLine()
		if err != nil {
			if !errors.Is(err, io.EOF) {
				stop()
			}
			break
		}
		kept := strings.ToValidUTF8(string(line), "\uFFFD")
		for more && err == nil {
			_, more, err = reader.ReadLine()
		}
		stopped = !each(kept)
	}
	if stopped {
		stop()
		_ = output.Close()
	}
	err = command.Wait()
	// A command that is stopped ends with a code that can mean something else.
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	words = strings.TrimSpace(complaints.String())
	if stopped {
		return words, nil
	}
	var failed *exec.ExitError
	if errors.As(err, &failed) {
		return words, Failure{Command: args[0], Words: words, Code: failed.ExitCode()}
	}
	return words, err
}
