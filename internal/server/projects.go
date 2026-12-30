package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/chrismoussounda/control-room/internal/projects"
)

type ProjectBook interface {
	List(ctx context.Context) ([]projects.Project, error)
	Handoff(name string) (projects.Handoff, error)
	Pulls(ctx context.Context) ([]projects.Pull, error)
}

func projectRoutes(mux *http.ServeMux, deps Deps) {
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
