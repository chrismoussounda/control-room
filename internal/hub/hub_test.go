package hub

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chrismoussounda/control-room/internal/agent"
	"github.com/chrismoussounda/control-room/internal/auth"
	"github.com/chrismoussounda/control-room/internal/relay"
	"github.com/chrismoussounda/control-room/internal/store"
)

type fixture struct {
	t     *testing.T
	hub   *Hub
	codes *auth.Codes
	url   string
	// login is sent with every request of do; a test that plays a stranger sets it to nil.
	login *http.Cookie
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	return newFixtureWithPages(t, nil)
}

func newFixtureWithPages(t *testing.T, web http.Handler) *fixture {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "hub.db"))
	if err != nil {
		t.Fatal(err)
	}
	codes := auth.NewCodes(db, time.Now)
	public := &url.URL{Scheme: "https", Host: "hub.example"}
	passkeys, err := auth.New(auth.Config{Store: db, Codes: codes, Now: time.Now, URL: public})
	if err != nil {
		t.Fatal(err)
	}
	h, err := New(ctx, Config{Store: db, Codes: codes, Auth: passkeys, Now: time.Now, URL: public, Web: web})
	if err != nil {
		t.Fatal(err)
	}
	login, err := passkeys.Login(ctx)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h.Handler())
	t.Cleanup(func() {
		cancel()
		srv.Close()
		h.Wait()
		_ = db.Close()
	})
	return &fixture{t: t, hub: h, codes: codes, url: srv.URL, login: login}
}

func (f *fixture) enrol(name string) agent.Config {
	f.t.Helper()
	code, _, err := f.codes.Issue(context.Background(), auth.PurposeMachine)
	if err != nil {
		f.t.Fatal(err)
	}
	cfg, err := agent.Enrol(context.Background(), http.DefaultClient, f.url, code, name)
	if err != nil {
		f.t.Fatal(err)
	}
	return cfg
}

// connect runs an agent with the given API until the test ends or stop is called.
func (f *fixture) connect(cfg agent.Config, api http.Handler) (stop func() error) {
	f.t.Helper()
	url, err := cfg.ConnectURL()
	if err != nil {
		f.t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- relay.Agent{URL: url, Token: cfg.Token, Handler: api}.Run(ctx) }()
	f.t.Cleanup(cancel)
	f.waitFor("the machine to be online", func() bool { return f.online(cfg.MachineID) })
	return func() error {
		cancel()
		return <-done
	}
}

func (f *fixture) online(machineID string) bool {
	for _, m := range f.hub.Machines() {
		if m.ID == machineID {
			return m.Online
		}
	}
	return false
}

func (f *fixture) waitFor(what string, ok func() bool) {
	f.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			f.t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func (f *fixture) do(method, path, body string) (int, string) {
	f.t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), method, f.url+path, strings.NewReader(body))
	if err != nil {
		f.t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if f.login != nil {
		req.AddCookie(f.login)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		f.t.Fatal(err)
	}
	defer resp.Body.Close() //nolint:errcheck
	answer, err := io.ReadAll(resp.Body)
	if err != nil {
		f.t.Fatal(err)
	}
	return resp.StatusCode, strings.TrimSpace(string(answer))
}

