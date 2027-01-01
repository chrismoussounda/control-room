package aside

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/chrismoussounda/control-room/internal/session"
	"github.com/chrismoussounda/control-room/internal/terminal"
)

func newBook(run func(ctx context.Context, prompt string) (string, error)) *Book {
	return &Book{
		Source: func(_ context.Context, id string) (session.Resumable, error) {
			if id != "s1" {
				return session.Resumable{}, session.ErrNotOpen
			}
			return session.Resumable{Profile: "main", Dir: "work"}, nil
		},
		Spec: func(req terminal.Request) (terminal.Spec, error) {
			return terminal.Spec{Command: req.Profile, Dir: req.Cwd}, nil
		},
		Run: func(ctx context.Context, _ terminal.Spec, _, prompt string) (string, error) { return run(ctx, prompt) },
	}
}

func settled(t *testing.T, b *Book) Exchange {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if all := b.All("s1"); len(all) > 0 && all[len(all)-1].State != Answering {
			return all[len(all)-1]
		}
	}
	t.Fatal("no answer")
	return Exchange{}
}

func TestASideQuestionKnowsTheOnesBefore(t *testing.T) {
	var prompts []string
	b := newBook(func(_ context.Context, prompt string) (string, error) {
		prompts = append(prompts, prompt)
		return "blue", nil
	})
	if got := b.All("s1"); got == nil || len(got) != 0 {
		t.Errorf("before any: %v", got)
	}
	for _, question := range []string{"Which colour?", "Why?"} {
		if _, err := b.Ask(t.Context(), "s1", question); err != nil {
			t.Fatal(err)
		}
		if got := settled(t, b); got.State != Done || got.Answer != "blue" {
			t.Errorf("got %+v", got)
		}
	}
	if all := b.All("s1"); len(all) != 2 || all[0].Question != "Which colour?" || all[0].ID == all[1].ID {
		t.Errorf("kept %+v", all)
	}
	if !strings.Contains(prompts[1], "Which colour?") || !strings.Contains(prompts[1], "blue") || !strings.HasSuffix(prompts[1], "Why?") {
		t.Errorf("asked %q", prompts[1])
	}
}

func TestOneSideQuestionAtATime(t *testing.T) {
	release := make(chan struct{})
	b := newBook(func(context.Context, string) (string, error) {
		<-release
		return "at last", nil
	})
	if _, err := b.Ask(t.Context(), "s1", "Long?"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Ask(t.Context(), "s1", "Another?"); !errors.Is(err, ErrStillOne) {
		t.Errorf("a second one: %v", err)
	}
	close(release)
	if got := settled(t, b); got.Answer != "at last" {
		t.Errorf("got %+v", got)
	}
	for question, want := range map[string]error{" ": ErrInvalid, strings.Repeat("x", longest+1): ErrInvalid} {
		if _, err := b.Ask(t.Context(), "s1", question); !errors.Is(err, want) {
			t.Errorf("%d letters: %v", len(question), err)
		}
	}
	if _, err := b.Ask(t.Context(), "s2", "x"); !errors.Is(err, session.ErrNotOpen) {
		t.Errorf("a closed session: %v", err)
	}
}

func TestAFailureIsTold(t *testing.T) {
	b := newBook(func(context.Context, string) (string, error) { return "", errors.New("no") })
	if _, err := b.Ask(t.Context(), "s1", "x"); err != nil {
		t.Fatal(err)
	}
	if got := settled(t, b); got.State != Failed {
		t.Errorf("got %+v", got)
	}
}

func TestNothingIsAskedWithoutTheRefusal(t *testing.T) {
	for _, refusal := range [][]string{{"no-such-program"}, {"go", "version"}} {
		if err := (Claude{Refusal: refusal}).refuses(t.Context()); err == nil {
			t.Errorf("%v was taken for a refusal", refusal)
		}
	}
}

func TestReadTakesTheResult(t *testing.T) {
	for output, want := range map[string]string{
		`{"type":"result","result":" yes "}`:                              "yes",
		`[{"type":"system"},{"type":"result","result":"yes"}]`:            "yes",
		`{"type":"result","is_error":true,"result":"Prompt is too long"}`: "",
		`{"type":"result","subtype":"error_max_turns"}`:                   "",
		`oops`: "",
	} {
		if got, err := read([]byte(output)); got != want || (err == nil) != (want != "") {
			t.Errorf("%s: %q, %v", output, got, err)
		}
	}
}
