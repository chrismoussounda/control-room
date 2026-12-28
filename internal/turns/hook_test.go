package turns

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func event(t *testing.T, name, folder, command string, background bool) Event {
	t.Helper()
	got := Event{Name: name, Call: "call", Cwd: folder}
	got.Input.Command, got.Input.Background = command, background
	return got
}

func TestReadEvent(t *testing.T) {
	got, err := ReadEvent(strings.NewReader(`{"hook_event_name":"PreToolUse","tool_use_id":"toolu_1","cwd":"C:\\shop","tool_input":{"command":"npx vitest","run_in_background":true}}`))
	want := event(t, "PreToolUse", `C:\shop`, "npx vitest", true)
	want.Call = "toolu_1"
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v, %v", got, err)
	}
	if _, err := ReadEvent(strings.NewReader("{")); err == nil {
		t.Error("a broken event was read without a word")
	}
}

func TestAHeavyCommandHoldsItsPlaceUntilItEnds(t *testing.T) {
	folder := project(t, `{"commands":[{"match":"vitest","memory":1000}]}`)
	for _, end := range []string{"PostToolUse", "PostToolUseFailure"} {
		book, _ := testBook(t, 2000)
		handle := func(name, command string) string {
			message, err := book.Handle(t.Context(), event(t, name, folder, command, false), first, second, 0)
			if err != nil {
				t.Fatal(err)
			}
			return message
		}
		handle("PreToolUse", "git status")
		if got := ids(t, book); got != "" {
			t.Fatalf("a light command: %s", got)
		}
		if message := handle("PreToolUse", "npx vitest"); message != "" || ids(t, book) != "call:true " {
			t.Fatalf("%q, %s", message, ids(t, book))
		}
		if handle(end, "npx vitest"); ids(t, book) != "" {
			t.Fatalf("after %s: %s", end, ids(t, book))
		}
	}
}

func TestACommandWithoutRoomGoesInTheEnd(t *testing.T) {
	book, _ := testBook(t, 600)
	folder := project(t, `{"commands":[{"match":"vitest","memory":1000}]}`)
	message, err := book.Handle(t.Context(), event(t, "PreToolUse", folder, "npx vitest", false), first, second, 0)
	if err != nil || message != "src: npx vitest started without room after 0s: needs 1000 MB, 100 MB can be given" {
		t.Fatalf("%q, %v", message, err)
	}
	if got := ids(t, book); got != "call:true " {
		t.Errorf("the others do not count with it: %s", got)
	}
}

func TestACommandThatGoesOnKeepsItsPlaceForAWhile(t *testing.T) {
	folder := project(t, `{"commands":[{"match":"vitest","memory":1000}]}`)
	started := event(t, "PostToolUse", folder, "npx vitest", true)
	moved := event(t, "PostToolUse", folder, "npx vitest", false)
	moved.Response = json.RawMessage(`{"stdout":"","backgroundTaskId":"b1"}`)
	for _, after := range []Event{started, moved} {
		book, _ := testBook(t, 2000)
		before := after
		before.Name = "PreToolUse"
		for _, step := range []Event{before, after} {
			if _, err := book.Handle(t.Context(), step, first, second, 0); err != nil {
				t.Fatal(err)
			}
		}
		if got := ids(t, book); got != "call:true " {
			t.Fatalf("just started: %s", got)
		}
	}
	book, _ := testBook(t, 2000)
	if err := book.Start(t.Context(), Job{ID: "old", Brief: true}, first, time.Now().Add(-briefLimit)); err != nil {
		t.Fatal(err)
	}
	if got := ids(t, book); got != "" {
		t.Fatalf("long after: %s", got)
	}
}

func TestTheSameHookTwiceTakesOnePlace(t *testing.T) {
	book, _ := testBook(t, 2000)
	folder := project(t, `{"commands":[{"match":"vitest","memory":1000}]}`)
	for range 2 {
		message, err := book.Handle(t.Context(), event(t, "PreToolUse", folder, "npx vitest", false), first, second, 0)
		if err != nil || message != "" || ids(t, book) != "call:true " {
			t.Fatalf("%q, %v, %s", message, err, ids(t, book))
		}
	}
	if freed, err := book.Release(t.Context(), second); err != nil || len(freed) > 0 || ids(t, book) != "call:true " {
		t.Fatalf("turn free took it: %v, %v, %s", freed, err, ids(t, book))
	}
}

func TestARefusedCommandLeavesItsPlaceWithTheTurn(t *testing.T) {
	folder := project(t, `{"commands":[{"match":"vitest","memory":100}]}`)
	for _, end := range []string{"Stop", "UserPromptSubmit"} {
		book, _ := testBook(t, 2000)
		for _, call := range []struct {
			id, name   string
			background bool
		}{{"left", "PreToolUse", true}, {"left", "PostToolUse", true}, {"failed", "PreToolUse", true}, {"failed", "PostToolUseFailure", true}, {"refused", "PreToolUse", false}} {
			step := event(t, call.name, folder, "npx vitest", call.background)
			step.Call = call.id
			if _, err := book.Handle(t.Context(), step, first, second, 0); err != nil {
				t.Fatal(err)
			}
		}
		if got := ids(t, book); got != "left:true refused:true " {
			t.Fatal(got)
		}
		if _, err := book.Handle(t.Context(), Event{Name: end}, first, second, 0); err != nil || ids(t, book) != "left:true " {
			t.Fatalf("after %s: %v, %s", end, err, ids(t, book))
		}
	}
}

func TestACommandBiggerThanTheMachineIsCountedAllTheSame(t *testing.T) {
	book, _ := testBook(t, 2000)
	folder := project(t, `{"commands":[{"match":"vitest","memory":9000000}]}`)
	for range 2 {
		message, err := book.Handle(t.Context(), event(t, "PreToolUse", folder, "npx vitest", false), first, second, 0)
		if err != nil || !strings.Contains(message, "started all the same") || ids(t, book) != "call:true " {
			t.Fatalf("%q, %v, %s", message, err, ids(t, book))
		}
	}
}
