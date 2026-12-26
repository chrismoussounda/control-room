package agent

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestSaveThenLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "regie", "agent.json")
	if _, err := Load(path); !errors.Is(err, ErrNotEnrolled) {
		t.Fatalf("Load before enrolment = %v", err)
	}
	want := Config{Hub: "https://hub.example", MachineID: "m1", Token: "secret"}
	if err := Save(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil || got != want {
		t.Fatalf("Load = %+v, %v", got, err)
	}
}

func TestSaveDoesNotKeepWiderPermissions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agent.json")
	if err := os.WriteFile(path, []byte("{}"), 0o644); err != nil { //nolint:gosec // the case under test
		t.Fatal(err)
	}
	if err := Save(path, Config{Hub: "https://hub.example", Token: "secret"}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	// Windows has no such permission bits: the user's own folder protects the file there.
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v", info.Mode())
	}
	if left, _ := filepath.Glob(path + ".*"); len(left) != 0 {
		t.Fatalf("left behind: %v", left)
	}
}

func TestLoadRefusesAFileWithoutToken(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agent.json")
	if err := os.WriteFile(path, []byte(`{"hub":"https://hub.example"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); !errors.Is(err, ErrNotEnrolled) {
		t.Fatalf("Load = %v", err)
	}
}

func TestConnectURL(t *testing.T) {
	tests := []struct {
		hub  string
		want string
	}{
		{"https://hub.example", "wss://hub.example/api/agents/connect"},
		{"http://127.0.0.1:7420/", "ws://127.0.0.1:7420/api/agents/connect"},
		{"hub.example", ""},
		{"ftp://hub.example", ""},
	}
	for _, tt := range tests {
		got, err := Config{Hub: tt.hub}.ConnectURL()
		if got != tt.want || (err == nil) != (tt.want != "") {
			t.Errorf("ConnectURL(%q) = %q, %v", tt.hub, got, err)
		}
	}
}
