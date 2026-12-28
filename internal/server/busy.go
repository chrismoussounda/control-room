package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/chrismoussounda/control-room/internal/busy"
)

type BusyKeeper interface {
	Read() (busy.State, error)
	Set(busy bool, now time.Time) (busy.State, error)
	Entries() ([]busy.Entry, error)
}

func busyRoutes(mux *http.ServeMux, deps Deps) {
	mux.HandleFunc("GET /api/busy", func(w http.ResponseWriter, r *http.Request) {
		state, err := deps.Busy.Read()
		answerBusy(w, r, state, err)
	})
	mux.HandleFunc("GET /api/absence", func(w http.ResponseWriter, r *http.Request) {
		entries, err := deps.Busy.Entries()
		if err != nil {
			slog.ErrorContext(r.Context(), "read the absence journal", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not read the absence journal"})
			return
		}
		writeJSON(w, http.StatusOK, map[string][]busy.Entry{"entries": entries})
	})
	mux.HandleFunc("PUT /api/busy", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Busy *bool `json:"busy"`
		}
		err := json.NewDecoder(http.MaxBytesReader(w, r.Body, requestBodyLimit)).Decode(&req)
		if err != nil || req.Busy == nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the body does not say whether you are busy"})
			return
		}
		state, err := deps.Busy.Set(*req.Busy, time.Now())
		answerBusy(w, r, state, err)
	})
}

func answerBusy(w http.ResponseWriter, r *http.Request, state busy.State, err error) {
	if err != nil {
		slog.ErrorContext(r.Context(), "keep the busy state", "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not read or change the busy state"})
		return
	}
	writeJSON(w, http.StatusOK, state)
}
