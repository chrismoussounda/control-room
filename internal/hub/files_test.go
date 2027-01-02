package hub

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/chrismoussounda/control-room/internal/store"
)

func TestFilesPassThroughTheHub(t *testing.T) {
	f := newFixture(t)
	desk := f.enrol("desk")
	agentAPI := http.NewServeMux()
	agentAPI.HandleFunc("GET /api/projects/{project}/files", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, r.PathValue("project")+" "+r.URL.Query().Get("at"))
	})
	agentAPI.HandleFunc("GET /api/projects/{project}/file", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, "<script>")
	})
	agentAPI.HandleFunc("GET /api/projects/{project}/changes/diff", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, strings.Repeat("+", 2<<20)+r.URL.Query().Get("at"))
	})
	agentAPI.HandleFunc("GET /api/projects/{project}/search", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, r.URL.Query().Get("for"))
	})
	var got int
	agentAPI.HandleFunc("POST /api/projects/{project}/file", func(w http.ResponseWriter, r *http.Request) {
		content, _ := io.ReadAll(r.Body)
		got = len(content)
		if r.URL.Query().Get("at") == "there" {
			w.WriteHeader(http.StatusConflict)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	f.connect(desk, agentAPI)
	path := "/api/machines/" + desk.MachineID + "/projects/shop/file"
	if status, body := f.do(http.MethodGet, path+"s?at=web%2Fa%20b", ""); status != http.StatusOK || body != "shop web/a b" {
		t.Errorf("list: %d %s", status, body)
	}

	if status, body := f.do(http.MethodGet, strings.TrimSuffix(path, "file")+"search?for=a%26b+c", ""); status != http.StatusOK || body != "a&b c" {
		t.Errorf("search: %d %s", status, body)
	}
	changes := strings.TrimSuffix(path, "file") + "changes/diff?at=C%3A%5Cshop"
	if status, body := f.do(http.MethodGet, changes, ""); status != http.StatusOK || !strings.HasSuffix(body, `+C:\shop`) {
		t.Errorf("changes: %d, %d bytes", status, len(body))
	}

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, f.url+path+"?at=x.html", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.AddCookie(f.login)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.Header.Get("Content-Disposition") != "attachment" || resp.Header.Get("Content-Security-Policy") != "sandbox" {
		t.Errorf("a page of a project could run: %v", resp.Header)
	}

	long := strings.Repeat("x", 2<<20)
	if status, body := f.do(http.MethodPost, path+"?at=there", long); status != http.StatusConflict {
		t.Errorf("already there: %d %s", status, body)
	}
	if status, body := f.do(http.MethodPost, path+"?at=web%2Fphoto.png", long); status != http.StatusNoContent || got != len(long) {
		t.Errorf("sent: %d %s, %d bytes", status, body, got)
	}
	entries, err := f.hub.store.Journal(t.Context(), 1)
	if err != nil || len(entries) != 1 || entries[0].Kind != store.KindFileSent || entries[0].Detail != "shop/web/photo.png" {
		t.Errorf("journal: %+v, %v", entries, err)
	}
}
