package box

import (
	"crypto/rand"
	"os/exec"
	"strings"
	"testing"

	"github.com/chrismoussounda/control-room/internal/load"
)

const megabyte = 1 << 20

func boxed(t *testing.T, memory uint64, args ...string) (output string, over bool, err error) {
	t.Helper()
	command := exec.CommandContext(t.Context(), args[0], args[1:]...)
	told, err := Wrap(t.Context(), command, rand.Text(), Limits{Memory: memory, Spare: 500 * megabyte, Room: load.Memory})
	if err != nil {
		t.Skipf("no systemd of the user here: %v", err)
	}
	words, err := command.CombinedOutput()
	return string(words), told(), err
}

func TestAJobInABoxRunsAsItWasAsked(t *testing.T) {
	output, over, err := boxed(t, 50*megabyte, "sh", "-c", `echo "$1|$2"; exit 7`, "sh", "$HOME ${HOME} $$ %h", "")
	if output != "$HOME ${HOME} $$ %h|\n" || over || err == nil || err.Error() != "exit status 7" {
		t.Errorf("%q, over %t, %v", output, over, err)
	}
}

func TestAJobPastItsMemoryIsKilled(t *testing.T) {
	// tail keeps the whole of a line that never ends.
	output, over, err := boxed(t, 30*megabyte, "sh", "-c", "head -c 200000000 /dev/zero | tail; echo survived")
	if !over || err == nil || strings.Contains(output, "survived") {
		t.Errorf("%q, over %t, %v", output, over, err)
	}
}
