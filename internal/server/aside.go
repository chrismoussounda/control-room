package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/chrismoussounda/control-room/internal/aside"
	"github.com/chrismoussounda/control-room/internal/session"
)

type SideQuestions interface {
	Ask(ctx context.Context, sessionID, question string) (aside.Exchange, error)
	All(sessionID string) []aside.Exchange
}

func asideRoutes(mux *http.ServeMux, deps Deps) {
	refuse := func(w http.ResponseWriter, r *http.Request, err error) {
		status, text := http.StatusInternalServerError, "could not ask the side question"
		switch {
		case errors.Is(err, aside.ErrInvalid):
			status, text = http.StatusBadRequest, err.Error()
		case errors.Is(err, session.ErrNotOpen):
			status, text = http.StatusNotFound, err.Error()
		case errors.Is(err, aside.ErrStillOne), errors.Is(err, session.ErrNotResumable):
			status, text = http.StatusConflict, err.Error()
		default:
			slog.ErrorContext(r.Context(), "ask a side question", "error", err)
		}
		writeJSON(w, status, map[string]string{"error": text})
	}
	mux.HandleFunc("GET /api/sessions/{id}/aside", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string][]aside.Exchange{"exchanges": deps.Aside.All(r.PathValue("id"))})
	})
	mux.HandleFunc("POST /api/sessions/{id}/aside", func(w http.ResponseWriter, r *http.Request) {
		var asked struct {
			Question string `json:"question"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, replyBodyLimit)).Decode(&asked); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the body is not a question"})
			return
		}
		exchange, err := deps.Aside.Ask(r.Context(), r.PathValue("id"), asked.Question)
		if err != nil {
			refuse(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, exchange)
	})
}
