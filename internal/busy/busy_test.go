package busy

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStateIsKeptWithTheTimeItBegan(t *testing.T) {
	config := filepath.Join(t.TempDir(), "regie", "agent.json")
	keeper := Beside(config)
	began := time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)

	if state, err := keeper.Read(); err != nil || state.Busy {
		t.Fatalf("before any choice: %+v, %v", state, err)
	}
	for _, at := range []time.Time{began, began.Add(time.Hour)} {
		if _, err := keeper.Set(true, at); err != nil {
			t.Fatal(err)
		}
	}
	state, err := Beside(config).Read()
	if err != nil || !state.Busy || state.Since == nil || !state.Since.Equal(began) {
		t.Fatalf("busy: %+v, %v, want it since %v", state, err, began)
	}
	if state, err := Beside(filepath.Join(filepath.Dir(config), "other.json")).Read(); err != nil || state.Busy {
		t.Fatalf("an agent with another config in the folder: %+v, %v", state, err)
	}
	if state, err := keeper.Set(false, began.Add(2*time.Hour)); err != nil || state.Busy || state.Since != nil {
		t.Fatalf("back: %+v, %v", state, err)
	}
}

func TestBrokenFileIsToldAndCanBeSetAgain(t *testing.T) {
	config := filepath.Join(t.TempDir(), "agent.json")
	keeper := Beside(config)
	if err := os.WriteFile(keeper.path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := keeper.Read(); err == nil {
		t.Fatal("a broken file was read without a word")
	}
	if _, err := keeper.Set(false, time.Now()); err != nil {
		t.Fatal(err)
	}
	if state, err := keeper.Read(); err != nil || state.Busy {
		t.Fatalf("after setting it again: %+v, %v", state, err)
	}
}
