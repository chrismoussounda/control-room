package terminal

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/aymanbagabas/go-pty"
)

const (
	replayLimit      = 1 << 20
	readChunk        = 32 << 10
	subscriberSlack  = 256
	replayLineSearch = 4 << 10
	drainQuiet       = 200 * time.Millisecond
	drainLimit       = 2 * time.Second
	killGrace        = 2 * time.Second
	freshFor         = 5 * time.Second
	maxDimension     = 1000
)

var ErrExited = errors.New("the terminal has exited")

type Spec struct {
	Title   string
	Command string
	Args    []string
	Dir     string
	// Env is the whole environment of the process; nil keeps the agent's.
	Env  []string
	Cols int
	Rows int
}

type Info struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	StartedAt time.Time `json:"startedAt"`
	Exited    bool      `json:"exited"`
	ExitCode  int       `json:"exitCode"`
}

type Terminal struct {
	id        string
	title     string
	startedAt time.Time
	pty       pty.Pty
	cmd       *pty.Cmd

	lastOutput atomic.Int64

	sizeMu     sync.Mutex
	closed     bool
	cols, rows int

	screen screen

	mu     sync.Mutex
	replay []byte
	// written counts all the output, the part the replay has dropped too.
	written     int64
	dropped     modeTracker
	subscribers map[chan []byte]struct{}
	cutOff      map[chan []byte]struct{}
	// Every page can answer the queries programs send to the terminal; one reader at a time is
	// told to, or each query would be answered once per open page.
	queue    []chan []byte
	answerer chan []byte
	roles    map[chan []byte]chan bool
	// The reader that attached while the terminal was starting: nobody has answered the queries of
	// its replay yet.
	fresh    chan []byte
	everRead bool
	exited   bool
	exitCode int
	done     chan struct{}
}

// Starting changes for a moment how this whole process takes Ctrl+C, so one start waits for another.
var startMu sync.Mutex

func start(id string, spec Spec, before func() error) (*Terminal, error) {
	cols, rows := spec.Cols, spec.Rows
	if !validSize(cols, rows) {
		cols, rows = 80, 24
	}
	// The pty library looks a bare command name up inside Dir on Windows, not on the PATH.
	command, err := exec.LookPath(spec.Command)
	if err != nil {
		return nil, fmt.Errorf("find %s: %w", spec.Command, err)
	}
	p, err := pty.New()
	if err != nil {
		return nil, fmt.Errorf("open a pseudo-terminal: %w", err)
	}
	if err := p.Resize(cols, rows); err != nil {
		_ = p.Close()
		return nil, fmt.Errorf("size the pseudo-terminal: %w", err)
	}
	cmd := p.Command(command, spec.Args...)
	cmd.Dir = spec.Dir
	cmd.Env = terminalEnviron(spec.Env)
	if err := before(); err != nil {
		_ = p.Close()
		return nil, err
	}
	startMu.Lock()
	err = startHeedingCtrlC(cmd.Start)
	startMu.Unlock()
	if err != nil {
		_ = p.Close()
		return nil, fmt.Errorf("start %s: %w", spec.Command, err)
	}
	t := &Terminal{
		id:          id,
		title:       spec.Title,
		startedAt:   time.Now().UTC(),
		pty:         p,
		cmd:         cmd,
		cols:        cols,
		rows:        rows,
		subscribers: map[chan []byte]struct{}{},
		cutOff:      map[chan []byte]struct{}{},
		done:        make(chan struct{}),
	}
	read := make(chan struct{})
	go t.readOutput(read)
	go t.waitForExit(read)
	return t, nil
}

func (t *Terminal) readOutput(finished chan<- struct{}) {
	defer close(finished)
	buf := make([]byte, readChunk)
	for {
		n, err := t.pty.Read(buf)
		if n > 0 {
			t.lastOutput.Store(time.Now().UnixNano())
			t.publish(append([]byte(nil), buf[:n]...))
		}
		if err != nil {
			return
		}
	}
}

func (t *Terminal) waitForExit(read <-chan struct{}) {
	err := t.cmd.Wait()
	t.drainOutput(read)
	// On Windows the read end reports nothing when the process exits: only closing the pseudo-terminal ends the read.
	t.closePty()
	<-read

	code := 0
	if t.cmd.ProcessState != nil {
		code = t.cmd.ProcessState.ExitCode()
	} else if err != nil {
		code = -1
	}
	t.mu.Lock()
	t.exited, t.exitCode = true, code
	for ch := range t.subscribers {
		close(ch)
	}
	t.subscribers = nil
	t.mu.Unlock()
	close(t.done)
}

// The Windows console host renders on its own clock, so the last output of a process can arrive after
// its exit; closing the pseudo-terminal at once would drop it.
func (t *Terminal) drainOutput(read <-chan struct{}) {
	exitedAt := time.Now()
	for time.Since(exitedAt) < drainLimit {
		quietSince := max(exitedAt.UnixNano(), t.lastOutput.Load())
		if time.Since(time.Unix(0, quietSince)) >= drainQuiet {
			return
		}
		select {
		case <-read:
			return
		case <-time.After(drainQuiet / 4):
		}
	}
}

func (t *Terminal) publish(chunk []byte) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.written += int64(len(chunk))
	t.replay = append(t.replay, chunk...)
	if extra := len(t.replay) - replayLimit; extra > 0 {
		// Starting at a line keeps the replay from opening in the middle of a character or an escape sequence.
		head := t.replay[extra:min(len(t.replay), extra+replayLineSearch)]
		if end := bytes.IndexByte(head, '\n'); end >= 0 {
			extra += end + 1
		}
		t.dropped.feed(t.replay[:extra])
		t.replay = append([]byte(nil), t.replay[extra:]...)
	}
	for ch := range t.subscribers {
		select {
		case ch <- chunk:
		default:
			// A reader that falls this far behind is cut off; it gets the replay when it attaches again.
			delete(t.subscribers, ch)
			t.cutOff[ch] = struct{}{}
			t.leaveQueue(ch)
			close(ch)
		}
	}
}

