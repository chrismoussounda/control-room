package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/chrismoussounda/control-room/internal/commands"
	"github.com/chrismoussounda/control-room/internal/session"
)

type CommandBook interface {
	Of(ctx context.Context, sessionID string) ([]commands.Command, error)
}

func commandRoutes(mux *http.ServeMux, deps Deps) {
	mux.HandleFunc("GET /api/sessions/{id}/commands", func(w http.ResponseWriter, r *http.Request) {
		list, err := deps.Commands.Of(r.Context(), r.PathValue("id"))
		if errors.Is(err, session.ErrNotOpen) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		if err != nil {
			slog.ErrorContext(r.Context(), "list the commands of a session", "error", err)
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": "could not list the commands"})
			return
		}
		writeJSON(w, http.StatusOK, map[string][]commands.Command{"commands": list})
	})
}
