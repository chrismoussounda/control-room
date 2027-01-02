package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chrismoussounda/control-room/internal/turns"
)

type fakeTurns struct {
	jobs    []turns.Job
	failure error
}

func (f fakeTurns) Jobs() ([]turns.Job, error) { return f.jobs, f.failure }

func (f fakeTurns) First(_ context.Context, id string) (bool, error) { return id == "a", f.failure }

func (f fakeTurns) Stop(_ context.Context, id string) (bool, error) { return id == "b", f.failure }

func TestTurnEndpoints(t *testing.T) {
	at := time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)
	started := at.Add(time.Minute)
	jobs := fakeTurns{jobs: []turns.Job{
		{ID: "b", What: "build", Memory: 5, Disk: 7, AskedAt: at, StartedAt: &started, Stoppable: true, Process: turns.Process{PID: 42}},
		{ID: "a", What: "walk", Needs: []string{"phone"}, First: true, Stoppable: true, AskedAt: at},
	}}
	broken := fakeTurns{failure: errors.New("no list")}
	for _, tt := range []struct {
		book         fakeTurns
		method, path string
		status       int
		body         string
	}{
		{jobs, http.MethodGet, "/api/turns", http.StatusOK, `{"jobs":[{"id":"b","what":"build","memory":5,"disk":7,"needs":[],"running":true,"first":false,"stoppable":true,"since":"2026-12-28T09:01:00Z"},{"id":"a","what":"walk","memory":0,"disk":0,"needs":["phone"],"running":false,"first":true,"stoppable":false,"since":"2026-12-28T09:00:00Z"}]}`},
		{fakeTurns{}, http.MethodGet, "/api/turns", http.StatusOK, `{"jobs":[]}`},
		{broken, http.MethodGet, "/api/turns", http.StatusInternalServerError, `{"error":"could not list the jobs"}`},
		{jobs, http.MethodPost, "/api/turns/a/first", http.StatusNoContent, ""},
		{jobs, http.MethodPost, "/api/turns/b/first", http.StatusNotFound, `{"error":"this job no longer waits"}`},
		{broken, http.MethodPost, "/api/turns/a/first", http.StatusInternalServerError, `{"error":"could not change the order"}`},
		{jobs, http.MethodPost, "/api/turns/b/stop", http.StatusNoContent, ""},
		{jobs, http.MethodPost, "/api/turns/a/stop", http.StatusNotFound, `{"error":"this job no longer runs"}`},
		{broken, http.MethodPost, "/api/turns/b/stop", http.StatusInternalServerError, `{"error":"could not stop the job"}`},
	} {
		rec := httptest.NewRecorder()
		API(Deps{Turns: tt.book}).ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))
		if rec.Code != tt.status || strings.TrimSpace(rec.Body.String()) != tt.body {
			t.Errorf("%s %s: %d %s", tt.method, tt.path, rec.Code, rec.Body)
		}
	}
}