func stubAgent() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/profiles", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string][]string{"profiles": {"default", "profile3"}})
	})
	mux.HandleFunc("GET /api/sessions/{id}/messages/{message}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("message") != "12-0" || r.URL.Query().Get("transcript") != "t" {
			writeError(w, http.StatusNotFound, "no such message")
			return
		}
		_, _ = w.Write(make([]byte, relayAnswerLimit+1))
	})
	mux.HandleFunc("GET /api/sessions/{id}/images/{message}/{index}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("index") == "9" {
			_, _ = w.Write(make([]byte, relayWholeLimit+1))
			return
		}
		if r.PathValue("index") != "0" || r.URL.Query().Get("transcript") != "t" {
			writeError(w, http.StatusNotFound, "no such picture")
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(make([]byte, relayAnswerLimit+1))
	})
	mux.HandleFunc("GET /api/load", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]int{"memory": 1})
	})
	mux.HandleFunc("GET /api/turns", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string][]string{"jobs": {}})
	})
	mux.HandleFunc("POST /api/turns/{id}/first", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"first": r.PathValue("id")})
	})
	mux.HandleFunc("POST /api/turns/{id}/stop", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"stopped": r.PathValue("id")})
	})
	mux.HandleFunc("GET /api/absence", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string][]string{"entries": {}})
	})
	mux.HandleFunc("PUT /api/busy", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_, _ = w.Write(body)
	})
	mux.HandleFunc("GET /api/sessions/{id}/messages", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"id": r.PathValue("id"), "after": r.URL.Query().Get("after")})
	})
	mux.HandleFunc("POST /api/terminals", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write(body)
	})
	mux.HandleFunc("DELETE /api/terminals/{id}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("id") != "t 1" {
			writeError(w, http.StatusNotFound, "unknown terminal")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

func TestEnrolNeedsAValidCodeAndAName(t *testing.T) {
	f := newFixture(t)
	code, _, err := f.codes.Issue(context.Background(), auth.PurposeMachine)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		body string
		want int
	}{
		{"not json", `nope`, http.StatusBadRequest},
		{"no name", `{"code":"` + code + `","name":"  "}`, http.StatusBadRequest},
		{"long name", `{"code":"` + code + `","name":"` + strings.Repeat("n", 65) + `"}`, http.StatusBadRequest},
		{"wrong code", `{"code":"AAAA-AAAA","name":"desk"}`, http.StatusForbidden},
		{"valid", `{"code":"` + code + `","name":"desk"}`, http.StatusCreated},
		{"code spent", `{"code":"` + code + `","name":"desk"}`, http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if status, body := f.do(http.MethodPost, "/api/agents/enrol", tt.body); status != tt.want {
				t.Fatalf("status = %d, body %s", status, body)
			}
		})
	}
	machines := f.hub.Machines()
	if len(machines) != 1 || machines[0].Name != "desk" || machines[0].Online || machines[0].LastSeenAt != nil {
		t.Fatalf("machines = %+v", machines)
	}
}

func TestRelayReachesTheMachineThatIsNamed(t *testing.T) {
	f := newFixture(t)
	desk := f.enrol("desk")
	laptop := f.enrol("laptop")
	f.connect(desk, stubAgent())

	if status, body := f.do(http.MethodGet, "/api/machines/"+desk.MachineID+"/profiles", ""); status != http.StatusOK || body != `{"profiles":["default","profile3"]}` {
		t.Fatalf("profiles = %d %s", status, body)
	}
	if status, body := f.do(http.MethodGet, "/api/machines/"+desk.MachineID+"/sessions/s%201/messages?after=12", ""); status != http.StatusOK || body != `{"after":"12","id":"s 1"}` {
		t.Fatalf("messages = %d %s", status, body)
	}
	if status, body := f.do(http.MethodPost, "/api/machines/"+desk.MachineID+"/terminals", `{"kind":"shell"}`); status != http.StatusCreated || body != `{"kind":"shell"}` {
		t.Fatalf("start = %d %s", status, body)
	}
	if status, body := f.do(http.MethodPut, "/api/machines/"+desk.MachineID+"/busy", `{"busy":true}`); status != http.StatusOK || body != `{"busy":true}` {
		t.Fatalf("busy = %d %s", status, body)
	}
	if status, body := f.do(http.MethodGet, "/api/machines/"+desk.MachineID+"/absence", ""); status != http.StatusOK || body != `{"entries":[]}` {
		t.Fatalf("absence = %d %s", status, body)
	}
	if status, _ := f.do(http.MethodDelete, "/api/machines/"+desk.MachineID+"/terminals/t%201", ""); status != http.StatusNoContent {
		t.Fatalf("close = %d", status)
	}
	if status, _ := f.do(http.MethodDelete, "/api/machines/"+desk.MachineID+"/terminals/other", ""); status != http.StatusNotFound {
		t.Fatalf("close of an unknown terminal = %d", status)
	}
	if status, body := f.do(http.MethodGet, "/api/machines/"+laptop.MachineID+"/profiles", ""); status != http.StatusServiceUnavailable {
		t.Fatalf("offline machine = %d %s", status, body)
	}
	if status, _ := f.do(http.MethodGet, "/api/machines/nobody/profiles", ""); status != http.StatusNotFound {
		t.Fatalf("unknown machine = %d", status)
	}
}

