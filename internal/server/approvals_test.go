package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chrismoussounda/control-room/internal/approvals"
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

func (f fakeApprovals) Find(string) (approvals.Request, error) {
	return approvals.Request{}, approvals.ErrGone
}

func (f fakeApprovals) Answer(_ context.Context, id string, answer approvals.Answer) (approvals.Request, error) {
	if id == "moved" {
		return approvals.Request{}, approvals.ErrMoved
	}
	*f.given = answer
	requests, err := f.Waiting()
	return requests[0], err
}

func TestApprovalEndpoints(t *testing.T) {
	view := `{"id":"a","action":"push","project":"shop","branch":"feat/two","commit":"c1","base":"origin/main","title":"feat: two","askedAt":"2026-12-28T09:00:00Z"}`
	book := fakeApprovals{given: &approvals.Answer{}}
	for _, tt := range []struct {
		method, path, asked string
		status              int
		body                string
	}{
		{http.MethodGet, "/api/approvals", "", http.StatusOK, `{"approvals":[` + view + `]}`},
		{http.MethodGet, "/api/approvals/z", "", http.StatusNotFound, `{"error":"this request is no longer there"}`},
		{http.MethodPost, "/api/approvals/a/answer", `{"word":"ok"}`, http.StatusBadRequest, `{"error":"the body is not an answer"}`},
		{http.MethodPost, "/api/approvals/moved/answer", `{"yes":true}`, http.StatusConflict, `{"error":"the branch has changed since this was asked"}`},
		{http.MethodPost, "/api/approvals/a/answer", `{"yes":true,"word":" go "}`, http.StatusOK, view},
	} {
		rec := httptest.NewRecorder()
		API(Deps{Approvals: book}).ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.asked)))
		if rec.Code != tt.status || strings.TrimSpace(rec.Body.String()) != tt.body {
			t.Errorf("%s %s: %d %s", tt.method, tt.path, rec.Code, rec.Body)
		}
	}
	if !book.given.Yes || book.given.Word != "go" {
		t.Errorf("answer = %+v", *book.given)
	}
}
