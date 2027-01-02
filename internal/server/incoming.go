package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/chrismoussounda/control-room/internal/message"
	"github.com/chrismoussounda/control-room/internal/session"
)

const incomingLimit = 1 << 20

type MessageTaker interface {
	Take(ctx context.Context, in message.Incoming) (sessionID string, err error)
}

func incomingRoutes(mux *http.ServeMux, deps Deps) {
	mux.HandleFunc("POST /api/messages", func(w http.ResponseWriter, r *http.Request) {
		var in message.Incoming
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, incomingLimit)).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the body is not a message"})
			return
		}
		to, err := deps.Incoming.Take(r.Context(), in)
		if err == nil {
			writeJSON(w, http.StatusOK, map[string]string{"to": to})
			return
		}
		status, text := incomingStatus(err), err.Error()
		if status == http.StatusInternalServerError {
			slog.ErrorContext(r.Context(), "take a message from another machine", "error", err)
			text = "could not hand the message over"
		}
		writeJSON(w, status, map[string]string{"error": text})
	})
}

func incomingStatus(err error) int {
	switch {
	case errors.Is(err, message.ErrUnconfirmed):
		return http.StatusAccepted
	case errors.Is(err, message.ErrInvalid):
		return http.StatusBadRequest
	case errors.Is(err, message.ErrClosed):
		return http.StatusForbidden
	case errors.Is(err, session.ErrNotOpen):
		return http.StatusNotFound
	case errors.Is(err, session.ErrNoInbox), errors.Is(err, session.ErrSeveral):
		return http.StatusConflict
	case errors.Is(err, message.ErrTooMany):
		return http.StatusTooManyRequests
	default:
		return http.StatusInternalServerError
	}
}