func TestMachineGoesOfflineWhenItsAgentLeaves(t *testing.T) {
	f := newFixture(t)
	desk := f.enrol("desk")
	stop := f.connect(desk, stubAgent())
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	f.waitFor("the machine to be offline", func() bool { return !f.online(desk.MachineID) })
	f.waitFor("the last-seen time", func() bool { return f.hub.Machines()[0].LastSeenAt != nil })

	status, body := f.do(http.MethodGet, "/api/machines", "")
	if status != http.StatusOK || !strings.Contains(body, `"online":false`) || !strings.Contains(body, `"name":"desk"`) {
		t.Fatalf("machines = %d %s", status, body)
	}
}

func TestRevokedMachineIsTurnedAway(t *testing.T) {
	f := newFixture(t)
	desk := f.enrol("desk")
	url, err := desk.ConnectURL()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- relay.Agent{URL: url, Token: desk.Token, Handler: stubAgent()}.Run(ctx) }()
	f.waitFor("the machine to be online", func() bool { return f.online(desk.MachineID) })

	if status, _ := f.do(http.MethodDelete, "/api/machines/"+desk.MachineID, ""); status != http.StatusNoContent {
		t.Fatalf("revoke = %d", status)
	}
	if err := <-done; !errors.Is(err, relay.ErrRejected) {
		t.Fatalf("agent after the revocation = %v", err)
	}
	if machines := f.hub.Machines(); len(machines) != 0 {
		t.Fatalf("machines = %+v", machines)
	}
	if status, _ := f.do(http.MethodDelete, "/api/machines/"+desk.MachineID, ""); status != http.StatusNotFound {
		t.Fatalf("second revoke = %d", status)
	}
}

func TestSecondLinkOfAMachineReplacesTheFirst(t *testing.T) {
	f := newFixture(t)
	desk := f.enrol("desk")
	f.connect(desk, stubAgent())
	answers := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string][]string{"profiles": {"second"}})
	})
	f.connect(desk, answers)
	f.waitFor("the second link to answer", func() bool {
		_, body := f.do(http.MethodGet, "/api/machines/"+desk.MachineID+"/profiles", "")
		return body == `{"profiles":["second"]}`
	})
}

func TestIssuedCodeEnrolsAMachine(t *testing.T) {
	f := newFixture(t)
	status, body := f.do(http.MethodPost, "/api/machines/codes", "")
	if status != http.StatusCreated {
		t.Fatalf("code = %d %s", status, body)
	}
	code := body[strings.Index(body, `"code":"`)+8:][:9]
	if _, err := agent.Enrol(context.Background(), http.DefaultClient, f.url, code, "desk"); err != nil {
		t.Fatalf("enrol with the issued code %q: %v", code, err)
	}
}

