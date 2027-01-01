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
	Mode(ctx context.Context, sessionID string) (reply.Mode, error)
	NextMode(ctx context.Context, sessionID string) (reply.Mode, error)
	Dialog(ctx context.Context, sessionID string) (reply.Dialog, error)
	Ask(ctx context.Context, sessionID, question string) error
	Aside(ctx context.Context, sessionID string) (reply.Aside, error)
	CloseAside(ctx context.Context, sessionID string) error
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
			refuseReply(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	answer := func(mode func(ctx context.Context, sessionID string) (reply.Mode, error)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			now, err := mode(r.Context(), r.PathValue("id"))
			if err != nil {
				refuseReply(w, r, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]reply.Mode{"mode": now})
		}
	}
	mux.HandleFunc("GET /api/sessions/{id}/aside", func(w http.ResponseWriter, r *http.Request) {
		aside, err := deps.Reply.Aside(r.Context(), r.PathValue("id"))
		if err != nil {
			refuseReply(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, aside)
	})
	done := func(w http.ResponseWriter, r *http.Request, err error) {
		if err != nil {
			refuseReply(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
	mux.HandleFunc("POST /api/sessions/{id}/aside", func(w http.ResponseWriter, r *http.Request) {
		var asked struct {
			Question string `json:"question"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, replyBodyLimit)).Decode(&asked); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the body is not a question"})
			return
		}
		done(w, r, deps.Reply.Ask(r.Context(), r.PathValue("id"), asked.Question))
	})
	mux.HandleFunc("DELETE /api/sessions/{id}/aside", func(w http.ResponseWriter, r *http.Request) {
		done(w, r, deps.Reply.CloseAside(r.Context(), r.PathValue("id")))
	})
	mux.HandleFunc("GET /api/sessions/{id}/dialog", func(w http.ResponseWriter, r *http.Request) {
		dialog, err := deps.Reply.Dialog(r.Context(), r.PathValue("id"))
		if err != nil {
			refuseReply(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, dialog)
	})
	mux.HandleFunc("GET /api/sessions/{id}/mode", func(w http.ResponseWriter, r *http.Request) { answer(deps.Reply.Mode)(w, r) })
	mux.HandleFunc("POST /api/sessions/{id}/mode", func(w http.ResponseWriter, r *http.Request) { answer(deps.Reply.NextMode)(w, r) })
}

func refuseReply(w http.ResponseWriter, r *http.Request, err error) {
	status := replyStatus(err)
	message := err.Error()
	if status == http.StatusInternalServerError {
		slog.ErrorContext(r.Context(), "reply to a session", "error", err)
		message = "could not reply to the session"
	}
	writeJSON(w, status, map[string]string{"error": message})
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
		errors.Is(err, reply.ErrStarting), errors.Is(err, reply.ErrNotAtWork), errors.Is(err, reply.ErrNoMode), errors.Is(err, reply.ErrNoDialog), errors.Is(err, reply.ErrNoAside):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
