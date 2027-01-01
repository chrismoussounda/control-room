package hub

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/chrismoussounda/control-room/internal/message"
)

func TestAMessageGoesFromOneMachineToAnother(t *testing.T) {
	f := newFixture(t)
	laptop, server := f.enrol("laptop"), f.enrol("server")
	var got message.Incoming
	status := http.StatusNoContent
	api := http.NewServeMux()
	api.Handle("/", stubAgent())
	api.HandleFunc("POST /api/messages", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
		if status != http.StatusNoContent {
			writeError(w, status, "no")
			return
		}
		w.WriteHeader(status)
	})
	post := func(token, machine string) (int, string) {
		t.Helper()
		body := `{"id":"m","from":"s1","name":"api","to":"web","text":"hello","machine":"server","machineId":"forged"}`
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, f.url+"/api/agents/messages/"+machine, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close() //nolint:errcheck
		answer, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(answer)
	}

	if code, _ := post(laptop.Token, "server"); code != http.StatusServiceUnavailable {
		t.Errorf("offline: %d", code)
	}
	f.connect(server, api)
	f.waitFor("the server", func() bool { return f.online(server.MachineID) })
	for token, want := range map[string]int{"": http.StatusUnauthorized, "wrong": http.StatusUnauthorized} {
		if code, _ := post(token, "server"); code != want {
			t.Errorf("token %q: %d", token, code)
		}
	}
	if code, _ := post(laptop.Token, "other"); code != http.StatusNotFound {
		t.Errorf("unknown machine: %d", code)
	}
	if code, body := post(laptop.Token, "Server"); code != http.StatusNoContent {
		t.Fatalf("got %d %s", code, body)
	}
	want := message.Incoming{ID: "m", From: "s1", Name: "api", To: "web", Text: "hello", Machine: "laptop", MachineID: laptop.MachineID}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if _, journal := f.do(http.MethodGet, "/api/journal", ""); !strings.Contains(journal, `"message_sent"`) || strings.Contains(journal, "hello") {
		t.Errorf("the journal: %s", journal)
	}
	status = http.StatusForbidden
	if code, body := post(laptop.Token, server.MachineID); code != http.StatusForbidden || !strings.Contains(body, `"no"`) {
		t.Errorf("refused: %d %s", code, body)
	}
}
