package turns

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/chrismoussounda/control-room/internal/load"
)

func TestWaitGivesUpAndLeavesTheList(t *testing.T) {
	book, _ := testBook(t, 2000)
	ask(t, book, "walk", 0, first, first, "phone")
	job := Job{ID: "next", What: "next", Needs: []string{"phone"}, Process: second}

	var told []string
	tell := func(reason string) { told = append(told, reason) }
	if err := book.Wait(t.Context(), job, second, 0, tell); !errors.Is(err, ErrWaitedTooLong) {
		t.Errorf("past the limit: %v", err)
	}
	if len(told) != 1 || told[0] != "phone is held by: walk" {
		t.Errorf("told %q", told)
	}
	ctx, cancel := context.WithCancel(t.Context())
	if err := book.Wait(ctx, job, second, time.Hour, func(string) { cancel() }); !errors.Is(err, context.Canceled) {
		t.Errorf("stopped: %v", err)
	}
	if got := ids(t, book); got != "walk:true " {
		t.Errorf("jobs: %s", got)
	}
}

func TestWaitBearsALookThatFails(t *testing.T) {
	book, _ := testBook(t, 2000)
	measure, looks := book.Memory, 0
	book.Memory = func() (load.Room, error) {
		if looks++; looks == 1 {
			return load.Room{}, errors.New("no answer")
		}
		return measure()
	}
	if err := book.Wait(t.Context(), Job{ID: "build", Process: first}, first, time.Minute, func(string) {}); err != nil {
		t.Fatal(err)
	}
}

func TestAJobThatStopsLookingLeavesTheList(t *testing.T) {
	t.Parallel()
	book, _ := testBook(t, 2000)
	measure, looks := book.Memory, 0
	book.Memory = func() (load.Room, error) {
		if looks++; looks > 1 {
			return load.Room{}, errors.New("no answer")
		}
		return measure()
	}
	if err := book.Wait(t.Context(), Job{ID: "build", Memory: 1900 << 20, Process: first}, first, time.Minute, func(string) {}); err == nil {
		t.Fatal("it started")
	}
	if jobs, err := book.Jobs(); err != nil || len(jobs) != 0 {
		t.Fatalf("%+v, %v", jobs, err)
	}
}