func TestJournalKeepsWhatWasDoneFromAfar(t *testing.T) {
	f := newFixture(t)
	desk := f.enrol("desk")
	agentAPI := http.NewServeMux()
	agentAPI.HandleFunc("POST /api/terminals", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusCreated, map[string]string{"id": "t1", "title": "claude profile3"})
	})
	agentAPI.HandleFunc("POST /api/sessions/{id}/takeover", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("id") == "busy" {
			writeError(w, http.StatusConflict, "the session is at work")
			return
		}
		writeJSON(w, http.StatusCreated, map[string]string{"id": "t2", "title": "claude · shop"})
	})
	agentAPI.HandleFunc("DELETE /api/terminals/{id}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("id") == "unknown" {
			writeError(w, http.StatusNotFound, "unknown terminal")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	f.connect(desk, agentAPI)

	f.do(http.MethodPost, "/api/machines/"+desk.MachineID+"/terminals", `{"kind":"claude","cwd":"C:\\work"}`)
	f.do(http.MethodDelete, "/api/machines/"+desk.MachineID+"/terminals/unknown", "")
	f.do(http.MethodDelete, "/api/machines/"+desk.MachineID+"/terminals/t1", "")
	f.do(http.MethodDelete, "/api/machines/"+desk.MachineID+"/terminals/older", "")
	f.do(http.MethodPost, "/api/machines/"+desk.MachineID+"/sessions/busy/takeover", `{}`)
	f.do(http.MethodPost, "/api/machines/"+desk.MachineID+"/sessions/idle/takeover", `{}`)
	f.do(http.MethodDelete, "/api/machines/"+desk.MachineID+"/terminals/t2", "")
	f.do(http.MethodDelete, "/api/machines/"+desk.MachineID, "")

	status, body := f.do(http.MethodGet, "/api/journal", "")
	if status != http.StatusOK {
		t.Fatalf("journal = %d %s", status, body)
	}
	var journal struct {
		Entries []struct{ Kind, Machine, Detail string }
	}
	if err := json.Unmarshal([]byte(body), &journal); err != nil {
		t.Fatal(err)
	}
	want := []struct{ Kind, Machine, Detail string }{
		{"machine_revoked", "desk", ""},
		{"terminal_closed", "desk", "claude · shop"},
		{"session_taken", "desk", "claude · shop"},
		{"terminal_closed", "desk", "older"},
		{"terminal_closed", "desk", "claude profile3"},
		{"terminal_opened", "desk", `claude profile3 in C:\work`},
		{"machine_enrolled", "desk", ""},
	}
	if len(journal.Entries) != len(want) {
		t.Fatalf("journal = %+v", journal.Entries)
	}
	for i, entry := range journal.Entries {
		if entry != want[i] {
			t.Errorf("entry %d = %+v, want %+v", i, entry, want[i])
		}
	}
}

