//go:build !windows

package message

import (
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"
)

func listen(t *testing.T, received func([]byte)) string {
	t.Helper()
	// A socket path is short: the folder of a test can be too long for it.
	dir, err := os.MkdirTemp("", "box")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	path := filepath.Join(dir, "s")
	listener, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		data, _ := io.ReadAll(conn)
		received(data)
		_ = conn.Close()
	}()
	return path
}
