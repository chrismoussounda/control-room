//go:build webui

package webui

import (
	"io/fs"
	"testing"
)

func TestTheAppIsBuiltIn(t *testing.T) {
	if _, err := fs.Stat(Files(), "index.html"); err != nil {
		t.Fatalf("the binary holds no app page: %v", err)
	}
}
