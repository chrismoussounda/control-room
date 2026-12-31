package approvals

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/chrismoussounda/control-room/internal/turns"
)

func TestACommandIsRefusedWhenItCannotBeReadWhole(t *testing.T) {
	for command, want := range map[string]error{
		"sudo apt-get install -y gcc":          nil,
		"cd /srv/app\ndocker compose stop":     nil,
		"echo « été »":                         nil,
		" \n":                                  ErrNoCommand,
		strings.Repeat("a", CommandLimit+1):    ErrLongCommand,
		"echo ok\rrm -r data":                  ErrHiddenCommand,
		"echo \x1b[8mhidden":                   ErrHiddenCommand,
		"echo \u202eturned round":              ErrHiddenCommand,
		"echo zero\u200bwidth":                 ErrHiddenCommand,
		"echo no-break\u00a0space":             ErrHiddenCommand,
		"echo " + string([]byte{0xff}) + " no": ErrHiddenCommand,
	} {
		if err := CheckCommand(command); !errors.Is(err, want) {
			t.Errorf("%.40q: %v, want %v", command, err, want)
		}
	}
}

func TestAnAdminRequestIsTiedToNoCommit(t *testing.T) {
	d := testDesk(t)
	d.Head = func(context.Context, string, string) (string, error) { return "", errors.New("not a repository") }
	request := Request{ID: "admin", Action: Admin, Command: "sudo reboot", Process: turns.Process{PID: 7}}
	if err := d.Ask(t.Context(), request); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Answer(t.Context(), "admin", Answer{Yes: true}); err != nil {
		t.Fatal(err)
	}
	if answer, err := d.Wait(t.Context(), "admin"); err != nil || !answer.Yes {
		t.Fatalf("%+v, %v", answer, err)
	}
}
