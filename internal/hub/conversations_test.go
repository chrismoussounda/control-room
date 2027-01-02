package hub

import (
	"net/http"
	"testing"

	"github.com/chrismoussounda/control-room/internal/store"
)

func TestAConversationIsResumedThroughTheHub(t *testing.T) {
	f := newFixture(t)
	desk := f.enrol("desk")
	agentAPI := http.NewServeMux()
	agentAPI.HandleFunc("GET /api/projects/{project}/conversations", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(r.PathValue("project")))
	})
	agentAPI.HandleFunc("POST /api/projects/{project}/conversations/{id}/resume", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusCreated, map[string]string{"id": "t1", "title": "claude · " + r.PathValue("id")})
	})
	f.connect(desk, agentAPI)
	path := "/api/machines/" + desk.MachineID + "/projects/my%20shop/conversations"
	if status, body := f.do(http.MethodGet, path, ""); status != http.StatusOK || body != "my shop" {
		t.Errorf("list: %d %s", status, body)
	}
	if status, body := f.do(http.MethodPost, path+"/abc/resume", `{"profile":"claude"}`); status != http.StatusCreated {
		t.Errorf("resume: %d %s", status, body)
	}
	entries, err := f.hub.store.Journal(t.Context(), 1)
	if err != nil || len(entries) != 1 || entries[0].Kind != store.KindTerminalOpened || entries[0].Detail != "claude · abc" {
		t.Errorf("journal: %+v, %v", entries, err)
	}
}
