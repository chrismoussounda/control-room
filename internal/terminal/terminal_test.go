package terminal

import (
	"bytes"
	"errors"
	"os"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

const testTimeout = 20 * time.Second

func shellSpec(script string) Spec {
	if runtime.GOOS == "windows" {
		return Spec{Title: "test", Command: "cmd.exe", Args: []string{"/d", "/c", script}}
	}
	return Spec{Title: "test", Command: "sh", Args: []string{"-c", script}}
}

func interactiveSpec() Spec {
	if runtime.GOOS == "windows" {
		return Spec{Title: "test", Command: "cmd.exe", Args: []string{"/d", "/q"}}
	}
	return Spec{Title: "test", Command: "sh"}
}

func readUntil(t *testing.T, output <-chan []byte, seen []byte, want string) {
	t.Helper()
	deadline := time.After(testTimeout)
	for !bytes.Contains(seen, []byte(want)) {
		select {
		case chunk, open := <-output:
			if !open {
				t.Fatalf("output closed before %q; got %q", want, seen)
			}
			seen = append(seen, chunk...)
		case <-deadline:
			t.Fatalf("no %q within %s; got %q", want, testTimeout, seen)
		}
	}
}

func waitDone(t *testing.T, term *Terminal) {
	t.Helper()
	select {
	case <-term.Done():
	case <-time.After(testTimeout):
		t.Fatal("the terminal did not exit")
	}
}

func TestOutputIsReplayedAfterTheProcessExits(t *testing.T) {
	m := NewManager()
	term, err := m.Start(shellSpec("echo regie-marker"))
	if err != nil {
		t.Fatal(err)
	}
	waitDone(t, term)

	replay, output, detach := term.Attach()
	defer detach()

	if !strings.Contains(string(replay), "regie-marker") {
		t.Errorf("replay %q does not hold the output", replay)
	}
	if _, open := <-output; open {
		t.Error("the output channel of an exited terminal is open")
	}
	if info := term.Info(); !info.Exited || info.ExitCode != 0 {
		t.Errorf("info = %+v, want exited with code 0", info)
	}
	if err := term.Write([]byte("x")); !errors.Is(err, ErrExited) {
		t.Errorf("Write after exit = %v, want ErrExited", err)
	}
}

func TestACommandNameIsFoundOnThePathWhenAFolderIsGiven(t *testing.T) {
	m := NewManager()
	spec := shellSpec("echo regie-marker")
	spec.Dir = t.TempDir()
	term, err := m.Start(spec)
	if err != nil {
		t.Fatal(err)
	}
	waitDone(t, term)

	if replay, _, _ := term.Attach(); !strings.Contains(string(replay), "regie-marker") {
		t.Errorf("replay %q does not hold the output", replay)
	}
}

func TestExitCodeIsReported(t *testing.T) {
	m := NewManager()
	term, err := m.Start(shellSpec("exit 3"))
	if err != nil {
		t.Fatal(err)
	}
	waitDone(t, term)

	if code := term.Info().ExitCode; code != 3 {
		t.Errorf("exit code %d, want 3", code)
	}
}

func TestInputReachesTheProcessAndEveryReaderGetsTheOutput(t *testing.T) {
	m := NewManager()
	defer m.CloseAll()
	term, err := m.Start(interactiveSpec())
	if err != nil {
		t.Fatal(err)
	}
	firstReplay, first, detachFirst := term.Attach()
	defer detachFirst()
	secondReplay, second, detachSecond := term.Attach()
	defer detachSecond()

	if err := term.Write([]byte("echo regie-$((40+2))-%OS%\r")); err != nil {
		t.Fatal(err)
	}

	want := "regie-42-"
	if runtime.GOOS == "windows" {
		want = "-Windows_NT"
	}
	readUntil(t, first, firstReplay, want)
	readUntil(t, second, secondReplay, want)
}

func TestResizeRejectsSizesOutOfRange(t *testing.T) {
	m := NewManager()
	defer m.CloseAll()
	term, err := m.Start(interactiveSpec())
	if err != nil {
		t.Fatal(err)
	}

	for _, size := range [][2]int{{0, 24}, {80, 0}, {-1, 24}, {5000, 24}} {
		if err := term.Resize(size[0], size[1]); err == nil {
			t.Errorf("Resize(%d, %d) was accepted", size[0], size[1])
		}
	}
	if err := term.Resize(120, 40); err != nil {
		t.Errorf("Resize(120, 40) = %v", err)
	}
}

func TestCloseKillsTheProcessAndForgetsTheTerminal(t *testing.T) {
	m := NewManager()
	term, err := m.Start(interactiveSpec())
	if err != nil {
		t.Fatal(err)
	}
	id := term.Info().ID

	if err := m.Close(id); err != nil {
		t.Fatal(err)
	}

	waitDone(t, term)
	if _, err := m.Get(id); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get after Close = %v, want ErrNotFound", err)
	}
	if err := m.Close(id); !errors.Is(err, ErrNotFound) {
		t.Errorf("second Close = %v, want ErrNotFound", err)
	}
}

