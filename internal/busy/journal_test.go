package busy

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestJournalGivesTheLatestFirst(t *testing.T) {
	keeper := Beside(filepath.Join(t.TempDir(), "agent.json"))
	if entries, err := keeper.Entries(); err != nil || len(entries) != 0 {
		t.Fatalf("before any entry: %v, %v", entries, err)
	}
	for i := range journalShown + 1 {
		if err := keeper.Record(Entry{Kind: KindHeld, Detail: fmt.Sprint(i)}); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(keeper.journal, append(must(os.ReadFile(keeper.journal)), "{broken\n"...), 0o600); err != nil {
		t.Fatal(err)
	}
	entries, err := keeper.Entries()
	if err != nil || len(entries) != journalShown || entries[0].Detail != fmt.Sprint(journalShown) {
		t.Fatalf("%d entries, first %+v, %v", len(entries), entries[0], err)
	}
}

func TestJournalKeepsEveryLineOfSessionsThatWriteAtOnce(t *testing.T) {
	config := filepath.Join(t.TempDir(), "agent.json")
	var writers sync.WaitGroup
	for range 20 {
		writers.Go(func() {
			if err := Beside(config).Record(Entry{Kind: KindQuestion, Detail: strings.Repeat("é", 3*detailLimit)}); err != nil {
				t.Error(err)
			}
		})
	}
	writers.Wait()
	entries, err := Beside(config).Entries()
	if err != nil || len(entries) != 20 {
		t.Fatalf("%d entries, %v", len(entries), err)
	}
	if got := len([]rune(entries[0].Detail)); got != detailLimit+1 {
		t.Errorf("a detail of %d characters", got)
	}
}

func TestNewAbsenceStartsANewJournal(t *testing.T) {
	keeper := Beside(filepath.Join(t.TempDir(), "agent.json"))
	for _, step := range []struct {
		busy bool
		want int
	}{{true, 0}, {true, 1}, {false, 2}, {true, 0}} {
		if _, err := keeper.Set(step.busy, time.Now()); err != nil {
			t.Fatal(err)
		}
		entries, err := keeper.Entries()
		if err != nil || len(entries) != step.want {
			t.Fatalf("busy %v: %d entries, %v, want %d", step.busy, len(entries), err, step.want)
		}
		if err := keeper.Record(Entry{Kind: KindHeld}); err != nil {
			t.Fatal(err)
		}
	}
}

func must(content []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return content
}
