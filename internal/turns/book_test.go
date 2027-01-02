package turns

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/chrismoussounda/control-room/internal/load"
)

var (
	first  = Process{PID: 1, Start: "a"}
	second = Process{PID: 2, Start: "b"}
)

func testBook(t *testing.T, freeMegabytes uint64) (*Book, map[Process]bool) {
	t.Helper()
	dead := map[Process]bool{}
	book := Beside(filepath.Join(t.TempDir(), "regie", "agent.json"))
	book.Alive = func(pid int, start string) bool { return !dead[Process{pid, start}] }
	book.Memory = func() (load.Room, error) {
		return load.Room{Free: freeMegabytes * megabyte, Total: 16000 * megabyte}, nil
	}
	book.Disk = func() (load.Room, error) { return load.Room{Free: 9000 * megabyte, Total: 99000 * megabyte}, nil }
	return book, dead
}

func ask(t *testing.T, book *Book, id string, megabytes uint64, by, holder Process, needs ...string) string {
	t.Helper()
	job := Job{ID: id, What: id, Memory: megabytes * megabyte, Needs: needs, Process: by}
	reason, err := book.Take(t.Context(), job, holder, now)
	if err != nil {
		t.Fatal(err)
	}
	return reason
}

func ids(t *testing.T, book *Book) string {
	t.Helper()
	jobs, err := book.Jobs()
	if err != nil {
		t.Fatal(err)
	}
	list := ""
	for _, job := range jobs {
		list += fmt.Sprintf("%s:%t ", job.ID, job.StartedAt != nil)
	}
	return list
}

func TestAJobWaitsUntilTheOneBeforeIsDropped(t *testing.T) {
	book, _ := testBook(t, 2000)
	if reason := ask(t, book, "build", 1000, first, first); reason != "" {
		t.Fatalf("the first job waits: %s", reason)
	}
	for range 2 {
		if reason := ask(t, book, "tests", 1000, second, second); reason == "" {
			t.Fatal("the second job started without room")
		}
	}
	if got := ids(t, book); got != "build:true tests:false " {
		t.Fatalf("jobs: %s", got)
	}
	if err := book.Drop(t.Context(), "build"); err != nil {
		t.Fatal(err)
	}
	if reason := ask(t, book, "tests", 1000, second, second); reason != "" {
		t.Fatalf("still waits: %s", reason)
	}
}

func TestWhatADeadProcessHeldIsFree(t *testing.T) {
	book, dead := testBook(t, 2000)
	ask(t, book, "walk", 0, first, first, "phone")
	dead[first] = true
	if reason := ask(t, book, "next", 0, second, second, "phone"); reason != "" {
		t.Fatalf("waits for a dead process: %s", reason)
	}
}

func TestAStartedJobLivesWithItsHolderAndIsReleasedByIt(t *testing.T) {
	book, dead := testBook(t, 2000)
	session := Process{PID: 9, Start: "s"}
	ask(t, book, "walk", 0, first, session, "phone", "port")
	dead[first] = true
	if got := ids(t, book); got != "walk:true " {
		t.Fatalf("after the process that asked: %s", got)
	}
	for _, step := range []struct {
		by    Process
		needs []string
		freed string
		left  string
	}{
		{second, nil, "[]", "walk:true "},
		{session, []string{"phone"}, "[phone]", "walk:true "},
		{session, nil, "[port]", ""},
	} {
		freed, err := book.Release(t.Context(), step.by, step.needs...)
		if got := ids(t, book); err != nil || fmt.Sprint(freed) != step.freed || got != step.left {
			t.Fatalf("%+v: freed %v, left %q, %v", step, freed, got, err)
		}
	}
}

func TestABrokenFileIsStartedAgain(t *testing.T) {
	book, _ := testBook(t, 2000)
	ask(t, book, "old", 0, first, first)
	for _, content := range []string{"[{", "{}", `[{"askedAt":"soon"}]`} {
		if err := os.WriteFile(book.file.Path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := book.Jobs(); err == nil {
			t.Errorf("%s was read without a word", content)
		}
		if reason := ask(t, book, "new", 1000, first, first); reason != "" {
			t.Fatalf("after %s, waits: %s", content, reason)
		}
	}
}

func TestOneOfManyGetsWhatCannotBeShared(t *testing.T) {
	book, _ := testBook(t, 2000)
	started := make(chan string, 8)
	var all sync.WaitGroup
	for i := range cap(started) {
		all.Go(func() {
			process := Process{PID: 100 + i, Start: "x"}
			job := Job{ID: fmt.Sprint(i), Needs: []string{"phone"}, Process: process}
			reason, err := book.Take(t.Context(), job, process, now)
			if err != nil {
				t.Error(err)
			} else if reason == "" {
				started <- job.ID
			}
		})
	}
	all.Wait()
	if len(started) != 1 {
		t.Fatalf("%d jobs hold the phone", len(started))
	}
}

func TestTheListIsReadWhileItChanges(t *testing.T) {
	book, _ := testBook(t, 600)
	ask(t, book, "build", 100, first, first)
	stop := make(chan struct{})
	var writer sync.WaitGroup
	writer.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
				if err := book.Drop(t.Context(), "none"); err != nil {
					t.Error(err)
					return
				}
			}
		}
	})
	failed := 0
	for range 2000 {
		if jobs, err := book.Jobs(); err != nil || len(jobs) != 1 {
			failed++
			t.Logf("%d jobs, %v", len(jobs), err)
		}
	}
	close(stop)
	writer.Wait()
	if failed > 0 {
		t.Errorf("%d reads of 2000 failed", failed)
	}
}