// FellBehind tells a reader whose channel was closed that it missed output, as opposed to having read
// everything up to the exit.
func (t *Terminal) FellBehind(output <-chan []byte) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	for ch := range t.cutOff {
		if (<-chan []byte)(ch) == output {
			return true
		}
	}
	return false
}

// Attach returns the recent output, then every later chunk on the channel, which is closed when the
// terminal exits or the reader is too slow.
func (t *Terminal) Attach() (replay []byte, output <-chan []byte, detach func()) {
	t.mu.Lock()
	defer t.mu.Unlock()
	replay = append(t.dropped.sequences(), t.replay...)
	ch := make(chan []byte, subscriberSlack)
	if t.exited {
		close(ch)
		return replay, ch, func() {}
	}
	t.subscribers[ch] = struct{}{}
	if t.roles == nil {
		t.roles = map[chan []byte]chan bool{}
	}
	t.roles[ch] = make(chan bool, 1)
	t.queue = append(t.queue, ch)
	if t.answerer == nil {
		t.setAnswerer(ch)
	}
	if !t.everRead && time.Since(t.startedAt) < freshFor {
		t.fresh = ch
	}
	t.everRead = true
	return replay, ch, func() {
		t.mu.Lock()
		defer t.mu.Unlock()
		delete(t.cutOff, ch)
		t.leaveQueue(ch)
		delete(t.roles, ch)
		if _, attached := t.subscribers[ch]; attached {
			delete(t.subscribers, ch)
			close(ch)
		}
	}
}

func (t *Terminal) leaveQueue(ch chan []byte) {
	if at := slices.Index(t.queue, ch); at >= 0 {
		t.queue = slices.Delete(t.queue, at, at+1)
	}
	if t.answerer != ch {
		return
	}
	t.answerer = nil
	if len(t.queue) > 0 {
		t.setAnswerer(t.queue[0])
	}
}

func (t *Terminal) setAnswerer(ch chan []byte) {
	if t.answerer == ch {
		return
	}
	if t.answerer != nil {
		t.tellRole(t.answerer, false)
	}
	t.answerer = ch
	t.tellRole(ch, true)
}

func (t *Terminal) tellRole(ch chan []byte, answers bool) {
	role := t.roles[ch]
	select {
	case <-role:
	default:
	}
	role <- answers
}

func (t *Terminal) reader(output <-chan []byte) chan []byte {
	for _, ch := range t.queue {
		if (<-chan []byte)(ch) == output {
			return ch
		}
	}
	return nil
}

// Roles tells a reader when it starts and stops being the one that answers the terminal's queries;
// only the latest change is kept.
func (t *Terminal) Roles(output <-chan []byte) <-chan bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if ch := t.reader(output); ch != nil {
		return t.roles[ch]
	}
	return nil
}

// Claim makes a reader the one that answers: the page in use, since a browser slows a hidden one
// down too much to answer in time.
func (t *Terminal) Claim(output <-chan []byte) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if ch := t.reader(output); ch != nil {
		t.setAnswerer(ch)
	}
}

// AnswersReplay reports whether a reader should answer the queries found in its replay.
func (t *Terminal) AnswersReplay(output <-chan []byte) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.fresh != nil && (<-chan []byte)(t.fresh) == output
}

func (t *Terminal) Write(input []byte) error {
	select {
	case <-t.done:
		return ErrExited
	default:
	}
	if _, err := t.pty.Write(input); err != nil {
		return fmt.Errorf("write to the terminal: %w", err)
	}
	return nil
}

func (t *Terminal) Resize(cols, rows int) error {
	if !validSize(cols, rows) {
		return fmt.Errorf("size %dx%d is out of range", cols, rows)
	}
	// Resizing a Windows pseudo-console after it is closed uses a freed handle.
	t.sizeMu.Lock()
	defer t.sizeMu.Unlock()
	if t.closed {
		return ErrExited
	}
	if err := t.pty.Resize(cols, rows); err != nil {
		return fmt.Errorf("resize the terminal: %w", err)
	}
	t.cols, t.rows = cols, rows
	return nil
}

func (t *Terminal) closePty() {
	t.sizeMu.Lock()
	defer t.sizeMu.Unlock()
	if t.closed {
		return
	}
	t.closed = true
	_ = t.pty.Close()
}

// Kill hangs up first: closing the pseudo-terminal tells the program and what it started to end
// (SIGHUP, CTRL_CLOSE_EVENT), which killing the top process alone does not. The kill is for a program
// that ignores it.
func (t *Terminal) Kill() {
	select {
	case <-t.done:
		return
	default:
	}
	if t.cmd.Process != nil {
		hangUp(t.cmd.Process)
	}
	t.closePty()
	go func() {
		select {
		case <-t.done:
		case <-time.After(killGrace):
			if t.cmd.Process != nil {
				killTree(t.cmd.Process)
			}
		}
	}()
}

func (t *Terminal) Done() <-chan struct{} { return t.done }

func (t *Terminal) Info() Info {
	t.mu.Lock()
	defer t.mu.Unlock()
	return Info{ID: t.id, Title: t.title, StartedAt: t.startedAt, Exited: t.exited, ExitCode: t.exitCode}
}

func validSize(cols, rows int) bool {
	return cols > 0 && rows > 0 && cols <= maxDimension && rows <= maxDimension
}
