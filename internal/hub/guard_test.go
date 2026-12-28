package hub

import (
	"context"
	"io"
	"net/http"
	"testing"
)

func TestOnlyAgentAndLoginRoutesAreOpenToAStranger(t *testing.T) {
	f := newFixture(t)
	desk := f.enrol("desk")
	f.login = nil
	tests := []struct {
		method string
		path   string
		want   int
	}{
		{http.MethodGet, "/api/auth/state", http.StatusOK},
		{http.MethodPost, "/api/agents/enrol", http.StatusBadRequest},
		{http.MethodGet, "/api/machines", http.StatusUnauthorized},
		{http.MethodPost, "/api/machines/codes", http.StatusUnauthorized},
		{http.MethodDelete, "/api/machines/" + desk.MachineID, http.StatusUnauthorized},
		{http.MethodGet, "/api/machines/" + desk.MachineID + "/profiles", http.StatusUnauthorized},
		{http.MethodPost, "/api/machines/" + desk.MachineID + "/terminals", http.StatusUnauthorized},
		{http.MethodPut, "/api/machines/" + desk.MachineID + "/busy", http.StatusUnauthorized},
		{http.MethodPost, "/api/auth/codes", http.StatusUnauthorized},
		{http.MethodGet, "/api/unknown", http.StatusUnauthorized},
	}
	for _, tt := range tests {
		if status, body := f.do(tt.method, tt.path, ""); status != tt.want {
			t.Errorf("%s %s = %d %s, want %d", tt.method, tt.path, status, body, tt.want)
		}
	}
	if len(f.hub.Machines()) != 1 {
		t.Fatal("a stranger revoked the machine")
	}
}

func TestRequestsFromOtherSitesAreRefused(t *testing.T) {
	f := newFixture(t)
	tests := []struct {
		name   string
		host   string
		origin string
		want   int
	}{
		{"the hub's own page", "", "", http.StatusCreated},
		{"the hub's name behind a proxy", "hub.example", "https://hub.example", http.StatusCreated},
		{"a rebound name", "evil.example", "", http.StatusForbidden},
		{"a page of another site", "", "https://evil.example", http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, f.url+"/api/machines/codes", nil)
			if err != nil {
				t.Fatal(err)
			}
			req.AddCookie(f.login)
			if tt.host != "" {
				req.Host = tt.host
			}
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			_ = resp.Body.Close()
			if resp.StatusCode != tt.want {
				t.Fatalf("status = %d, want %d", resp.StatusCode, tt.want)
			}
		})
	}
}

func TestPagesAreServedBesideTheAPI(t *testing.T) {
	f := newFixtureWithPages(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "the app")
	}))
	f.login = nil
	tests := []struct {
		path string
		want int
		body string
	}{
		{"/", http.StatusOK, "the app"},
		{"/login", http.StatusOK, "the app"},
		{"/machines/m1/terminals/t1", http.StatusOK, "the app"},
		{"/api/machines", http.StatusUnauthorized, `{"error":"login required"}`},
		{"/api/unknown", http.StatusUnauthorized, `{"error":"login required"}`},
		{"/api/auth/state", http.StatusOK, `{"authenticated":false,"registered":false}`},
	}
	for _, tt := range tests {
		if status, body := f.do(http.MethodGet, tt.path, ""); status != tt.want || body != tt.body {
			t.Errorf("GET %s = %d %s", tt.path, status, body)
		}
	}
}
