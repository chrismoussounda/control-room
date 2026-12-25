package terminal

import (
	"bytes"
	"testing"
)

func TestModeTrackerKeepsTheLastStateOfEachPrivateMode(t *testing.T) {
	var m modeTracker
	m.feed([]byte("\x1b[?2004h\x1b[?1049;25h text \x1b[31m\x1b[?25l\x1b[?10"))
	m.feed([]byte("49l\x1b[4h\x1b[?12"))

	if got, want := string(m.sequences()), "\x1b[?25l\x1b[?1049l\x1b[?2004h"; got != want {
		t.Errorf("sequences = %q, want %q", got, want)
	}
}

func TestModeTrackerStopsAtItsLimit(t *testing.T) {
	var m modeTracker
	for number := range maxTrackedModes + 10 {
		m.feed([]byte("\x1b[?"))
		m.feed([]byte{byte('0' + number/100), byte('0' + number/10%10), byte('0' + number%10), 'h'})
	}
	m.feed([]byte("\x1b[?000l"))

	if len(m.modes) != maxTrackedModes {
		t.Errorf("tracks %d modes, want %d", len(m.modes), maxTrackedModes)
	}
	if m.modes[0] {
		t.Error("a tracked mode cannot be switched once the limit is reached")
	}
}

func TestReplayRestoresTheModesSwitchedInDroppedOutput(t *testing.T) {
	term := &Terminal{subscribers: map[chan []byte]struct{}{}, cutOff: map[chan []byte]struct{}{}, done: make(chan struct{})}
	term.publish([]byte("\x1b[?2004h\x1b[?25l\n"))
	term.publish(bytes.Repeat([]byte("a"), replayLimit))

	replay, _, detach := term.Attach()
	defer detach()

	if want := []byte("\x1b[?25l\x1b[?2004ha"); !bytes.HasPrefix(replay, want) {
		t.Errorf("replay starts with %q, want %q", replay[:len(want)], want)
	}
}

func TestReplayOfAnUntrimmedOutputIsLeftAsItIs(t *testing.T) {
	term := &Terminal{subscribers: map[chan []byte]struct{}{}, cutOff: map[chan []byte]struct{}{}, done: make(chan struct{})}
	term.publish([]byte("\x1b[?2004hprompt"))

	replay, _, detach := term.Attach()
	defer detach()

	if string(replay) != "\x1b[?2004hprompt" {
		t.Errorf("replay = %q", replay)
	}
}
