package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/chrismoussounda/control-room/internal/projects"
	"github.com/chrismoussounda/control-room/internal/session"
	"github.com/chrismoussounda/control-room/internal/takeover"
	"github.com/chrismoussounda/control-room/internal/terminal"
)

type PastLister interface {
	Past(ctx context.Context, folder string) ([]session.Past, error)
}

type SessionResumer interface {
	Resume(ctx context.Context, folder, sessionID string, req takeover.ResumeRequest) (info terminal.Info, started bool, err error)
}

func conversationRoutes(mux *http.ServeMux, deps Deps) {
	refuse := func(w http.ResponseWriter, r *http.Request, err error) {
		status, message := http.StatusInternalServerError, "could not reach the conversations"
		switch {
		case errors.Is(err, projects.ErrUnknown), errors.Is(err, session.ErrNoTranscript):
			status, message = http.StatusNotFound, err.Error()
		case errors.Is(err, session.ErrStillOpen):
			status, message = http.StatusConflict, err.Error()
		case errors.Is(err, terminal.ErrInvalidRequest):
			status, message = http.StatusBadRequest, err.Error()
		case errors.Is(err, terminal.ErrTooMany):
			status, message = http.StatusTooManyRequests, err.Error()
		default:
			slog.ErrorContext(r.Context(), "reach the past conversations", "error", err)
		}
		writeJSON(w, status, map[string]string{"error": message})
	}
	mux.HandleFunc("GET /api/projects/{project}/conversations", func(w http.ResponseWriter, r *http.Request) {
		folder, err := deps.Projects.FolderOf(r.PathValue("project"))
		if err != nil {
			refuse(w, r, err)
			return
		}
		past, err := deps.Past.Past(r.Context(), folder)
		if err != nil {
			refuse(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string][]session.Past{"conversations": past})
	})
	mux.HandleFunc("POST /api/projects/{project}/conversations/{id}/resume", func(w http.ResponseWriter, r *http.Request) {
		var req takeover.ResumeRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, requestBodyLimit)).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the body is not a resume request"})
			return
		}
		folder, err := deps.Projects.FolderOf(r.PathValue("project"))
		if err != nil {
			refuse(w, r, err)
			return
		}
		info, started, err := deps.Resumer.Resume(r.Context(), folder, r.PathValue("id"), req)
		if err != nil {
			refuse(w, r, err)
			return
		}
		status := http.StatusOK
		if started {
			status = http.StatusCreated
		}
		writeJSON(w, status, info)
	})
}
