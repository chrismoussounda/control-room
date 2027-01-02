package takeover

import (
	"context"
	"errors"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/chrismoussounda/control-room/internal/session"
	"github.com/chrismoussounda/control-room/internal/terminal"
)

type launcher struct {
	asked *terminal.Request
	err   error
}

func (l launcher) Spec(req terminal.Request) (terminal.Spec, error) {
	*l.asked = req
	spec := terminal.Spec{Title: "resumed", Command: "sh"}
	if runtime.GOOS == "windows" {
		spec.Command, spec.Args = "cmd.exe", []string{"/d", "/q"}
	}
	return spec, l.err
}

type missingProgram struct{}

func (missingProgram) Spec(terminal.Request) (terminal.Spec, error) {
	return terminal.Spec{Command: "no-such-program-regie"}, nil
}

type fixture struct {
	*Service
	asked   terminal.Request
	ended   []int
	endedAt time.Time
	listed  []string
}

func newFixture(t *testing.T, original session.Original, refusal error) *fixture {
	t.Helper()
	f := &fixture{}
	f.Service = &Service{
		Find: func(context.Context, string) (session.Original, error) { return original, nil },
		End: func(_ context.Context, pid int, _ string) error {
			f.ended = append(f.ended, pid)
			time.Sleep(20 * time.Millisecond)
			f.endedAt = time.Now()
			return nil
		},
		Launcher:  launcher{&f.asked, refusal},
		Terminals: terminal.NewManager(),
		ListedIn:  func(context.Context, string) ([]string, error) { return f.listed, nil },
	}
	t.Cleanup(f.Terminals.CloseAll)
	return f
}

func original(status session.Status) session.Original {
	return session.Original{ID: "abc", Profile: "claude-1", PID: 7, ProcStart: "9", Status: status, ResumeDir: "/work"}
}

func TestTakeEndsTheOriginalAndResumesIt(t *testing.T) {
	for _, tt := range []struct {
		status    session.Status
		confirmed bool
		prompt    string
	}{{session.StatusIdle, false, ""}, {session.StatusWaiting, true, askAgain}, {session.StatusBusy, true, goOn}, {session.StatusShell, true, goOn}} {
		f := newFixture(t, original(tt.status), nil)
		info, moved, err := f.Take(t.Context(), "abc", Request{Confirmed: tt.confirmed, Cols: 90, Rows: 20})
		if err != nil || !moved {
			t.Fatalf("%s: moved %t, %v", tt.status, moved, err)
		}
		if info.StartedAt.Before(f.endedAt) {
			t.Errorf("%s: the terminal counts from before the original ended", tt.status)
		}
		want := terminal.Request{Kind: terminal.KindClaude, Profile: "claude-1", Cwd: "/work", Resume: "abc", Prompt: tt.prompt, Cols: 90, Rows: 20}
		if f.asked != want || !slices.Equal(f.ended, []int{7}) {
			t.Errorf("%s: asked %+v, ended %v", tt.status, f.asked, f.ended)
		}
		if _, err := f.Terminals.Get(info.ID); err != nil {
			t.Errorf("%s: %v", tt.status, err)
		}
	}
}

func TestASessionAtWorkIsLeftAloneUntilConfirmed(t *testing.T) {
	for _, status := range []session.Status{session.StatusBusy, session.StatusShell, session.StatusWaiting} {
		f := newFixture(t, original(status), nil)
		if _, _, err := f.Take(t.Context(), "abc", Request{}); !errors.Is(err, ErrAtWork) || f.ended != nil {
			t.Errorf("%s: %v, ended %v", status, err, f.ended)
		}
	}
}

func TestASessionThatCannotBeResumedIsNotEnded(t *testing.T) {
	f := newFixture(t, original(session.StatusIdle), terminal.ErrInvalidRequest)
	if _, _, err := f.Take(t.Context(), "abc", Request{}); !errors.Is(err, terminal.ErrInvalidRequest) || f.ended != nil {
		t.Errorf("%v, ended %v", err, f.ended)
	}
}

func TestASessionIsNotEndedWhenClaudeIsNotFound(t *testing.T) {
	f := newFixture(t, original(session.StatusIdle), nil)
	f.Launcher = missingProgram{}
	if _, _, err := f.Take(t.Context(), "abc", Request{}); err == nil || f.ended != nil {
		t.Errorf("%v, ended %v", err, f.ended)
	}
}

func TestNoTerminalIsStartedWhenTheOriginalDoesNotEnd(t *testing.T) {
	f := newFixture(t, original(session.StatusIdle), nil)
	f.End = func(context.Context, int, string) error { return session.ErrStillRunning }
	if _, _, err := f.Take(t.Context(), "abc", Request{}); !errors.Is(err, session.ErrStillRunning) || len(f.Terminals.List()) != 0 {
		t.Errorf("%v, terminals %v", err, f.Terminals.List())
	}
}

func TestASessionInATerminalStaysThere(t *testing.T) {
	f := newFixture(t, session.Original{}, nil)
	spec, _ := f.Launcher.Spec(terminal.Request{})
	held, err := f.Terminals.Start(spec)
	if err != nil {
		t.Fatal(err)
	}
	in := original(session.StatusBusy)
	in.TerminalID = held.Info().ID
	f.Find = func(context.Context, string) (session.Original, error) { return in, nil }
	info, moved, err := f.Take(t.Context(), "abc", Request{})
	if err != nil || moved || info.ID != in.TerminalID || f.ended != nil {
		t.Errorf("got %+v, moved %t, %v, ended %v", info, moved, err, f.ended)
	}
}
