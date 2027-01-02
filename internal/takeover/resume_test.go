package takeover

import (
	"context"
	"errors"
	"testing"

	"github.com/chrismoussounda/control-room/internal/session"
	"github.com/chrismoussounda/control-room/internal/terminal"
)

func TestResumeOpensAPastConversationOnce(t *testing.T) {
	f := newFixture(t, session.Original{}, nil)
	f.Past = func(_ context.Context, folder, id string) (session.Past, error) {
		return session.Past{ID: id, Dir: folder + "/web", Profiles: []string{"claude-1", "claude-2"}}, nil
	}
	if _, _, err := f.Resume(t.Context(), "/work", "abc", ResumeRequest{Profile: "claude-3"}); !errors.Is(err, terminal.ErrInvalidRequest) {
		t.Fatalf("a profile without the conversation: %v", err)
	}
	first, started, err := f.Resume(t.Context(), "/work", "abc", ResumeRequest{Profile: "claude-2", Cols: 90, Rows: 20})
	if err != nil || !started {
		t.Fatalf("started %t, %v", started, err)
	}
	want := terminal.Request{Kind: terminal.KindClaude, Profile: "claude-2", Cwd: "/work/web", Resume: "abc", Cols: 90, Rows: 20}
	if f.asked != want || len(f.ended) != 0 {
		t.Errorf("asked %+v, ended %v", f.asked, f.ended)
	}
	if again, started, err := f.Resume(t.Context(), "/work", "abc", ResumeRequest{Profile: "claude-2"}); err != nil || started || again.ID != first.ID {
		t.Errorf("a second press: %+v, started %t, %v", again, started, err)
	}
}

func TestResumeOnlyToHandOver(t *testing.T) {
	f := newFixture(t, session.Original{}, nil)
	f.Past = func(_ context.Context, folder, id string) (session.Past, error) {
		return session.Past{ID: id, Dir: folder, Profiles: []string{"claude-1"}}, nil
	}
	if _, _, err := f.Resume(t.Context(), "/work", "abc", ResumeRequest{Profile: "claude-1", HandOver: true}); err != nil {
		t.Fatal(err)
	}
	if f.asked.Resume != "abc" || f.asked.Prompt != handOver {
		t.Errorf("asked %+v", f.asked)
	}
}

func TestResumeLeavesAnOpenSessionAlone(t *testing.T) {
	f := newFixture(t, session.Original{}, nil)
	f.Past = func(context.Context, string, string) (session.Past, error) {
		return session.Past{}, session.ErrStillOpen
	}
	if _, _, err := f.Resume(t.Context(), "/work", "abc", ResumeRequest{Profile: "claude-1"}); !errors.Is(err, session.ErrStillOpen) {
		t.Errorf("got %v", err)
	}
	if len(f.Terminals.List()) != 0 {
		t.Error("a terminal was opened")
	}
}

func TestResumeFollowsATerminalThatWentOnToAnotherSession(t *testing.T) {
	f := newFixture(t, session.Original{}, nil)
	f.Past = func(_ context.Context, folder, id string) (session.Past, error) {
		return session.Past{ID: id, Dir: folder, Profiles: []string{"claude-1"}}, nil
	}
	req := ResumeRequest{Profile: "claude-1"}
	first, _, err := f.Resume(t.Context(), "/work", "abc", req)
	if err != nil {
		t.Fatal(err)
	}
	f.listed = []string{"abc"}
	if again, started, err := f.Resume(t.Context(), "/work", "abc", req); err != nil || started || again.ID != first.ID {
		t.Errorf("still there: %+v, started %t, %v", again, started, err)
	}
	f.listed = []string{"next"}
	if again, started, err := f.Resume(t.Context(), "/work", "abc", req); err != nil || started || again.ID != first.ID {
		t.Errorf("just started: %+v, started %t, %v", again, started, err)
	}
	f.Settling = -1
	if second, started, err := f.Resume(t.Context(), "/work", "abc", req); err != nil || !started || second.ID == first.ID {
		t.Errorf("gone on to another: %+v, started %t, %v", second, started, err)
	}
}

func TestResumeKeepsToTheTerminalOfASessionJustTaken(t *testing.T) {
	f := newFixture(t, original(session.StatusIdle), nil)
	f.Past = func(context.Context, string, string) (session.Past, error) {
		return session.Past{ID: "abc", Dir: "/work", Profiles: []string{"claude-1"}}, nil
	}
	taken, _, err := f.Take(t.Context(), "abc", Request{})
	if err != nil {
		t.Fatal(err)
	}
	if info, started, err := f.Resume(t.Context(), "/work", "abc", ResumeRequest{Profile: "claude-1"}); err != nil || started || info.ID != taken.ID {
		t.Errorf("got %+v, started %t, %v", info, started, err)
	}
}
