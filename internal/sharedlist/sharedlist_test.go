package sharedlist

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestChangesMadeTogetherAreAllKept(t *testing.T) {
	file := File[int]{Path: filepath.Join(t.TempDir(), "new folder", "list")}
	var all sync.WaitGroup
	for i := range 8 {
		all.Go(func() {
			if err := file.Change(t.Context(), func(list []int) []int { return append(list, i) }); err != nil {
				t.Error(err)
			}
		})
	}
	all.Wait()
	if list, err := file.Read(); err != nil || len(list) != 8 {
		t.Fatalf("%v, %v", list, err)
	}
}

func TestABrokenFileIsToldThenStartedAgain(t *testing.T) {
	file := File[int]{Path: filepath.Join(t.TempDir(), "list")}
	if err := os.WriteFile(file.Path, []byte("[1"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := file.Read(); err == nil {
		t.Fatal("a broken list was read")
	}
	if err := file.Change(t.Context(), func(list []int) []int { return append(list, 2) }); err != nil {
		t.Fatal(err)
	}
	if list, err := file.Read(); err != nil || len(list) != 1 || list[0] != 2 {
		t.Fatalf("%v, %v", list, err)
	}
}
