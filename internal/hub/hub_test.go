package hub

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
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
	h, err := New(ctx, Config{Store: db, Codes: codes, Auth: passkeys, Now: time.Now, URL: public})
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
	if status, body := f.do(http.MethodPost, "/api/machines/"+desk.MachineID+"/terminals", `{"kind":"shell"}`); status != http.StatusCreated || body != `{"kind":"shell"}` {
		t.Fatalf("start = %d %s", status, body)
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
