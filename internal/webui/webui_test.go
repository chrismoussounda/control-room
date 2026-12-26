package webui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestHandler(t *testing.T) {
	files := fstest.MapFS{
		"index.html":        {Data: []byte("the app")},
		"favicon.svg":       {Data: []byte("<svg/>")},
		"assets/main-ab.js": {Data: []byte("code")},
	}
	srv := httptest.NewServer(Handler(files))
	defer srv.Close()

	tests := []struct {
		path  string
		body  string
		cache string
	}{
		{"/", "the app", "no-cache"},
		{"/machines", "the app", "no-cache"},
		{"/machines/m1/terminals/t1", "the app", "no-cache"},
		{"/assets", "the app", "no-cache"},
		{"/assets/main-ab.js", "code", "public, max-age=31536000, immutable"},
		{"/favicon.svg", "<svg/>", ""},
		{"/../secret", "the app", "no-cache"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			resp, err := http.Get(srv.URL + tt.path)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close() //nolint:errcheck
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != http.StatusOK || string(body) != tt.body || resp.Header.Get("Cache-Control") != tt.cache {
				t.Fatalf("%d %q cache %q", resp.StatusCode, body, resp.Header.Get("Cache-Control"))
			}
		})
	}
}

func TestHandlerOnlyReads(t *testing.T) {
	srv := httptest.NewServer(Handler(fstest.MapFS{"index.html": {Data: []byte("the app")}}))
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/machines", "text/plain", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close() //nolint:errcheck
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("POST = %d", resp.StatusCode)
	}
}
