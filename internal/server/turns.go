package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/chrismoussounda/control-room/internal/turns"
)

type TurnBook interface {
	Jobs() ([]turns.Job, error)
	First(ctx context.Context, id string) (found bool, err error)
}

type jobView struct {
	ID      string    `json:"id"`
	What    string    `json:"what"`
	Memory  uint64    `json:"memory"`
	Needs   []string  `json:"needs"`
	Running bool      `json:"running"`
	First   bool      `json:"first"`
	Since   time.Time `json:"since"`
}

func turnRoutes(mux *http.ServeMux, deps Deps) {
	mux.HandleFunc("GET /api/turns", func(w http.ResponseWriter, r *http.Request) {
		jobs, err := deps.Turns.Jobs()
		if err != nil {
			slog.ErrorContext(r.Context(), "list the jobs", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not list the jobs"})
			return
		}
		views := make([]jobView, 0, len(jobs))
		for _, job := range jobs {
			view := jobView{ID: job.ID, What: job.What, Memory: job.Memory, Needs: append([]string{}, job.Needs...), First: job.First, Since: job.AskedAt}
			if job.StartedAt != nil {
				view.Running, view.Since = true, *job.StartedAt
			}
			views = append(views, view)
		}
		writeJSON(w, http.StatusOK, map[string][]jobView{"jobs": views})
	})
	mux.HandleFunc("POST /api/turns/{id}/first", func(w http.ResponseWriter, r *http.Request) {
		found, err := deps.Turns.First(r.Context(), r.PathValue("id"))
		switch {
		case err != nil:
			slog.ErrorContext(r.Context(), "put a job first", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not change the order"})
		case !found:
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "this job no longer waits"})
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	})
}
