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

func TestAYesIsKeptForItsCommit(t *testing.T) {
	d := testDesk(t)
	for id, yes := range map[string]bool{"a": true, "b": false} {
		if _, err := d.Answer(t.Context(), id, Answer{Yes: yes, At: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	for _, tt := range []struct {
		action Action
		commit string
		branch string
		want   bool
	}{{Push, "c1", "a", true}, {Push, "c1", "", true}, {Push, "c1", "b", false}, {Push, "c2", "a", false}, {Merge, "c1", "a", false}} {
		if got, err := d.HasYes(tt.action, tt.commit, tt.branch, ""); err != nil || got != tt.want {
			t.Errorf("%s %s %s: %v, %v", tt.action, tt.commit, tt.branch, got, err)
		}
	}
	old := Request{ID: "old", Action: PullRequest, Place: Place{Commit: "c3"}}
	if err := d.keep(t.Context(), old, Answer{Yes: true, At: time.Now().Add(-givenFor)}); err != nil {
		t.Fatal(err)
	}
	if got, _ := d.HasYes(PullRequest, "c3", "", ""); got {
		t.Error("an old yes still counts")
	}
	again := Request{Action: Push, Place: Place{Branch: "a", Commit: "c1"}}
	if err := d.keep(t.Context(), again, Answer{}); err != nil {
		t.Fatal(err)
	}
	if got, _ := d.HasYes(Push, "c1", "a", ""); got {
		t.Error("a no leaves the yes before it")
	}
}

func TestAYesToAMergeGivenWithoutThePasskeyNoLongerCounts(t *testing.T) {
	d := testDesk(t)
	if err := d.keep(t.Context(), Request{Action: Merge, Place: Place{Commit: "c1"}}, Answer{Yes: true, At: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if got, err := d.HasYes(Merge, "c1", "", ""); err != nil || got {
		t.Errorf("%v, %v", got, err)
	}
}

func TestAYesIsKeptForItsBase(t *testing.T) {
	d := testDesk(t)
	say := func(base string, yes bool) {
		t.Helper()
		if err := d.keep(t.Context(), Request{Action: Merge, Place: Place{Branch: "a", Commit: "c1", Base: base}}, Answer{Yes: yes, Passkey: yes, At: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	has := func(base string, want bool) {
		t.Helper()
		if got, err := d.HasYes(Merge, "c1", "", base); err != nil || got != want {
			t.Errorf("%s: %v, %v", base, got, err)
		}
	}
	say("origin/main", true)
	has("main", true)
	has("develop", false)
	say("develop", true)
	has("main", true)
	has("develop", true)
	say("develop", false)
	has("main", false)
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
