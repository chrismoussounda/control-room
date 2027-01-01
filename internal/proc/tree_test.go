package proc

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestTreeHelper(t *testing.T) {
	switch os.Getenv("TREE_HELPER") {
	case "parent":
		child := exec.CommandContext(t.Context(), os.Args[0], "-test.run=TestTreeHelper$") //nolint:gosec // this test again
		child.Env = append(os.Environ(), "TREE_HELPER=child")
		child.Stdout = os.Stdout
		_ = child.Run()
	case "child":
		_, _ = os.Stdout.WriteString("ready\n")
		time.Sleep(30 * time.Second)
	}
}

// The child holds the pipe of its parent: its end shows that the child is gone too.
func TestEndTreeEndsTheChildren(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=TestTreeHelper$") //nolint:gosec // this test again
	cmd.Env = append(os.Environ(), "TREE_HELPER=parent")
	EndTree(cmd)
	output, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	lines := bufio.NewScanner(output)
	if !lines.Scan() || !strings.Contains(lines.Text(), "ready") {
		t.Fatalf("got %q", lines.Text())
	}
	cancel()
	ended := make(chan struct{})
	go func() {
		for lines.Scan() { //nolint:revive // up to the end of the pipe
		}
		close(ended)
	}()
	select {
	case <-ended:
	case <-time.After(10 * time.Second):
		t.Error("the child goes on")
	}
	_ = cmd.Wait()
}
