//go:build !webui

package webui

import "io/fs"

// Files is nil in a binary built without the webui tag: the hub then serves its API only.
func Files() fs.FS {
	return nil
}