func TestAMachineThatCannotBeMeasuredStillWatchesTheNeeds(t *testing.T) {
	book, _ := testBook(t, 0)
	book.Memory = func() (load.Room, error) { return load.Room{}, errors.ErrUnsupported }
	if reason := ask(t, book, "server", 4000, first, first, "port"); reason != "" {
		t.Fatalf("waits: %s", reason)
	}
	if reason := ask(t, book, "other", 4000, second, second, "port"); reason != "port is held by: server" {
		t.Fatalf("the port is given twice: %q", reason)
	}
}

func TestAJobBiggerThanTheMachineIsRefused(t *testing.T) {
	book, _ := testBook(t, 2000)
	for _, job := range []Job{{ID: "big", Memory: 20000 * megabyte, Process: first}, {ID: "wide", Disk: 200000 * megabyte, Process: first}} {
		if _, err := book.Take(t.Context(), job, first, now); !errors.Is(err, ErrNeverFits) {
			t.Fatalf("%s: got %v", job.ID, err)
		}
	}
	if got := ids(t, book); got != "" {
		t.Errorf("jobs: %s", got)
	}
}

func TestAJobWaitsForTheDisk(t *testing.T) {
	book, _ := testBook(t, 2000)
	job := Job{ID: "image", Disk: 9000 * megabyte, Process: first}
	if reason, err := book.Take(t.Context(), job, first, now); err != nil || reason != "needs 9000 MB of disk, 8500 MB can be given" {
		t.Errorf("got %q, %v", reason, err)
	}
	book.Disk = func() (load.Room, error) { return load.Room{}, errors.ErrUnsupported }
	if reason, err := book.Take(t.Context(), job, first, now); err != nil || reason != "" {
		t.Errorf("on a machine that does not tell: %q, %v", reason, err)
	}
}

func TestAWaitingJobKeepsWhatItAsksWhenAnOlderAgentDropsIt(t *testing.T) {
	book, _ := testBook(t, 2000)
	job := Job{ID: "image", Disk: 9000 * megabyte, Process: first}
	for range 2 {
		if reason, err := book.Take(t.Context(), job, first, now); err != nil || reason == "" {
			t.Fatalf("got %q, %v", reason, err)
		}
		if err := book.change(t.Context(), func(jobs []Job) []Job {
			jobs[0].Disk = 0
			return jobs
		}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestADiskThatCannotBeMeasuredStopsOnlyWhoAsksForIt(t *testing.T) {
	book, _ := testBook(t, 2000)
	book.Disk = func() (load.Room, error) { return load.Room{}, errors.New("no answer") }
	if reason := ask(t, book, "tests", 1000, first, first); reason != "" {
		t.Errorf("waits: %s", reason)
	}
	if _, err := book.Take(t.Context(), Job{ID: "image", Disk: megabyte, Process: first}, first, now); err == nil {
		t.Error("started without knowing the room")
	}
}

func TestAJobIsPutBeforeTheOthersThatWait(t *testing.T) {
	book, _ := testBook(t, 600)
	ask(t, book, "build", 100, first, first)
	for _, id := range []string{"a", "b", "c"} {
		ask(t, book, id, 5000, first, first)
	}
	for _, step := range []struct {
		id    string
		found bool
		want  string
	}{
		{"c", true, "build:true c:false a:false b:false "},
		{"c", true, "build:true c:false a:false b:false "},
		{"build", false, "build:true c:false a:false b:false "},
		{"gone", false, "build:true c:false a:false b:false "},
	} {
		found, err := book.First(t.Context(), step.id)
		if got := ids(t, book); err != nil || found != step.found || got != step.want {
			t.Errorf("%s: %t, %v, %s", step.id, found, err, got)
		}
	}
}

func TestOnlyARunningJobThatEndsWithItsProcessIsStopped(t *testing.T) {
	book, _ := testBook(t, 8000)
	var ended []Process
	book.End = func(_ context.Context, pid int, start string) error {
		ended = append(ended, Process{pid, start})
		return nil
	}
	ask(t, book, "of a session", 100, first, first)
	for _, id := range []string{"of a session", "unknown"} {
		if found, err := book.Stop(t.Context(), id); found || err != nil {
			t.Errorf("%s: found %t, %v", id, found, err)
		}
	}

	job := Job{ID: "build", What: "build", Process: second, Stoppable: true}
	if _, err := book.Take(t.Context(), job, second, now); err != nil {
		t.Fatal(err)
	}
	told := make(chan bool)
	go func() {
		stopped := book.Stopped(t.Context(), "build")
		told <- stopped
	}()
	stopped := make(chan error)
	go func() {
		found, err := book.Stop(t.Context(), "build")
		if !found {
			err = errors.New("not found")
		}
		stopped <- err
	}()
	if !<-told {
		t.Error("the job was not told")
	}
	if err := <-stopped; err != nil || len(ended) != 1 || ended[0] != second {
		t.Errorf("a job that does not stop: ended %v, %v", ended, err)
	}
}

func TestShort(t *testing.T) {
	if got := Short(" a\n  b "); got != "a b" {
		t.Errorf("%q", got)
	}
	if got := []rune(Short(strings.Repeat("é", 300))); len(got) != whatLimit+1 {
		t.Errorf("%d letters", len(got))
	}
}
