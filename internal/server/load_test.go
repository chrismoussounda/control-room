package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chrismoussounda/control-room/internal/load"
)

func TestLoadEndpoint(t *testing.T) {
	measured := load.Machine{
		Memory:   load.Room{Free: 1, Total: 4},
		Disk:     load.Room{Free: 2, Total: 8},
		Sessions: []load.Session{{ID: "abc", Memory: 3, Program: "node.exe"}},
	}
	for _, tt := range []struct {
		name    string
		failure error
		status  int
		body    string
	}{
		{"measured", nil, http.StatusOK, `{"memory":{"free":1,"total":4},"disk":{"free":2,"total":8},"sessions":[{"id":"abc","memory":3,"program":"node.exe"}]}`},
		{"another system", errors.ErrUnsupported, http.StatusNotImplemented, `{"error":"this machine cannot be measured"}`},
		{"failed", errors.New("no answer"), http.StatusInternalServerError, `{"error":"could not measure the machine"}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			handler := API(Deps{Load: func(context.Context) (load.Machine, error) { return measured, tt.failure }})
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/load", nil))
			if rec.Code != tt.status || strings.TrimSpace(rec.Body.String()) != tt.body {
				t.Fatalf("%d %s", rec.Code, rec.Body)
			}
		})
	}
}
