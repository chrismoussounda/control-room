package questions

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chrismoussounda/control-room/internal/turns"
)

const asked = `{"hook_event_name":"PermissionRequest","tool_name":"AskUserQuestion","session_id":"s1","tool_input":{"kept":1,
"questions":[{"question":"Colour?","options":[{"label":"Red"}]},{"question":"Sizes?","multiSelect":true,"options":[{"label":"S"},{"label":"M"}]}]}}`

func newBook(t *testing.T) *Book {
	t.Helper()
	book := Beside(filepath.Join(t.TempDir(), "agent.json"))
	book.Alive = func(pid int, _ string) bool { return pid == 1 }
	book.Since = func(context.Context, string) (time.Time, error) { return time.Unix(1, 0), nil }
	return book
}

func waiting(t *testing.T, book *Book) Request {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if request, err := book.Of("s1"); err == nil {
			return request
		}
	}
	t.Fatal("the question never came")
	return Request{}
}

func TestQuestionsAreAnsweredThroughTheHook(t *testing.T) {
	book := newBook(t)
	var output bytes.Buffer
	ended := make(chan error, 1)
	go func() {
		ended <- book.Hook(t.Context(), strings.NewReader(asked), &output, "q1", turns.Process{PID: 1})
	}()
	request := waiting(t, book)
	if len(request.Questions) != 2 || !request.Questions[1].MultiSelect || request.ID != "q1" {
		t.Fatalf("got %+v", request)
	}
	full := map[string]string{"Colour?": "Green, rather", "Sizes?": "S, M"}
	for name, c := range map[string]struct {
		session, id string
		answers     map[string]string
		want        error
	}{
		"another session": {"s2", "q1", full, ErrGone},
		"another request": {"s1", "q0", full, ErrGone},
		"one missing":     {"s1", "q1", map[string]string{"Colour?": "Red"}, ErrInvalid},
		"one unknown":     {"s1", "q1", map[string]string{"Colour?": "Red", "Shape?": "Round"}, ErrInvalid},
		"one blank":       {"s1", "q1", map[string]string{"Colour?": "Red", "Sizes?": " "}, ErrInvalid},
	} {
		if err := book.Answer(t.Context(), c.session, c.id, c.answers); !errors.Is(err, c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := book.Answer(t.Context(), "s1", "q1", full); err != nil {
		t.Fatal(err)
	}
	if err := <-ended; err != nil {
		t.Fatal(err)
	}
	var said struct {
		HookSpecificOutput struct {
			HookEventName string
			Decision      struct {
				Behavior     string
				UpdatedInput struct {
					Kept      int
					Questions []Question
					Answers   map[string]string
				}
			}
		}
	}
	if err := json.Unmarshal(output.Bytes(), &said); err != nil {
		t.Fatal(err)
	}
	decision := said.HookSpecificOutput.Decision
	if said.HookSpecificOutput.HookEventName != hookEvent || decision.Behavior != "allow" || decision.UpdatedInput.Kept != 1 ||
		len(decision.UpdatedInput.Questions) != 2 || decision.UpdatedInput.Answers["Sizes?"] != "S, M" {
		t.Errorf("said %s", output.String())
	}
	if _, err := book.Of("s1"); !errors.Is(err, ErrGone) {
		t.Errorf("still there: %v", err)
	}
}

func TestASessionCannotAnswerItself(t *testing.T) {
	book := newBook(t)
	ctx, cancel := context.WithCancel(t.Context())
	var output bytes.Buffer
	ended := make(chan error, 1)
	forged := strings.Replace(asked, `"kept":1`, `"id":"mine","session":"s2","process":{"pid":2},"answers":{"Colour?":"Red","Sizes?":"S"}`, 1)
	go func() { ended <- book.Hook(ctx, strings.NewReader(forged), &output, "q1", turns.Process{PID: 1}) }()
	if request := waiting(t, book); request.ID != "q1" || request.Answers != nil {
		t.Errorf("got %+v", request)
	}
	time.Sleep(2 * lookEvery)
	cancel()
	if err := <-ended; err != nil || output.Len() != 0 {
		t.Errorf("ended: %v, said %q", err, output.String())
	}
}

func TestOneMissedLookDoesNotEndTheHook(t *testing.T) {
	book := newBook(t)
	var looks atomic.Int64
	book.Since = func(context.Context, string) (time.Time, error) {
		if looks.Add(1)%3 == 0 {
			return time.Time{}, nil
		}
		return time.Unix(5, 0), nil
	}
	var output bytes.Buffer
	ended := make(chan error, 1)
	go func() {
		ended <- book.Hook(t.Context(), strings.NewReader(asked), &output, "q1", turns.Process{PID: 1})
	}()
	waiting(t, book)
	time.Sleep(8 * lookEvery)
	if err := book.Answer(t.Context(), "s1", "q1", map[string]string{"Colour?": "Red", "Sizes?": "S"}); err != nil {
		t.Fatal(err)
	}
	if err := <-ended; err != nil || output.Len() == 0 {
		t.Errorf("ended: %v, said %q", err, output.String())
	}
}

func TestAQuestionGoesWithItsHook(t *testing.T) {
	book := newBook(t)
	ctx, cancel := context.WithCancel(t.Context())
	var output bytes.Buffer
	ended := make(chan error, 1)
	go func() { ended <- book.Hook(ctx, strings.NewReader(asked), &output, "q1", turns.Process{PID: 1}) }()
	waiting(t, book)
	later := &Book{file: book.file, Alive: func(int, string) bool { return false }}
	if _, err := later.Of("s1"); !errors.Is(err, ErrGone) {
		t.Errorf("its process is gone: %v", err)
	}
	cancel()
	if err := <-ended; err != nil || output.Len() != 0 {
		t.Errorf("ended: %v, said %q", err, output.String())
	}
}

func TestTheHookEndsWhenTheTerminalAnswers(t *testing.T) {
	book := newBook(t)
	var since atomic.Int64
	since.Store(5)
	book.Since = func(context.Context, string) (time.Time, error) {
		if s := since.Load(); s != 0 {
			return time.Unix(s, 0), nil
		}
		return time.Time{}, nil
	}
	for name, next := range map[string]int64{"at work": 0, "another question": 6} {
		since.Store(5)
		var output bytes.Buffer
		ended := make(chan error, 1)
		go func() {
			ended <- book.Hook(t.Context(), strings.NewReader(asked), &output, "q1", turns.Process{PID: 1})
		}()
		waiting(t, book)
		time.Sleep(2 * lookEvery)
		since.Store(next)
		select {
		case err := <-ended:
			if err != nil || output.Len() != 0 {
				t.Errorf("%s: %v, said %q", name, err, output.String())
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("%s: the hook goes on", name)
		}
	}
}

func TestOtherEventsAreLeftAlone(t *testing.T) {
	for _, input := range []string{strings.Replace(asked, "AskUserQuestion", "Bash", 1), strings.Replace(asked, "PermissionRequest", "PreToolUse", 1)} {
		var output bytes.Buffer
		if err := newBook(t).Hook(t.Context(), strings.NewReader(input), &output, "q1", turns.Process{PID: 1}); err != nil || output.Len() != 0 {
			t.Errorf("%v, said %q", err, output.String())
		}
	}
}
