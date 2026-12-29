package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/chrismoussounda/control-room/internal/browser"
	"github.com/chrismoussounda/control-room/internal/session"
	"github.com/chrismoussounda/control-room/internal/terminal"
)

type fakeBrowser struct {
	err    error
	after  int64
	action browser.Action
}

func (f *fakeBrowser) Spaces(context.Context) ([]browser.Space, error) {
	return []browser.Space{{ID: "s1", Project: "shop"}}, f.err
}

func (f *fakeBrowser) Picture(_ context.Context, space string, after int64) (browser.Picture, error) {
	f.after = after
	if space == "still" {
		return browser.Picture{}, f.err
	}
	return browser.Picture{At: after + 1, JPEG: []byte("jpeg")}, f.err
}

func (f *fakeBrowser) Act(_ context.Context, _ string, action browser.Action) error {
	f.action = action
	return f.err
}

func TestTheSharedBrowserIsShownAndDriven(t *testing.T) {
	const (
		spaces = `{"running":true,"spaces":[{"id":"s1","project":"shop","name":"","kept":false,"yours":false,"url":""}]}`
		click  = `{"do":"click","x":0,"y":1}`
	)
	for _, tt := range []struct {
		name, method, path, body string
		err                      error
		status                   int
		want                     string
	}{
		{"spaces", http.MethodGet, "", "", nil, http.StatusOK, spaces},
		{"not running", http.MethodGet, "", "", browser.ErrOff, http.StatusOK, `{"running":false,"spaces":[]}`},
		{"spaces that fail", http.MethodGet, "", "", errors.New("odd"), http.StatusBadGateway, `{"error":"the shared browser failed"}`},
		{"next picture", http.MethodGet, "/s1/picture?after=4", "", nil, http.StatusOK, `{"at":5,"jpeg":"anBlZw=="}`},
		{"no new picture", http.MethodGet, "/still/picture?after=4", "", nil, http.StatusNoContent, ""},
		{"a space that closed", http.MethodGet, "/s1/picture", "", browser.ErrGone, http.StatusNotFound, `{"error":"no such space"}`},
		{"action", http.MethodPost, "/s1/actions", click, nil, http.StatusNoContent, ""},
		{"action without control", http.MethodPost, "/s1/actions", click, browser.ErrNotYours, http.StatusConflict, `{"error":"take control first"}`},
		{"not an action", http.MethodPost, "/s1/actions", `{}`, nil, http.StatusBadRequest, `{"error":"the body is not an action"}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			shared := &fakeBrowser{err: tt.err}
			srv := httptest.NewServer(New(Deps{Sessions: fakeLister{}, Feed: session.NewFeed(), Terminals: terminal.NewManager(), Browser: shared}))
			defer srv.Close()

			status, body := do(t, tt.method, srv.URL+"/api/browser"+tt.path, tt.body, nil)

			if got := string(body); status != tt.status || got != tt.want && got != tt.want+"\n" {
				t.Fatalf("got %d %s, want %d %s", status, got, tt.status, tt.want)
			}
			if tt.name == "action" && (shared.action.X == nil || *shared.action.X != 0 || *shared.action.Y != 1) {
				t.Errorf("acted %+v", shared.action)
			}
			if tt.name == "next picture" && shared.after != 4 {
				t.Errorf("after %d, want 4", shared.after)
			}
		})
	}
}
