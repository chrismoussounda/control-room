package server

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/chrismoussounda/control-room/internal/projects"
)

const fileLimit = 7 << 20

type ProjectBook interface {
	List(ctx context.Context) ([]projects.Project, error)
	FolderOf(name string) (string, error)
	Handoff(name string) (projects.Handoff, error)
	Pulls(ctx context.Context) ([]projects.Pull, error)
	Files(project, folder string) (entries []projects.Entry, cut bool, err error)
	File(project, file string) ([]byte, error)
	Save(project, file string, content io.Reader) error
	Search(ctx context.Context, project, text string) (matches []projects.Match, cut bool, err error)
	Changes(ctx context.Context, project string) (places []projects.Changes, checkouts int, err error)
	ChangesDiff(ctx context.Context, project, folder string) (projects.ChangesDiff, error)
}

func projectRoutes(mux *http.ServeMux, deps Deps) {
	refuseFile := func(w http.ResponseWriter, r *http.Request, err error) {
		status, message := http.StatusInternalServerError, "could not reach the file"
		var tooLarge *http.MaxBytesError
		switch {
		case errors.Is(err, projects.ErrUnknown), errors.Is(err, projects.ErrNoFile):
			status, message = http.StatusNotFound, err.Error()
		case errors.Is(err, projects.ErrExists):
			status, message = http.StatusConflict, err.Error()
		case errors.Is(err, projects.ErrBadName), errors.Is(err, projects.ErrBadSearch):
			status, message = http.StatusBadRequest, err.Error()
		case errors.Is(err, projects.ErrTooBig), errors.As(err, &tooLarge):
			status, message = http.StatusRequestEntityTooLarge, projects.ErrTooBig.Error()
		default:
			slog.ErrorContext(r.Context(), "reach a file", "error", err)
		}
		writeJSON(w, status, map[string]string{"error": message})
	}
	mux.HandleFunc("GET /api/projects/{project}/files", func(w http.ResponseWriter, r *http.Request) {
		entries, cut, err := deps.Projects.Files(r.PathValue("project"), r.URL.Query().Get("at"))
		if err != nil {
			refuseFile(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"entries": entries, "cut": cut})
	})
	mux.HandleFunc("GET /api/projects/{project}/file", func(w http.ResponseWriter, r *http.Request) {
		content, err := deps.Projects.File(r.PathValue("project"), r.URL.Query().Get("at"))
		if err != nil {
			refuseFile(w, r, err)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		_, _ = w.Write(content) //nolint:gosec // never taken for a page
	})
	mux.HandleFunc("POST /api/projects/{project}/file", func(w http.ResponseWriter, r *http.Request) {
		err := deps.Projects.Save(r.PathValue("project"), r.URL.Query().Get("at"), http.MaxBytesReader(w, r.Body, fileLimit))
		if err != nil {
			refuseFile(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /api/projects/{project}/search", func(w http.ResponseWriter, r *http.Request) {
		matches, cut, err := deps.Projects.Search(r.Context(), r.PathValue("project"), r.URL.Query().Get("for"))
		if err != nil {
			refuseFile(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"matches": matches, "cut": cut})
	})
	mux.HandleFunc("GET /api/projects/{project}/changes", func(w http.ResponseWriter, r *http.Request) {
		places, checkouts, err := deps.Projects.Changes(r.Context(), r.PathValue("project"))
		if err != nil {
			refuseFile(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"places": places, "checkouts": checkouts})
	})
	mux.HandleFunc("GET /api/projects/{project}/changes/diff", func(w http.ResponseWriter, r *http.Request) {
		diff, err := deps.Projects.ChangesDiff(r.Context(), r.PathValue("project"), r.URL.Query().Get("at"))
		if err != nil {
			refuseFile(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, diff)
	})
	mux.HandleFunc("GET /api/projects", func(w http.ResponseWriter, r *http.Request) {
		list, err := deps.Projects.List(r.Context())
		if err != nil {
			slog.ErrorContext(r.Context(), "list the projects", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not list the projects"})
			return
		}
		writeJSON(w, http.StatusOK, map[string][]projects.Project{"projects": list})
	})
	mux.HandleFunc("GET /api/projects/{project}/handoff", func(w http.ResponseWriter, r *http.Request) {
		handoff, err := deps.Projects.Handoff(r.PathValue("project"))
		if errors.Is(err, projects.ErrUnknown) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		if err != nil {
			slog.ErrorContext(r.Context(), "read a handoff", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not read the handoff"})
			return
		}
		writeJSON(w, http.StatusOK, handoff)
	})
	mux.HandleFunc("GET /api/pulls", func(w http.ResponseWriter, r *http.Request) {
		pulls, err := deps.Projects.Pulls(r.Context())
		if err != nil {
			slog.ErrorContext(r.Context(), "read the pull requests", "error", err)
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": "could not read the pull requests"})
			return
		}
		writeJSON(w, http.StatusOK, map[string][]projects.Pull{"pulls": pulls})
	})
}
