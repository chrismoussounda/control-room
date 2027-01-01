//go:build !webui

package webui

import "io/fs"

func Files() fs.FS {
	return nil
}
