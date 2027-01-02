package server

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/chrismoussounda/control-room/internal/limits"
)

type usageAnswer struct {
	limits.SessionUse
	Limits limits.Limits `json:"limits"`
}

func usageRoutes(mux *http.ServeMux, deps Deps) {
	mux.HandleFunc("GET /api/sessions/{id}/usage", func(w http.ResponseWriter, r *http.Request) {
		use, err := deps.Usage(r.PathValue("id"))
		if errors.Is(err, limits.ErrNoUse) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		if err != nil {
			slog.ErrorContext(r.Context(), "read the use of a session", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not read what the session uses"})
			return
		}
		known, err := deps.Limits(use.Profile)
		if err != nil {
			slog.ErrorContext(r.Context(), "read the limits", "profile", use.Profile, "error", err)
		}
		writeJSON(w, http.StatusOK, usageAnswer{SessionUse: use, Limits: known})
	})
}
