// Package webui serves the web app from inside the hub's binary.
package webui

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// Handler serves the built app; a path that is no file gets the app's page, which routes it itself.
func Handler(files fs.FS) http.Handler {
	static := http.FileServerFS(files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if info, err := fs.Stat(files, name); name == "" || err != nil || info.IsDir() {
			page := r.Clone(r.Context())
			page.URL.Path = "/"
			// The page names the current build's files: a stale copy would ask for ones that are gone.
			w.Header().Set("Cache-Control", "no-cache")
			static.ServeHTTP(w, page)
			return
		}
		if strings.HasPrefix(name, "assets/") {
			// Vite puts a hash of the content in these names.
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		static.ServeHTTP(w, r)
	})
}
