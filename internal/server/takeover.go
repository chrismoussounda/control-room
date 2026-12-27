package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/chrismoussounda/control-room/internal/session"
	"github.com/chrismoussounda/control-room/internal/takeover"
	"github.com/chrismoussounda/control-room/internal/terminal"
)

type SessionTaker interface {
	Take(ctx context.Context, sessionID string, req takeover.Request) (info terminal.Info, moved bool, err error)
}

func takeoverRoutes(mux *http.ServeMux, deps Deps) {
	mux.HandleFunc("POST /api/sessions/{id}/takeover", func(w http.ResponseWriter, r *http.Request) {
		var req takeover.Request
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, requestBodyLimit)).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the body is not a takeover request"})
			return
		}
		info, moved, err := deps.Takeover.Take(r.Context(), r.PathValue("id"), req)
		if err != nil {
			status := takeoverStatus(err)
			message := err.Error()
			if status == http.StatusInternalServerError {
				slog.ErrorContext(r.Context(), "take over a session", "error", err)
				message = "could not take over the session"
			}
			writeJSON(w, status, map[string]string{"error": message})
			return
		}
		if !moved {
			writeJSON(w, http.StatusOK, info)
			return
		}
		writeJSON(w, http.StatusCreated, info)
	})
}

func takeoverStatus(err error) int {
	switch {
	case errors.Is(err, session.ErrNotOpen):
		return http.StatusNotFound
	case errors.Is(err, takeover.ErrAtWork):
		return http.StatusConflict
	case errors.Is(err, session.ErrNotResumable):
		return http.StatusUnprocessableEntity
	case errors.Is(err, terminal.ErrInvalidRequest):
		return http.StatusBadRequest
	case errors.Is(err, terminal.ErrTooMany):
		return http.StatusTooManyRequests
	default:
		return http.StatusInternalServerError
	}
}
