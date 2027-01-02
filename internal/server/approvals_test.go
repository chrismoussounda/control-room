package server

import (
	"context"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chrismoussounda/control-room/internal/approvals"
	"github.com/chrismoussounda/control-room/internal/checks"
)

type fakeApprovals struct {
	given *approvals.Answer
}

func (f fakeApprovals) Waiting() ([]approvals.Request, error) {
	return []approvals.Request{{
		ID: "a", Action: approvals.Push, Title: "feat: two", AskedAt: time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC),
		Place: approvals.Place{Folder: "C:/work/shop", Branch: "feat/two", Commit: "c1", Base: "origin/main"},
	}}, nil
}

func (f fakeApprovals) Find(id string) (approvals.Request, error) {
	if id == "checked" {
		return approvals.Request{Wants: []checks.Want{{Commit: "c1", Check: "vet", Light: true, Key: "k1"}, {Commit: "c2", Check: "race", Key: "k2"}}}, nil
	}
	if id == "admin" {
		return approvals.Request{
			ID: "admin", Action: approvals.Admin, Title: "Install gcc", Body: "SQLite needs it", Command: "sudo apt-get install gcc",
			Place: approvals.Place{Folder: "/work/shop"}, AskedAt: time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC),
		}, nil
	}
	return approvals.Request{}, approvals.ErrGone
}

func (f fakeApprovals) Answer(_ context.Context, id string, answer approvals.Answer) (approvals.Request, error) {
	if failure := map[string]error{"moved": approvals.ErrMoved, "changed": approvals.ErrChanged, "merge": approvals.ErrPasskey}[id]; failure != nil {
		return approvals.Request{}, failure
	}
	*f.given = answer
	requests, err := f.Waiting()
	return requests[0], err
}

type fakeResults struct{}

func (fakeResults) Get(key string) (checks.Result, bool, error) {
	if key == "k1" {
		return checks.Result{State: checks.Failed, Took: 1500 * time.Millisecond}, true, nil
	}
	return checks.Result{}, false, nil
}

func (fakeResults) Log(key string) (string, bool, error) {
	if key == "k1" {
		return "broken", true, nil
	}
	return "", false, fs.ErrNotExist
}

func TestApprovalEndpoints(t *testing.T) {
	view := `{"id":"a","action":"push","project":"shop","branch":"feat/two","commit":"c1","base":"origin/main","title":"feat: two","askedAt":"2026-12-28T09:00:00Z","passkey":false}`
	book := fakeApprovals{given: &approvals.Answer{}}
	admin, _ := book.Find("admin")
	seal := admin.Seal()
	for _, tt := range []struct {
		method, path, asked string
		status              int
		body                string
	}{
		{http.MethodGet, "/api/approvals", "", http.StatusOK, `{"approvals":[` + view + `]}`},
		{http.MethodGet, "/api/approvals/z", "", http.StatusNotFound, `{"error":"this request is no longer there"}`},
		{
			http.MethodGet, "/api/approvals/admin", "", http.StatusOK,
			`{"id":"admin","action":"admin","project":"shop","branch":"","commit":"","base":"","title":"Install gcc","askedAt":"2026-12-28T09:00:00Z","passkey":false,"body":"SQLite needs it","command":"sudo apt-get install gcc","checks":"","seal":"` + seal + `","folder":"/work/shop","commitCount":0,"fileCount":0,"replaces":0,"commits":[],"diff":{"text":""}}`,
		},
		{
			http.MethodGet, "/api/approvals/checked/checks", "", http.StatusOK,
			`{"checks":[{"commit":"c1","name":"vet","light":true,"state":"failed","tookMs":1500},{"commit":"c2","name":"race","light":false,"state":"","tookMs":0}]}`,
		},
		{http.MethodGet, "/api/approvals/checked/checks/0/log", "", http.StatusOK, `{"cut":true,"text":"broken"}`},
		{http.MethodGet, "/api/approvals/checked/checks/1/log", "", http.StatusNotFound, `{"error":"this check has no log"}`},
		{http.MethodGet, "/api/approvals/checked/checks/2/log", "", http.StatusNotFound, `{"error":"no such check"}`},
		{http.MethodPost, "/api/approvals/a/answer", `{"word":"ok"}`, http.StatusBadRequest, `{"error":"the body is not an answer"}`},
		{http.MethodPost, "/api/approvals/moved/answer", `{"yes":true}`, http.StatusConflict, `{"error":"the branch has changed since this was asked"}`},
		{http.MethodPost, "/api/approvals/changed/answer", `{"yes":true}`, http.StatusConflict, `{"error":"the request is no longer the one that was shown"}`},
		{http.MethodPost, "/api/approvals/merge/answer", `{"yes":true}`, http.StatusForbidden, `{"error":"this yes needs the passkey"}`},
		{http.MethodPost, "/api/approvals/a/answer", `{"yes":true,"word":" go ","passkey":true,"seal":"s"}`, http.StatusOK, view},
	} {
		rec := httptest.NewRecorder()
		API(Deps{Approvals: book, Checks: fakeResults{}}).ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.asked)))
		if rec.Code != tt.status || strings.TrimSpace(rec.Body.String()) != tt.body {
			t.Errorf("%s %s: %d %s", tt.method, tt.path, rec.Code, rec.Body)
		}
	}
	if !book.given.Yes || book.given.Word != "go" || !book.given.Passkey || book.given.Seal != "s" {
		t.Errorf("answer = %+v", *book.given)
	}
}
