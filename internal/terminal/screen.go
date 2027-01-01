package terminal

import (
	"io"
	"strings"
	"sync"

	"charm.land/cvt"
)

// screen is what the output drew last, kept until more of it comes.
type screen struct {
	mu         sync.Mutex
	lines      []string
	output     int64
	cols, rows int
}

// Screen gives the lines a page would show now. It is drawn from the replay when asked for: most
// terminals are never read this way.
func (t *Terminal) Screen() []string {
	t.screen.mu.Lock()
	defer t.screen.mu.Unlock()
	t.sizeMu.Lock()
	cols, rows := t.cols, t.rows
	t.sizeMu.Unlock()
	t.mu.Lock()
	if t.screen.lines != nil && t.screen.output == t.written && t.screen.cols == cols && t.screen.rows == rows {
		t.mu.Unlock()
		return t.screen.lines
	}
	t.screen.output, t.screen.cols, t.screen.rows = t.written, cols, rows
	replay := append(t.dropped.sequences(), t.replay...)
	t.mu.Unlock()
	t.screen.lines = draw(replay, cols, rows)
	return t.screen.lines
}

func draw(output []byte, cols, rows int) []string {
	emulator := cvt.NewEmulator(cols, rows)
	// It answers the queries found in the output, and waits for somebody to read each answer.
	answered := make(chan struct{})
	go func() {
		defer close(answered)
		_, _ = io.Copy(io.Discard, emulator)
	}()
	_, _ = emulator.Write(output)
	lines := strings.Split(emulator.String(), "\n")
	_ = emulator.Close()
	<-answered
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \r")
	}
	return lines
}