func TestJournalKeepsWhatAClientThatHungUpHadAsked(t *testing.T) {
	f := newFixture(t)
	desk := f.enrol("desk")
	asked := make(chan struct{})
	agentAPI := http.NewServeMux()
	agentAPI.HandleFunc("POST /api/terminals", func(w http.ResponseWriter, r *http.Request) {
		close(asked)
		select {
		case <-r.Context().Done():
		case <-time.After(300 * time.Millisecond):
			writeJSON(w, http.StatusCreated, map[string]string{"id": "t1", "title": "shell"})
		}
	})
	f.connect(desk, agentAPI)

	ctx, hangUp := context.WithCancel(context.Background())
	defer hangUp()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, f.url+"/api/machines/"+desk.MachineID+"/terminals", strings.NewReader(`{"kind":"shell"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.AddCookie(f.login)
	go func() {
		<-asked
		hangUp()
	}()
	if resp, err := http.DefaultClient.Do(req); err == nil {
		_ = resp.Body.Close()
		t.Fatalf("the request was answered %d before the client hung up", resp.StatusCode)
	}

	f.waitFor("the terminal in the journal", func() bool {
		entries, err := f.hub.store.Journal(context.Background(), 1)
		if err != nil {
			t.Fatal(err)
		}
		return len(entries) == 1 && entries[0].Kind == store.KindTerminalOpened && entries[0].Machine == "desk"
	})
}

func TestRevokeCutsAMachineWhoseRowIsAlreadyGone(t *testing.T) {
	f := newFixture(t)
	desk := f.enrol("desk")
	f.connect(desk, stubAgent())
	if err := f.hub.store.RemoveMachine(context.Background(), desk.MachineID); err != nil {
		t.Fatal(err)
	}
	if status, _ := f.do(http.MethodDelete, "/api/machines/"+desk.MachineID, ""); status != http.StatusNoContent {
		t.Fatalf("revoke = %d", status)
	}
	if link, known := f.hub.link(desk.MachineID); link != nil || known {
		t.Fatal("the machine is still linked")
	}
}

func TestStoppingTheHubKeepsWhenAMachineWasLastSeen(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	db, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "hub.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close() //nolint:errcheck
	public := &url.URL{Scheme: "https", Host: "hub.example"}
	codes := auth.NewCodes(db, time.Now)
	passkeys, err := auth.New(auth.Config{Store: db, Codes: codes, Now: time.Now, URL: public})
	if err != nil {
		t.Fatal(err)
	}
	var later atomic.Int64
	now := func() time.Time { return time.Unix(1_800_000_000+later.Load(), 0) }
	h, err := New(ctx, Config{Store: db, Codes: codes, Auth: passkeys, Now: now, URL: public})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h.Handler())
	defer srv.Close()
	f := &fixture{t: t, hub: h, codes: codes, url: srv.URL}
	desk := f.enrol("desk")
	f.connect(desk, stubAgent())
	f.waitFor("the first time seen", func() bool { return h.Machines()[0].LastSeenAt != nil })

	later.Store(3600)
	stop()
	h.Wait()
	machines, err := db.Machines(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if at := machines[0].LastSeenAt; at == nil || !at.Equal(now()) {
		t.Fatalf("last seen at %v, want %v", at, now())
	}
}

func TestJournalNamesATerminalThatOutlivedADrop(t *testing.T) {
	f := newFixture(t)
	desk := f.enrol("desk")
	agentAPI := http.NewServeMux()
	agentAPI.HandleFunc("POST /api/terminals", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusCreated, map[string]string{"id": "t1", "title": "shell · bank"})
	})
	agentAPI.HandleFunc("DELETE /api/terminals/t1", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	drop := f.connect(desk, agentAPI)
	f.do(http.MethodPost, "/api/machines/"+desk.MachineID+"/terminals", `{"kind":"shell"}`)
	if err := drop(); err != nil {
		t.Fatal(err)
	}
	f.waitFor("the machine to be offline", func() bool { return !f.online(desk.MachineID) })
	f.connect(desk, agentAPI)
	f.do(http.MethodDelete, "/api/machines/"+desk.MachineID+"/terminals/t1", "")

	entries, err := f.hub.store.Journal(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Kind != store.KindTerminalClosed || entries[0].Detail != "shell · bank" {
		t.Fatalf("journal = %+v", entries)
	}
}

func TestRevokeGoesThroughWhenTheClientHasLeft(t *testing.T) {
	f := newFixture(t)
	desk := f.enrol("desk")
	f.connect(desk, stubAgent())
	gone, leave := context.WithCancel(context.Background())
	leave()
	req := httptest.NewRequestWithContext(gone, http.MethodDelete, "/api/machines/"+desk.MachineID, nil)
	req.SetPathValue("machine", desk.MachineID)
	f.hub.revoke(httptest.NewRecorder(), req)

	if link, known := f.hub.link(desk.MachineID); link != nil || known {
		t.Fatal("the machine is still linked")
	}
	if left, err := f.hub.store.Machines(context.Background()); err != nil || len(left) != 0 {
		t.Fatalf("machines left = %+v, %v", left, err)
	}
}

func TestTheLoadIsRelayed(t *testing.T) {
	f := newFixture(t)
	desk := f.enrol("desk")
	f.connect(desk, stubAgent())
	if status, body := f.do(http.MethodGet, "/api/machines/"+desk.MachineID+"/load", ""); status != http.StatusOK || body != `{"memory":1}` {
		t.Fatalf("%d %s", status, body)
	}
}

func TestTheSharedBrowserIsRelayed(t *testing.T) {
	f := newFixture(t)
	desk := f.enrol("desk")
	agent := http.NewServeMux()
	agent.HandleFunc("GET /api/browser", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("spaces"))
	})
	agent.HandleFunc("GET /api/browser/{space}/picture", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(r.PathValue("space") + " after " + r.URL.Query().Get("after")))
	})
	agent.HandleFunc("POST /api/browser/{space}/actions", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(w, r.Body)
	})
	f.connect(desk, agent)
	for _, tt := range []struct{ method, path, body, want string }{
		{http.MethodGet, "", "", "spaces"},
		{http.MethodGet, "/s1/picture?after=4", "", "s1 after 4"},
		{http.MethodPost, "/s1/actions", `{"do":"take"}`, `{"do":"take"}`},
	} {
		if status, body := f.do(tt.method, "/api/machines/"+desk.MachineID+"/browser"+tt.path, tt.body); status != http.StatusOK || body != tt.want {
			t.Errorf("%s%s = %d %s", tt.method, tt.path, status, body)
		}
	}
}

func TestALongReplyIsRelayed(t *testing.T) {
	f := newFixture(t)
	desk := f.enrol("desk")
	text := strings.Repeat("x", 32<<10)
	agentAPI := http.NewServeMux()
	agentAPI.HandleFunc("POST /api/sessions/{id}/reply", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil || r.PathValue("id") != "abc" || string(body) != text {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	f.connect(desk, agentAPI)
	if status, body := f.do(http.MethodPost, "/api/machines/"+desk.MachineID+"/sessions/abc/reply", text); status != http.StatusNoContent {
		t.Errorf("reply = %d %s", status, body)
	}
}

func TestTheJobsAreRelayed(t *testing.T) {
	f := newFixture(t)
	desk := f.enrol("desk")
	f.connect(desk, stubAgent())
	path := "/api/machines/" + desk.MachineID + "/turns"
	if status, body := f.do(http.MethodGet, path, ""); status != http.StatusOK || body != `{"jobs":[]}` {
		t.Errorf("list: %d %s", status, body)
	}
	if status, body := f.do(http.MethodPost, path+"/a%2Fb/first", ""); status != http.StatusOK || body != `{"first":"a/b"}` {
		t.Errorf("first: %d %s", status, body)
	}
	if status, body := f.do(http.MethodPost, path+"/a%2Fb/stop", ""); status != http.StatusOK || body != `{"stopped":"a/b"}` {
		t.Errorf("stop: %d %s", status, body)
	}
}

func TestAnAnswerToASessionIsRelayedAndWrittenInTheJournal(t *testing.T) {
	f := newFixture(t)
	desk := f.enrol("desk")
	agentAPI := http.NewServeMux()
	agentAPI.HandleFunc("GET /api/approvals/{id}", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(make([]byte, relayAnswerLimit+1))
	})
	agentAPI.HandleFunc("GET /api/approvals/{id}/checks", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string][]string{"checks": {}})
	})
	agentAPI.HandleFunc("GET /api/approvals/{id}/checks/{at}/log", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"text": r.PathValue("id") + " " + r.PathValue("at")})
	})
	agentAPI.HandleFunc("POST /api/approvals/{id}/answer", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("id") == "moved" {
			writeError(w, http.StatusConflict, "the branch has changed since this was asked")
			return
		}
		if r.PathValue("id") == "admin" {
			writeJSON(w, http.StatusOK, map[string]string{"action": "admin", "title": "Install gcc", "project": "shop", "branch": "", "commit": ""})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"action": "push", "project": "shop", "branch": "feat/two", "commit": "0123456789abcdef"})
	})
	f.connect(desk, agentAPI)
	path := "/api/machines/" + desk.MachineID + "/approvals/"
	if status, body := f.do(http.MethodGet, path+"a", ""); status != http.StatusOK || len(body) != relayAnswerLimit+1 {
		t.Fatalf("long diff: %d, %d bytes", status, len(body))
	}
	for asked, want := range map[string]string{"a/checks": `{"checks":[]}`, "a/checks/2/log": `{"text":"a 2"}`} {
		if status, body := f.do(http.MethodGet, path+asked, ""); status != http.StatusOK || body != want {
			t.Fatalf("%s: %d %s", asked, status, body)
		}
	}
	for _, step := range []struct {
		id, asked string
		status    int
	}{{"moved", `{"yes":true}`, http.StatusConflict}, {"admin", `{"yes":true}`, http.StatusOK}, {"a", `{"yes":true}`, http.StatusOK}, {"b", `{"yes":false}`, http.StatusOK}} {
		if status, body := f.do(http.MethodPost, path+step.id+"/answer", step.asked); status != step.status {
			t.Fatalf("%s: %d %s", step.id, status, body)
		}
	}
	entries, err := f.hub.store.Journal(t.Context(), 3)
	if err != nil || len(entries) != 3 {
		t.Fatalf("%+v, %v", entries, err)
	}
	if entries[2].Kind != store.KindApprovalYes || entries[2].Detail != "admin: Install gcc in shop" {
		t.Errorf("admin entry = %+v", entries[2])
	}
	for i, kind := range []string{store.KindApprovalNo, store.KindApprovalYes} {
		if entries[i].Kind != kind || entries[i].Detail != "push feat/two at 0123456789 in shop" {
			t.Errorf("entry %d = %+v", i, entries[i])
		}
	}
}

func TestALongMessageIsRelayedWhole(t *testing.T) {
	f := newFixture(t)
	desk := f.enrol("desk")
	f.connect(desk, stubAgent())
	path := "/api/machines/" + desk.MachineID + "/sessions/s/messages/"
	if status, body := f.do(http.MethodGet, path+"12-0?transcript=t", ""); status != http.StatusOK || len(body) != relayAnswerLimit+1 {
		t.Fatalf("message = %d, %d bytes", status, len(body))
	}
	if status, _ := f.do(http.MethodGet, path+"13-0?transcript=t", ""); status != http.StatusNotFound {
		t.Fatalf("missing message = %d", status)
	}
}

func TestPicturesAreRelayedWhole(t *testing.T) {
	f := newFixture(t)
	desk := f.enrol("desk")
	f.connect(desk, stubAgent())
	path := "/api/machines/" + desk.MachineID + "/sessions/s/images/12-0/"
	if status, body := f.do(http.MethodGet, path+"0?transcript=t", ""); status != http.StatusOK || len(body) != relayAnswerLimit+1 {
		t.Fatalf("picture = %d, %d bytes", status, len(body))
	}
	if status, _ := f.do(http.MethodGet, path+"1?transcript=t", ""); status != http.StatusNotFound {
		t.Fatalf("missing picture = %d", status)
	}

	again := func(path, held string, login *http.Cookie) (int, string) {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, f.url+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("If-None-Match", held)
		if login != nil {
			req.AddCookie(login)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		return resp.StatusCode, resp.Header.Get("ETag")
	}
	if status, _ := again(path+"0?transcript=t", pictureTag, f.login); status != http.StatusNotModified {
		t.Fatalf("picture the browser has = %d", status)
	}
	if status, _ := again(path+"0?transcript=t", pictureTag, nil); status != http.StatusUnauthorized {
		t.Fatalf("without a login = %d", status)
	}
	for _, tt := range []struct {
		path   string
		status int
		tag    string
	}{
		{path + "0?transcript=t", http.StatusOK, pictureTag},
		{path + "1?transcript=t", http.StatusNotFound, ""},
		{path + "9?transcript=t", http.StatusBadGateway, ""},
		{"/api/machines/unknown/sessions/s/images/12-0/0", http.StatusNotFound, ""},
	} {
		if status, tag := again(tt.path, "", f.login); status != tt.status || tag != tt.tag {
			t.Errorf("%s = %d, tag %q", tt.path, status, tag)
		}
	}
}
