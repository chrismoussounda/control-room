package busy

import (
	"strings"
	"testing"
	"time"
)

func FuzzEveryTextIsReadToItsEnd(f *testing.F) {
	for _, text := range []string{
		"git push", "\"$(cat <<'EOF'\na\"b\nEOF\n)\" && git push", "((1<<2)) ${x", "\"`ls", "$'a\\'", "@'\nx\n'@ 2>&1", "bash <<E\n<<E\nE",
	} {
		f.Add(text, false)
		f.Add(text, true)
	}
	f.Fuzz(func(_ *testing.T, text string, powershell bool) {
		reservedForUser(text, powershell)
	})
}

// Claude Code lets a command through when its hook takes too long.
func TestLongTextsAreReadInTime(t *testing.T) {
	for _, unit := range []string{"\"$(", "$(", "((", "$((", "${", "\"`", "<<A\n", "bash <<A\n", "@'\n", "find -exec ", "eval ", "> "} {
		start := time.Now()
		reservedForUser(strings.Repeat(unit, 300), false)
		reservedForUser(strings.Repeat(unit, 300), true)
		if took := time.Since(start); took > 5*time.Second {
			t.Errorf("300 times %q took %v", unit, took)
		}
	}
}