func TestKillHangsUpWithoutWaitingForTheGracePeriod(t *testing.T) {
	m := NewManager()
	term, err := m.Start(interactiveSpec())
	if err != nil {
		t.Fatal(err)
	}
	_, output, detach := term.Attach()
	defer detach()
	if err := term.Write([]byte("echo ready-marker\r")); err != nil {
		t.Fatal(err)
	}
	readUntil(t, output, nil, "ready-marker")

	killedAt := time.Now()
	term.Kill()
	term.Kill()

	waitDone(t, term)
	if took := time.Since(killedAt); took >= killGrace {
		t.Errorf("the shell took %s to end, so it was killed and not hung up", took)
	}
	if err := term.Resize(80, 24); !errors.Is(err, ErrExited) {
		t.Errorf("Resize after Kill = %v, want ErrExited", err)
	}
}

func TestStartReportsACommandThatDoesNotExist(t *testing.T) {
	m := NewManager()
	if _, err := m.Start(Spec{Command: "regie-no-such-command"}); err == nil {
		t.Fatal("a missing command was started")
	}
	if len(m.List()) != 0 {
		t.Error("a terminal that failed to start is listed")
	}
}

func TestASlowReaderIsCutOffWithoutBlockingTheOthers(t *testing.T) {
	term := &Terminal{subscribers: map[chan []byte]struct{}{}, cutOff: map[chan []byte]struct{}{}, done: make(chan struct{})}
	_, slow, detach := term.Attach()
	defer detach()

	for range subscriberSlack + 1 {
		term.publish([]byte("x"))
	}

	received := 0
	for range slow {
		received++
	}
	if !term.FellBehind(slow) {
		t.Error("the slow reader is not told that it fell behind")
	}
	if received != subscriberSlack {
		t.Errorf("slow reader got %d chunks before being cut off, want %d", received, subscriberSlack)
	}
	if replay, _, _ := term.Attach(); len(replay) != subscriberSlack+1 {
		t.Errorf("replay holds %d bytes, want %d", len(replay), subscriberSlack+1)
	}
}

func TestReplayKeepsOnlyTheMostRecentOutput(t *testing.T) {
	term := &Terminal{subscribers: map[chan []byte]struct{}{}, cutOff: map[chan []byte]struct{}{}, done: make(chan struct{})}
	term.publish(bytes.Repeat([]byte("a"), replayLimit))
	term.publish([]byte("tail"))

	replay, _, detach := term.Attach()
	defer detach()

	if len(replay) != replayLimit || !bytes.HasSuffix(replay, []byte("atail")) {
		t.Errorf("replay has %d bytes ending in %q", len(replay), replay[len(replay)-5:])
	}
}

func TestReplayStartsAtALineWhenOneIsNearTheCut(t *testing.T) {
	term := &Terminal{subscribers: map[chan []byte]struct{}{}, cutOff: map[chan []byte]struct{}{}, done: make(chan struct{})}
	term.publish([]byte("xxxxxxxxxx\n"))
	term.publish(bytes.Repeat([]byte("a"), replayLimit-5))

	replay, _, detach := term.Attach()
	defer detach()

	if len(replay) != replayLimit-5 || replay[0] != 'a' {
		t.Errorf("replay has %d bytes and starts with %q, want it to start after the line break", len(replay), replay[:1])
	}
}

func role(t *testing.T, term *Terminal, output <-chan []byte) (answers, told bool) {
	t.Helper()
	select {
	case answers = <-term.Roles(output):
		return answers, true
	default:
		return false, false
	}
}

func newTestTerminal() *Terminal {
	return &Terminal{subscribers: map[chan []byte]struct{}{}, cutOff: map[chan []byte]struct{}{}, done: make(chan struct{})}
}

func TestTheOldestReaderAnswersUntilAnotherOneClaimsTheRole(t *testing.T) {
	term := newTestTerminal()
	_, first, detachFirst := term.Attach()
	defer detachFirst()
	_, second, detachSecond := term.Attach()
	defer detachSecond()

	if answers, told := role(t, term, first); !told || !answers {
		t.Fatal("the oldest reader is not told to answer")
	}
	if _, told := role(t, term, second); told {
		t.Fatal("a later reader is given a role while the oldest one answers")
	}

	term.Claim(second)
	term.Claim(second)
	if answers, told := role(t, term, second); !told || !answers {
		t.Error("the reader that claimed the role is not told to answer")
	}
	if answers, told := role(t, term, first); !told || answers {
		t.Error("the reader that lost the role is not told to stop")
	}
}

