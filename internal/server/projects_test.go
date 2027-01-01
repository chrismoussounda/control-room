package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chrismoussounda/control-room/internal/projects"
)

type fakeProjects struct{ err error }

func (f fakeProjects) List(context.Context) ([]projects.Project, error) {
	return []projects.Project{{Name: "shop"}}, f.err
}

func (f fakeProjects) Handoff(name string) (projects.Handoff, error) {
	return projects.Handoff{File: name + ".md"}, f.err
}

func (f fakeProjects) Pulls(context.Context) ([]projects.Pull, error) {
	return []projects.Pull{{Number: 7}}, f.err
}

func TestProjectsAreShown(t *testing.T) {
	failed := errors.New("C:/private failed")
	for _, tt := range []struct {
		path   string
		err    error
		status int
		want   string
	}{
		{"/api/projects", nil, http.StatusOK, `"name":"shop"`},
		{"/api/projects", failed, http.StatusInternalServerError, "could not list the projects"},
		{"/api/projects/shop/handoff", nil, http.StatusOK, `"file":"shop.md"`},
		{"/api/projects/shop/handoff", projects.ErrUnknown, http.StatusNotFound, "no such project"},
		{"/api/projects/shop/handoff", failed, http.StatusInternalServerError, "could not read the handoff"},
		{"/api/pulls", nil, http.StatusOK, `"number":7`},
		{"/api/pulls", failed, http.StatusBadGateway, "could not read the pull requests"},
	} {
		rec := httptest.NewRecorder()
		API(Deps{Projects: fakeProjects{tt.err}}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))
		if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.want) || strings.Contains(rec.Body.String(), "private") {
			t.Errorf("%s with %v: got %d %s", tt.path, tt.err, rec.Code, rec.Body)
		}
	}
}
