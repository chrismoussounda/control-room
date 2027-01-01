package commands

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/chrismoussounda/control-room/internal/session"
	"github.com/chrismoussounda/control-room/internal/terminal"
)

func TestCommandsAreAskedOncePerFolder(t *testing.T) {
	asked := 0
	output := `{"type":"system","subtype":"init"}
{"type":"control_response","response":{"response":{"commands":[{"name":"compact","description":"Free  up\ncontext","argumentHint":"[what to keep]"},{"name":"__inner"},{"name":"long","description":"` + strings.Repeat("é", 300) + `"}]}}}
`
	book := &Book{
		Sessions: func(context.Context) ([]session.Session, error) {
			return []session.Session{{ID: "a", Profile: "claude", Cwd: "x"}, {ID: "b", Profile: "claude", Cwd: "x"}, {ID: "c", Profile: "claude", Cwd: "y"}}, nil
		},
		Spec: func(req terminal.Request) (terminal.Spec, error) { return terminal.Spec{Dir: req.Cwd}, nil },
		Ask: func(context.Context, terminal.Spec) (io.Reader, error) {
			asked++
			return strings.NewReader(output), nil
		},
	}
	for _, c := range []struct {
		id    string
		asked int
	}{{"a", 1}, {"b", 1}, {"c", 2}} {
		list, err := book.Of(t.Context(), c.id)
		if err != nil || asked != c.asked || len(list) != 2 {
			t.Fatalf("%s: %v, asked %d, %+v", c.id, err, asked, list)
		}
		if want := (Command{"compact", "Free up context", "[what to keep]"}); list[0] != want {
			t.Errorf("got %+v", list[0])
		}
		if letters := []rune(list[1].Description); len(letters) != longest {
			t.Errorf("%d letters", len(letters))
		}
	}
	if _, err := book.Of(t.Context(), "gone"); !errors.Is(err, session.ErrNotOpen) {
		t.Errorf("a closed session: %v", err)
	}
	output = "not json\n"
	book.held = nil
	if _, err := book.Of(t.Context(), "a"); err == nil {
		t.Error("no list, yet no error")
	}
}
