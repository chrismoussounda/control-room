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
		"echo filler\u3164":                    ErrHiddenCommand,
		"echo selector\ufe0f":                  ErrHiddenCommand,
		"echo joiner\u034f":                    ErrHiddenCommand,
		"echo blank\u2800":                     ErrHiddenCommand,
		"echo " + string([]byte{0xff}) + " no": ErrHiddenCommand,
	} {
		if err := CheckCommand(command); !errors.Is(err, want) {
			t.Errorf("%.40q: %v, want %v", command, err, want)
		}
	}
}

func TestATitleOrAFolderThatHidesIsRefused(t *testing.T) {
	for text, want := range map[string]error{"/srv/été": nil, "C:/work/my shop": nil, "/srv/a\nb": ErrHiddenText, "/srv/\u202eb": ErrHiddenText} {
		if err := CheckShown(text); !errors.Is(err, want) {
			t.Errorf("%q: %v, want %v", text, err, want)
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

func TestAnActionAndAMergeNeedThePasskeyForWhatWasShown(t *testing.T) {
	d := testDesk(t)
	d.Head = func(context.Context, string, string) (string, error) { return "c1", nil }
	for _, request := range []Request{
		{ID: "act", Action: Act, Title: "Reload the proxy", Command: "systemctl reload caddy", Process: turns.Process{PID: 7}},
		{ID: "merge", Action: Merge, Place: Place{Commit: "c1", Branch: "feat/a"}, Process: turns.Process{PID: 7}},
	} {
		if err := d.Ask(t.Context(), request); err != nil {
			t.Fatal(err)
		}
		seal := request.Seal()
		for _, step := range []struct {
			answer Answer
			want   error
		}{
			{Answer{Yes: true}, ErrPasskey},
			{Answer{Yes: true, Seal: seal}, ErrPasskey},
			{Answer{Yes: true, Passkey: true, Seal: "other"}, ErrChanged},
			{Answer{Yes: true, Passkey: true}, ErrChanged},
			{Answer{Yes: true, Passkey: true, Seal: seal}, nil},
			{Answer{Yes: true, Passkey: true, Seal: seal}, ErrAnswered},
		} {
			if _, err := d.Answer(t.Context(), request.ID, step.answer); !errors.Is(err, step.want) {
				t.Errorf("%s, %+v: %v", request.ID, step.answer, err)
			}
		}
	}
}

func TestANoNeedsNoPasskey(t *testing.T) {
	d := testDesk(t)
	if err := d.Ask(t.Context(), Request{ID: "act", Action: Act, Command: "x", Process: turns.Process{PID: 7}}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Answer(t.Context(), "act", Answer{}); err != nil {
		t.Fatal(err)
	}
}

func TestTheSealChangesWithWhatIsShown(t *testing.T) {
	request := Request{ID: "a", Action: Act, Title: "t", Body: "b", Command: "c", Place: Place{Folder: "/srv"}}
	seal := request.Seal()
	for name, change := range map[string]func(*Request){
		"id": func(r *Request) { r.ID = "b" }, "action": func(r *Request) { r.Action = Admin }, "title": func(r *Request) { r.Title = "u" },
		"body": func(r *Request) { r.Body = "c" }, "command": func(r *Request) { r.Command = "d" }, "folder": func(r *Request) { r.Folder = "/" },
		"commit": func(r *Request) { r.Commit = "1" }, "checks": func(r *Request) { r.Checks = "ok" },
	} {
		other := request
		if change(&other); other.Seal() == seal {
			t.Errorf("%s does not count", name)
		}
	}
	other := request
	other.Answer = &Answer{Yes: true}
	if other.Seal() != seal {
		t.Error("the answer counts")
	}
}
