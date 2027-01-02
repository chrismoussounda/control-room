package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/chrismoussounda/control-room/internal/session"
)

type MessageReader interface {
	LatestMessages(of session.Conversation) (session.Page, error)
	MessagesAfter(of session.Conversation, at session.Position) (session.Page, error)
	MessagesBefore(of session.Conversation, at session.Position) (session.Page, error)
	WholeMessage(of session.Conversation, transcript, messageID string) (session.Message, error)
	Subagents(ctx context.Context, sessionID string) ([]session.SubagentReport, error)
	Picture(of session.Conversation, transcript, messageID string, index int) (session.Picture, error)
}

func messageRoutes(mux *http.ServeMux, deps Deps) {
	mux.HandleFunc("GET /api/sessions/{id}/images/{message}/{index}", func(w http.ResponseWriter, r *http.Request) {
		index, err := strconv.Atoi(r.PathValue("index"))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the index is not a number"})
			return
		}
		picture, err := deps.Messages.Picture(conversationOf(r), r.URL.Query().Get("transcript"), r.PathValue("message"), index)
		switch {
		case errors.Is(err, session.ErrNoTranscript), errors.Is(err, session.ErrNoPicture):
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		case err != nil:
			slog.ErrorContext(r.Context(), "read a picture of a session", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not read the picture"})
		default:
			w.Header().Set("Content-Type", picture.Type)
			w.Header().Set("X-Content-Type-Options", "nosniff")
			_, _ = w.Write(picture.Data) //nolint:gosec // one of the picture types, which nosniff keeps the browser to
		}
	})
	mux.HandleFunc("GET /api/sessions/{id}/messages/{message}", func(w http.ResponseWriter, r *http.Request) {
		message, err := deps.Messages.WholeMessage(conversationOf(r), r.URL.Query().Get("transcript"), r.PathValue("message"))
		switch {
		case errors.Is(err, session.ErrNoTranscript), errors.Is(err, session.ErrNoMessage):
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		case err != nil:
			slog.ErrorContext(r.Context(), "read a message of a session", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not read the message"})
		default:
			writeJSON(w, http.StatusOK, message)
		}
	})
	mux.HandleFunc("GET /api/sessions/{id}/subagents", func(w http.ResponseWriter, r *http.Request) {
		subagents, err := deps.Messages.Subagents(r.Context(), r.PathValue("id"))
		if err != nil {
			slog.ErrorContext(r.Context(), "list the subagents of a session", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not list the subagents"})
			return
		}
		writeJSON(w, http.StatusOK, map[string][]session.SubagentReport{"subagents": subagents})
	})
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

func conversationOf(r *http.Request) session.Conversation {
	return session.Conversation{Session: r.PathValue("id"), Subagent: r.URL.Query().Get("subagent")}
}

func readMessages(messages MessageReader, r *http.Request) (session.Page, error) {
	of, query := conversationOf(r), r.URL.Query()
	read, offset := messages.MessagesAfter, query.Get("after")
	if query.Has("before") {
		read, offset = messages.MessagesBefore, query.Get("before")
	}
	if offset == "" {
		return messages.LatestMessages(of)
	}
	at, err := strconv.ParseInt(offset, 10, 64)
	if err != nil {
		return session.Page{}, err
	}
	return read(of, session.Position{Transcript: query.Get("transcript"), Offset: at})
}