func TestTheRolePassesOnWhenTheAnsweringReaderLeaves(t *testing.T) {
	term := newTestTerminal()
	_, first, detachFirst := term.Attach()
	_, second, detachSecond := term.Attach()
	_, third, detachThird := term.Attach()
	defer detachThird()

	detachSecond()
	if _, told := role(t, term, third); told {
		t.Error("a reader was promoted while the answering one is still there")
	}
	detachFirst()
	if answers, told := role(t, term, third); !told || !answers {
		t.Error("the next reader does not take over when the answering one leaves")
	}
	if term.Roles(first) != nil || term.Roles(second) != nil {
		t.Error("a detached reader still has a role")
	}
}

func TestAReaderThatIsCutOffHandsTheRoleOver(t *testing.T) {
	term := newTestTerminal()
	_, slow, detachSlow := term.Attach()
	defer detachSlow()
	_, fast, detachFast := term.Attach()
	defer detachFast()

	for range subscriberSlack + 1 {
		term.publish([]byte("x"))
		select {
		case <-fast:
		default:
		}
	}

	if answers, told := role(t, term, fast); !term.FellBehind(slow) || !told || !answers {
		t.Error("the reader that kept up does not answer after the slow one was cut off")
	}
}

func TestOnlyTheFirstReaderOfAStartingTerminalAnswersItsReplay(t *testing.T) {
	term := newTestTerminal()
	term.startedAt = time.Now()
	_, first, detachFirst := term.Attach()
	_, second, detachSecond := term.Attach()
	defer detachSecond()
	if !term.AnswersReplay(first) || term.AnswersReplay(second) {
		t.Error("the replay must be answered by the first reader alone")
	}
	detachFirst()
	_, third, detachThird := term.Attach()
	defer detachThird()
	if term.AnswersReplay(third) {
		t.Error("a later reader answers a replay that was already answered")
	}

	old := newTestTerminal()
	old.startedAt = time.Now().Add(-freshFor)
	_, late, detachLate := old.Attach()
	defer detachLate()
	if old.AnswersReplay(late) {
		t.Error("a reader that comes long after the start answers queries nobody waits for any more")
	}
}

func TestKillLeavesAnExitedTerminalAlone(t *testing.T) {
	m := NewManager()
	term, err := m.Start(shellSpec("echo done"))
	if err != nil {
		t.Fatal(err)
	}
	waitDone(t, term)

	term.Kill()

	if code := term.Info().ExitCode; code != 0 {
		t.Errorf("exit code after Kill = %d, want 0", code)
	}
}

func TestAProcessIsFoundInTheTerminalItWasStartedIn(t *testing.T) {
	m := NewManager()
	defer m.CloseAll()
	script := "sh -c 'echo pid=$$end; sleep 60'; echo"
	if runtime.GOOS == "windows" {
		script = `powershell -NoProfile -Command echo pid=$($PID)end; Start-Sleep 60`
	}
	if _, err := m.Start(interactiveSpec()); err != nil {
		t.Fatal(err)
	}
	term, err := m.Start(shellSpec(script))
	if err != nil {
		t.Fatal(err)
	}
	replay, output, detach := term.Attach()
	defer detach()
	seen := append([]byte{}, replay...)
	found := regexp.MustCompile(`pid=(\d+)end`)
	deadline := time.After(testTimeout)
	for !found.Match(seen) {
		select {
		case chunk := <-output:
			seen = append(seen, chunk...)
		case <-deadline:
			t.Fatalf("no pid in %q", seen)
		}
	}
	child, err := strconv.Atoi(string(found.FindSubmatch(seen)[1]))
	if err != nil {
		t.Fatal(err)
	}

	if got := m.Holding(child); got != term.Info().ID {
		t.Errorf("the child is in terminal %q, want %q", got, term.Info().ID)
	}
	if got := m.Holding(os.Getpid()); got != "" {
		t.Errorf("a process outside every terminal is in %q", got)
	}
}

func TestGrowNeverShrinks(t *testing.T) {
	m := NewManager()
	defer m.CloseAll()
	spec := interactiveSpec()
	spec.Cols, spec.Rows = 100, 24
	term, err := m.Start(spec)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range [][2]int{{80, 40}, {80, 20}} {
		if err := m.Grow(term.Info().ID, want[0], want[1]); err != nil || term.cols != 100 || term.rows != 40 {
			t.Errorf("asked %v: %dx%d, %v", want, term.cols, term.rows, err)
		}
	}
}
