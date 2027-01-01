package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/chrismoussounda/control-room/internal/questions"
)

type QuestionBook interface {
	Of(session string) (questions.Request, error)
	Answer(ctx context.Context, session, id string, answers map[string]string) error
}

type questionView struct {
	ID        string               `json:"id"`
	Questions []questions.Question `json:"questions"`
}

func questionRoutes(mux *http.ServeMux, deps Deps) {
	refuse := func(w http.ResponseWriter, r *http.Request, err error) {
		status, message := http.StatusInternalServerError, "could not reach the question"
		switch {
		case errors.Is(err, questions.ErrGone):
			status, message = http.StatusNotFound, err.Error()
		case errors.Is(err, questions.ErrInvalid):
			status, message = http.StatusBadRequest, err.Error()
		default:
			slog.ErrorContext(r.Context(), "reach a question", "error", err)
		}
		writeJSON(w, status, map[string]string{"error": message})
	}
	mux.HandleFunc("GET /api/sessions/{id}/questions", func(w http.ResponseWriter, r *http.Request) {
		request, err := deps.Questions.Of(r.PathValue("id"))
		if err != nil {
			refuse(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, questionView{request.ID, request.Questions})
	})
	mux.HandleFunc("POST /api/sessions/{id}/questions/{question}", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Answers map[string]string `json:"answers"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, replyBodyLimit)).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the body is not an answer"})
			return
		}
		if err := deps.Questions.Answer(r.Context(), r.PathValue("id"), r.PathValue("question"), body.Answers); err != nil {
			refuse(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}
