package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/chrismoussounda/control-room/internal/session"
)

const (
	jobVariable   = "REGIE_TEST_JOB"
	runVariable   = "REGIE_TEST_RUN"
	stoppedScript = `sleep 300 & echo $!; setsid sleep 300 & echo $!; echo ready; wait`
	// One program in the way, one in a session of its own, one without the mark.
	jobScript = `sleep 300 & echo $!; setsid sleep 300 & echo $!; env -i sleep 300 & echo $!; echo ready; wait`
)

// TestJobOfAnotherProcess is the process that the tests below kill; it does nothing by itself.
func TestJobOfAnotherProcess(t *testing.T) {
	kind := os.Getenv(jobVariable)
	if kind == "" {
		t.Skip("started by the other tests")
	}
	letGo, err := endWithThisProcess()
	if err != nil {
		t.Fatal(err)
	}
	command := exec.Command("sh", "-c", jobScript)
	if kind == "nested" {
		command = exec.Command(os.Args[0], "-test.run=^TestJobOfAnotherProcess$")
		command.Env = append(os.Environ(), jobVariable+"=plain")
	}
	command.Stdout = os.Stdout
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	if kind == "let go" {
		letGo()
	}
	_ = command.Wait()
}

func startJob(t *testing.T, kind string) (job *exec.Cmd, programs map[int]string) {
	t.Helper()
	return startCommand(t, exec.Command(os.Args[0], "-test.run=^TestJobOfAnotherProcess$"), jobVariable+"="+kind)
}

func startCommand(t *testing.T, job *exec.Cmd, variable string) (_ *exec.Cmd, programs map[int]string) {
	t.Helper()
	job.Env = append(os.Environ(), variable)
	output, err := job.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := job.Start(); err != nil {
		t.Fatal(err)
	}
	programs = map[int]string{}
	t.Cleanup(func() {
		for pid, start := range programs {
			_ = session.End(t.Context(), pid, start)
		}
	})
	lines := bufio.NewReader(output)
	for {
		line, err := lines.ReadString('\n')
		if err != nil {
			t.Fatalf("the job has said %v, then %v", programs, err)
		}
		if line = strings.TrimSpace(line); line == "ready" {
			go io.Copy(io.Discard, lines) //nolint:errcheck
			return job, programs
		}
		if pid, err := strconv.Atoi(line); err == nil {
			programs[pid] = session.Start(pid)
		}
	}
}

func running(programs map[int]string) (list []string) {
	for pid, start := range programs {
		if session.Alive(pid, start) {
			list = append(list, fmt.Sprint(pid))
		}
	}
	return list
}

func TestAKilledJobEndsWhatItStarted(t *testing.T) {
	for _, kind := range []string{"plain", "nested"} {
		t.Run(kind, func(t *testing.T) {
			job, programs := startJob(t, kind)
			if got := running(programs); len(got) != 3 {
				t.Fatalf("%v run before the end, want 3 programs", got)
			}
			_ = job.Process.Kill()
			_, _ = job.Process.Wait()
			waitForTheEnd(t, programs)
		})
	}
}

// The shell alone gets the signal, and ends before what it started.
func TestAStoppedRunEndsWhatItStarted(t *testing.T) {
	config := filepath.Join(t.TempDir(), "agent.json")
	job, programs := startCommand(t, exec.Command(os.Args[0], "-test.run=^TestRunOfAnotherProcess$"), runVariable+"="+config)
	if got := running(programs); len(got) != 2 {
		t.Fatalf("%v run before the end, want 2 programs", got)
	}
	if err := job.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	_, _ = job.Process.Wait()
	waitForTheEnd(t, programs)
}

// TestRunOfAnotherProcess is the agent run that the test above stops.
func TestRunOfAnotherProcess(t *testing.T) {
	config := os.Getenv(runVariable)
	if config == "" {
		t.Skip("started by another test")
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM)
	defer stop()
	_ = runInTurn(ctx, []string{"-config", config, "-memory", "50", "--", "sh", "-c", stoppedScript})
}

func TestAJobIsStoppedThroughTheList(t *testing.T) {
	config := filepath.Join(t.TempDir(), "agent.json")
	job, programs := startCommand(t, exec.Command(os.Args[0], "-test.run=^TestRunOfAnotherProcess$"), runVariable+"="+config)
	book := openBook(config)
	jobs, err := book.Jobs()
	if err != nil || len(jobs) != 1 {
		t.Fatalf("%v, %v", jobs, err)
	}
	go job.Wait() //nolint:errcheck // a program nobody waits for would not count as ended
	if found, err := book.Stop(t.Context(), jobs[0].ID); !found || err != nil {
		t.Fatalf("found %t, %v", found, err)
	}
	waitForTheEnd(t, programs)
}

func waitForTheEnd(t *testing.T, programs map[int]string) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); len(running(programs)) > 0; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("%v still run", running(programs))
		}
	}
}

func TestWhatWasLetGoOutlivesTheJob(t *testing.T) {
	job, programs := startJob(t, "let go")
	// The guard has ended once letGo returned, and the job said nothing after that: give it the time.
	time.Sleep(500 * time.Millisecond)
	_ = job.Process.Kill()
	_, _ = job.Process.Wait()
	time.Sleep(500 * time.Millisecond)
	if got := running(programs); len(got) != 3 {
		t.Errorf("only %v still run", got)
	}
}
