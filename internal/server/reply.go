package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/chrismoussounda/control-room/internal/reply"
	"github.com/chrismoussounda/control-room/internal/session"
	"github.com/chrismoussounda/control-room/internal/terminal"
)

const replyBodyLimit = 64 << 10

type SessionReplier interface {
	Send(ctx context.Context, sessionID string, req reply.Request) error
}

func replyRoutes(mux *http.ServeMux, deps Deps) {
	mux.HandleFunc("POST /api/sessions/{id}/reply", func(w http.ResponseWriter, r *http.Request) {
		var req reply.Request
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, replyBodyLimit)).Decode(&req); err != nil {
			status := http.StatusBadRequest
			if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
				status = http.StatusRequestEntityTooLarge
			}
			writeJSON(w, status, map[string]string{"error": "the body is not a reply"})
			return
		}
		if err := deps.Reply.Send(r.Context(), r.PathValue("id"), req); err != nil {
			status := replyStatus(err)
			message := err.Error()
			if status == http.StatusInternalServerError {
				slog.ErrorContext(r.Context(), "reply to a session", "error", err)
				message = "could not reply to the session"
			}
			writeJSON(w, status, map[string]string{"error": message})
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

func replyStatus(err error) int {
	switch {
	case errors.Is(err, reply.ErrTyped):
		return http.StatusAccepted
	case errors.Is(err, reply.ErrStuck):
		return http.StatusGatewayTimeout
	case errors.Is(err, reply.ErrInvalid):
		return http.StatusBadRequest
	case errors.Is(err, session.ErrNotOpen), errors.Is(err, terminal.ErrNotFound), errors.Is(err, terminal.ErrExited):
		return http.StatusNotFound
	case errors.Is(err, reply.ErrWaiting), errors.Is(err, reply.ErrAnswered), errors.Is(err, reply.ErrNoTerminal),
		errors.Is(err, reply.ErrStarting), errors.Is(err, reply.ErrNotAtWork):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
