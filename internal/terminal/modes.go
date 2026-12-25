package terminal

import (
	"sort"
	"strconv"
)

const (
	maxTrackedModes = 64
	maxModeParams   = 32
)

// modeTracker follows the DEC private modes (CSI ? Pm h, CSI ? Pm l) switched in output that the replay
// no longer holds: bracketed paste, alternate screen, mouse reporting, cursor keys. A page that opens
// later would otherwise draw the replay with every mode at its default.
type modeTracker struct {
	state  int
	params []byte
	modes  map[int]bool
}

const (
	modeGround = iota
	modeEscape
	modeCSI
	modePrivate
)

func (m *modeTracker) feed(output []byte) {
	for _, b := range output {
		switch {
		case b == 0x1b:
			m.state = modeEscape
		case m.state == modeEscape && b == '[':
			m.state = modeCSI
		case m.state == modeCSI && b == '?':
			m.state, m.params = modePrivate, m.params[:0]
		case m.state == modePrivate && (b == ';' || b >= '0' && b <= '9') && len(m.params) < maxModeParams:
			m.params = append(m.params, b)
		case m.state == modePrivate && (b == 'h' || b == 'l'):
			m.record(b == 'h')
			m.state = modeGround
		default:
			m.state = modeGround
		}
	}
}

func (m *modeTracker) record(on bool) {
	if m.modes == nil {
		m.modes = map[int]bool{}
	}
	number, digits := 0, false
	for _, b := range append(m.params, ';') {
		if b != ';' {
			number, digits = number*10+int(b-'0'), true
			continue
		}
		if _, known := m.modes[number]; digits && (known || len(m.modes) < maxTrackedModes) {
			m.modes[number] = on
		}
		number, digits = 0, false
	}
}

func (m *modeTracker) sequences() []byte {
	numbers := make([]int, 0, len(m.modes))
	for number := range m.modes {
		numbers = append(numbers, number)
	}
	sort.Ints(numbers)
	var out []byte
	for _, number := range numbers {
		out = append(out, "\x1b[?"...)
		out = strconv.AppendInt(out, int64(number), 10)
		if m.modes[number] {
			out = append(out, 'h')
		} else {
			out = append(out, 'l')
		}
	}
	return out
}
