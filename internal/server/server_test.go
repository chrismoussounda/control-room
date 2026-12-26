package server

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chrismoussounda/control-room/internal/session"
	"github.com/chrismoussounda/control-room/internal/terminal"
)

type fakeLister struct {
	sessions []session.Session
	err      error
}

func (f fakeLister) List(context.Context) ([]session.Session, error) { return f.sessions, f.err }

func newServer(sessions SessionLister) http.Handler {
	return New(Deps{Sessions: sessions, Feed: session.NewFeed(), Terminals: terminal.NewManager()})
}

func get(handler http.Handler, method, host string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/api/sessions", nil)
	req.Host = host
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestSessionsEndpoint(t *testing.T) {
	lister := fakeLister{sessions: []session.Session{{
		Profile: "claude-profile3", PID: 200, ID: "b", Name: "shop", Cwd: "/work/shop",
		Status: session.StatusWaiting, WaitingFor: "input needed",
		StartedAt: time.UnixMilli(2000).UTC(), StatusSince: time.UnixMilli(2500).UTC(), ContextTokens: 176709,
	}}}

	rec := get(newServer(lister), http.MethodGet, "127.0.0.1:7421")

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("content type %q, want application/json", got)
	}
	want := `{"sessions":[{"profile":"claude-profile3","pid":200,"id":"b","name":"shop","cwd":"/work/shop",` +
		`"status":"waiting","waitingFor":"input needed","startedAt":"1970-01-01T00:00:02Z",` +
		`"statusSince":"1970-01-01T00:00:02.5Z","contextTokens":176709}]}`
	if got := strings.TrimSpace(rec.Body.String()); got != want {
		t.Errorf("body:\n got %s\nwant %s", got, want)
	}
}

func TestSessionsEndpointWithoutSessions(t *testing.T) {
	rec := get(newServer(fakeLister{sessions: []session.Session{}}), http.MethodGet, "localhost:7421")

	if got := strings.TrimSpace(rec.Body.String()); got != `{"sessions":[]}` {
		t.Errorf("body %s, want an empty list", got)
	}
}

func TestSessionsEndpointReportsAFailure(t *testing.T) {
	rec := get(newServer(fakeLister{err: errors.New("disk gone")}), http.MethodGet, "127.0.0.1:7421")

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "disk gone") {
		t.Errorf("the body leaks the internal error: %s", rec.Body.String())
	}
}

func TestSessionsEndpointRejectsOtherMethods(t *testing.T) {
	rec := get(newServer(fakeLister{}), http.MethodPost, "127.0.0.1:7421")

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status %d, want 405", rec.Code)
	}
}

func TestRequestsAreServedOnlyForLoopbackHosts(t *testing.T) {
	tests := []struct {
		host string
		want int
	}{
		{"127.0.0.1:7421", http.StatusOK},
		{"127.0.0.1", http.StatusOK},
		{"localhost:7421", http.StatusOK},
		{"[::1]:7421", http.StatusOK},
		{"[::1]", http.StatusOK},
		{"evil.example:7421", http.StatusForbidden},
		{"evil.example", http.StatusForbidden},
		{"localhost.evil.example:7421", http.StatusForbidden},
		{"192.168.1.10:7421", http.StatusForbidden},
		{"", http.StatusForbidden},
	}
	handler := newServer(fakeLister{sessions: []session.Session{}})
	for _, tt := range tests {
		if rec := get(handler, http.MethodGet, tt.host); rec.Code != tt.want {
			t.Errorf("host %q: status %d, want %d", tt.host, rec.Code, tt.want)
		}
	}
}

func TestLoopbackListenAddrPrefersIPv4ForAName(t *testing.T) {
	listenAddr, err := loopbackListenAddr(t.Context(), "localhost:7421")
	if err != nil {
		t.Fatal(err)
	}
	ips, err := net.DefaultResolver.LookupIP(t.Context(), "ip4", "localhost")
	if err != nil || len(ips) == 0 {
		t.Skip("localhost has no IPv4 address on this machine")
	}
	if host, _, _ := net.SplitHostPort(listenAddr); net.ParseIP(host).To4() == nil {
		t.Errorf("loopbackListenAddr(localhost) = %q, want an IPv4 address", listenAddr)
	}
}

func TestLoopbackListenAddr(t *testing.T) {
	tests := []struct {
		addr    string
		allowed bool
	}{
		{"127.0.0.1:7421", true},
		{"localhost:7421", true},
		{"[::1]:7421", true},
		{"0.0.0.0:7421", false},
		{":7421", false},
		{"192.168.1.10:7421", false},
		{"nowhere.invalid:7421", false},
		{"127.0.0.1", false},
	}
	for _, tt := range tests {
		listenAddr, err := loopbackListenAddr(t.Context(), tt.addr)
		if (err == nil) != tt.allowed {
			t.Errorf("loopbackListenAddr(%q) = %v, allowed should be %t", tt.addr, err, tt.allowed)
			continue
		}
		if err != nil {
			continue
		}
		host, port, err := net.SplitHostPort(listenAddr)
		if err != nil || port != "7421" || !net.ParseIP(host).IsLoopback() {
			t.Errorf("loopbackListenAddr(%q) = %q, want a loopback IP on port 7421", tt.addr, listenAddr)
		}
	}
}
