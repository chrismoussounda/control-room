package message

import (
	"crypto/rand"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"

	"github.com/chrismoussounda/control-room/internal/session"
)

func listen(t *testing.T, received func([]byte)) string {
	t.Helper()
	path := pipes + `LOCAL\regie-test-` + rand.Text()
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	handle, err := windows.CreateNamedPipe(name, windows.PIPE_ACCESS_INBOUND, windows.PIPE_TYPE_BYTE, 1, 0, 1<<16, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	pipe := os.NewFile(uintptr(handle), path)
	go func() {
		defer func() { _ = pipe.Close() }()
		// The sender can have come, and even left, before this line: what it wrote is still there.
		err := windows.ConnectNamedPipe(handle, nil)
		if err != nil && !errors.Is(err, windows.ERROR_PIPE_CONNECTED) && !errors.Is(err, windows.ERROR_NO_DATA) {
			return
		}
		data, _ := io.ReadAll(pipe)
		received(data)
	}()
	return path
}

func TestPostWritesInNoFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(path, []byte("kept"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := post(t.Context(), session.Inbox{Path: path}, []byte("x")); !errors.Is(err, session.ErrNoInbox) {
		t.Errorf("got %v", err)
	}
	if data, _ := os.ReadFile(path); string(data) != "kept" {
		t.Errorf("the file was changed: %q", data)
	}
}
