package server

import (
	"context"
	"errors"
	"io"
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

func (f fakeProjects) FolderOf(name string) (string, error) { return "/work/" + name, f.err }

func (f fakeProjects) Handoff(name string) (projects.Handoff, error) {
	return projects.Handoff{File: name + ".md"}, f.err
}

func (f fakeProjects) Pulls(context.Context) ([]projects.Pull, error) {
	return []projects.Pull{{Number: 7}}, f.err
}

func (f fakeProjects) Files(string, string) ([]projects.Entry, bool, error) {
	return []projects.Entry{{Name: "app.ts"}}, false, f.err
}

func (f fakeProjects) File(string, string) ([]byte, error) { return []byte("<html>"), f.err }

func (f fakeProjects) Save(_, _ string, content io.Reader) error {
	_, err := io.Copy(io.Discard, content)
	return errors.Join(err, f.err)
}

func (f fakeProjects) Search(_ context.Context, _, text string) ([]projects.Match, bool, error) {
	return []projects.Match{{File: "app.ts", Line: 3, Text: text}}, false, f.err
}
func (f fakeProjects) Changes(context.Context, string) ([]projects.Changes, int, error) {
	return []projects.Changes{{Folder: "/work/shop", Files: 2}}, 3, f.err
}

func (f fakeProjects) ChangesDiff(_ context.Context, _, folder string) (projects.ChangesDiff, error) {
	return projects.ChangesDiff{Text: "diff of " + folder}, f.err
}

func TestAFileIsSent(t *testing.T) {
	for _, tt := range []struct {
		err    error
		size   int
		status int
	}{
		{nil, 10, http.StatusNoContent}, {nil, fileLimit + 1, http.StatusRequestEntityTooLarge},
		{projects.ErrExists, 1, http.StatusConflict}, {projects.ErrBadName, 1, http.StatusBadRequest},
	} {
		rec := httptest.NewRecorder()
		body := strings.NewReader(strings.Repeat("x", tt.size))
		API(Deps{Projects: fakeProjects{tt.err}}).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/projects/shop/file?at=a.txt", body))
		if rec.Code != tt.status {
			t.Errorf("%d bytes with %v: got %d %s", tt.size, tt.err, rec.Code, rec.Body)
		}
	}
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
		{"/api/projects/shop/files?at=web", nil, http.StatusOK, `"name":"app.ts"`},
		{"/api/projects/shop/files", failed, http.StatusInternalServerError, "could not reach the file"},
		{"/api/projects/shop/file?at=a", nil, http.StatusOK, "<html>"},
		{"/api/projects/shop/file?at=.env", projects.ErrNoFile, http.StatusNotFound, "no such file"},
		{"/api/projects/shop/search?for=a%26b", nil, http.StatusOK, `"line":3,"text":"a\u0026b"`},
		{"/api/projects/shop/search", projects.ErrBadSearch, http.StatusBadRequest, "cannot be searched"},
		{"/api/projects/shop/changes", nil, http.StatusOK, `"checkouts":3,"places":[{"folder":"/work/shop","files":2}]`},
		{"/api/projects/shop/changes", projects.ErrUnknown, http.StatusNotFound, "no such project"},
		{"/api/projects/shop/changes/diff?at=/work/shop", nil, http.StatusOK, "diff of /work/shop"},
		{"/api/projects/shop/changes/diff?at=/", projects.ErrNoFile, http.StatusNotFound, "no such file"},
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
