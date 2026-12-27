package server

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/chrismoussounda/control-room/internal/session"
)

type MessageReader interface {
	LatestMessages(sessionID string) (session.Page, error)
	MessagesAfter(sessionID string, at session.Position) (session.Page, error)
	MessagesBefore(sessionID string, at session.Position) (session.Page, error)
}

func messageRoutes(mux *http.ServeMux, deps Deps) {
	mux.HandleFunc("GET /api/sessions/{id}/messages", func(w http.ResponseWriter, r *http.Request) {
		page, err := readMessages(deps.Messages, r)
		switch {
		case errors.Is(err, strconv.ErrSyntax), errors.Is(err, strconv.ErrRange):
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the position is not a number"})
		case errors.Is(err, session.ErrNoTranscript):
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		case err != nil:
			slog.ErrorContext(r.Context(), "read the messages of a session", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not read the messages"})
		default:
			writeJSON(w, http.StatusOK, page)
		}
	})
}

func readMessages(messages MessageReader, r *http.Request) (session.Page, error) {
	id, query := r.PathValue("id"), r.URL.Query()
	read, offset := messages.MessagesAfter, query.Get("after")
	if query.Has("before") {
		read, offset = messages.MessagesBefore, query.Get("before")
	}
	if offset == "" {
		return messages.LatestMessages(id)
	}
	at, err := strconv.ParseInt(offset, 10, 64)
	if err != nil {
		return session.Page{}, err
	}
	return read(id, session.Position{Transcript: query.Get("transcript"), Offset: at})
}
