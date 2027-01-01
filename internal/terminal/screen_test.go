package terminal

import (
	"slices"
	"testing"
)

func TestDraw(t *testing.T) {
	for _, tt := range []struct {
		name, output string
		want         []string
	}{
		{"text", "one\r\ntwo", []string{"one", "two", ""}},
		{"a line drawn again in part", "plan mode on\x1b[1;1Hauto\x1b[1;1H", []string{"auto mode on", "", ""}},
		{"the alternate screen", "shell\x1b[?1049h\x1b[2J\x1b[2;3Hmenu", []string{"", "  menu", ""}},
		{"a query, which needs an answer", "\x1b[6n\x1b[cafter", []string{"after", "", ""}},
		{"wide letters", "é ⏵⏵ ok", []string{"é ⏵⏵ ok", "", ""}},
	} {
		if got := draw([]byte(tt.output), 20, 3); !slices.Equal(got, tt.want) {
			t.Errorf("%s: %q, want %q", tt.name, got, tt.want)
		}
	}
}
