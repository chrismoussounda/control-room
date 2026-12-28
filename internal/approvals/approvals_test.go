package approvals

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/chrismoussounda/control-room/internal/agent"
	"github.com/chrismoussounda/control-room/internal/turns"
)

type desk struct {
	*Book
	head string
	dead map[int]bool
}

func testDesk(t *testing.T) *desk {
	t.Helper()
	d := &desk{Book: Beside(filepath.Join(t.TempDir(), "agent.json")), head: "c1", dead: map[int]bool{}}
	d.Alive = func(pid int, _ string) bool { return !d.dead[pid] }
	d.Head = func(context.Context, string, string) (string, error) { return d.head, nil }
	for pid, id := range []string{"a", "b"} {
		request := Request{ID: id, Action: Push, Place: Place{Branch: id, Commit: "c1"}, Process: turns.Process{PID: pid}}
		if err := d.Ask(t.Context(), request); err != nil {
			t.Fatal(err)
		}
	}
	return d
}

func waiting(t *testing.T, d *desk) string {
	t.Helper()
	requests, err := d.Waiting()
	if err != nil {
		t.Fatal(err)
	}
	ids := ""
	for _, request := range requests {
		ids += request.ID
	}
	return ids
}

func TestAnAnswerReachesTheOneWhoWaits(t *testing.T) {
	d := testDesk(t)
	for id, yes := range map[string]bool{"a": true, "b": false} {
		if _, err := d.Answer(t.Context(), id, Answer{Yes: yes, Word: "word " + id}); err != nil {
			t.Fatal(err)
		}
		if _, err := d.Answer(t.Context(), id, Answer{Yes: !yes}); !errors.Is(err, ErrAnswered) {
			t.Fatalf("a second answer: %v", err)
		}
		answer, err := d.Wait(t.Context(), id)
		if err != nil || answer.Yes != yes || answer.Word != "word "+id {
			t.Fatalf("%s: %+v, %v", id, answer, err)
		}
		if _, err := d.Find(id); !errors.Is(err, ErrGone) {
			t.Fatalf("%s stays after its answer: %v", id, err)
		}
	}
}

func TestAYesIsOnlyForTheCommitThatWasShown(t *testing.T) {
	d := testDesk(t)
	if _, err := d.Answer(t.Context(), "a", Answer{Yes: true}); err != nil {
		t.Fatal(err)
	}
	d.head = "c2"
	if _, err := d.Wait(t.Context(), "a"); !errors.Is(err, ErrMoved) {
		t.Fatalf("a yes was given for another commit: %v", err)
	}
	if _, err := d.Answer(t.Context(), "b", Answer{Yes: true}); !errors.Is(err, ErrMoved) {
		t.Fatalf("a yes was taken for another commit: %v", err)
	}
	if _, err := d.Answer(t.Context(), "b", Answer{}); err != nil {
		t.Fatalf("a no was refused: %v", err)
	}
}

func TestARequestEndsWithTheOneWhoWaits(t *testing.T) {
	d := testDesk(t)
	d.dead[0] = true
	if got := waiting(t, d); got != "b" {
		t.Fatalf("waiting: %q", got)
	}
	if _, err := d.Answer(t.Context(), "a", Answer{Yes: true}); !errors.Is(err, ErrGone) {
		t.Fatalf("answered a request nobody waits for: %v", err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, err := d.Wait(ctx, "b"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	if got := waiting(t, d); got != "" {
		t.Fatalf("still waiting: %q", got)
	}
}

func TestARequestThatCouldNotBeAnsweredStillWaits(t *testing.T) {
	d := testDesk(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	release, err := agent.Lock(d.file.Path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = d.Answer(ctx, "a", Answer{Yes: true})
	release()
	if err == nil || errors.Is(err, ErrGone) {
		t.Fatalf("answered while the list was held: %v", err)
	}
	if got := waiting(t, d); got != "ab" {
		t.Fatalf("waiting: %q", got)
	}
}
