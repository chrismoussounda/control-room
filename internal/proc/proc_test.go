package proc

import "testing"

const rest = " 4194304 98 0 0 0 0 0 0 0 20 0 1 0 5609033 3354624 396 18446744073709551615"

func TestParse(t *testing.T) {
	tests := []struct {
		name, text string
		want       Stat
		ended      bool
	}{
		{"running", "498 (cat) R 339 339 339 34816 339" + rest, Stat{"cat", 'R', 339, 5609033}, false},
		{"odd name", "498 (a) R 1 (b c) S 12 339 339 34816 339" + rest, Stat{"a) R 1 (b c", 'S', 12, 5609033}, false},
		{"ended", "498 (cat) Z 339 339 339 34816 339" + rest, Stat{"cat", 'Z', 339, 5609033}, true},
	}
	for _, tt := range tests {
		got, err := parse(tt.text)
		if err != nil || got != tt.want || got.Ended() != tt.ended {
			t.Errorf("%s: %+v, %v", tt.name, got, err)
		}
	}
}

func TestParseRefusesWhatIsNotAState(t *testing.T) {
	for _, text := range []string{"", "498 cat R 1", ")(", "498 (cat) R 339 339", "498 (cat) R x 339 339 34816 339" + rest} {
		if got, err := parse(text); err == nil {
			t.Errorf("%q gives %+v", text, got)
		}
	}
}
