package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/chrismoussounda/control-room/internal/browser"
)

// Shorter than the hub's patience, and than the time after which a space is no longer followed.
const pictureWait = 8 * time.Second

type SharedBrowser interface {
	Spaces(ctx context.Context) ([]browser.Space, error)
	Picture(ctx context.Context, space string, after int64) (browser.Picture, error)
	Act(ctx context.Context, space string, action browser.Action) error
}

type browserAnswer struct {
	Running bool            `json:"running"`
	Spaces  []browser.Space `json:"spaces"`
}

func browserRoutes(mux *http.ServeMux, deps Deps) {
	mux.HandleFunc("GET /api/browser", func(w http.ResponseWriter, r *http.Request) {
		spaces, err := deps.Browser.Spaces(r.Context())
		if errors.Is(err, browser.ErrOff) {
			writeJSON(w, http.StatusOK, browserAnswer{Spaces: []browser.Space{}})
			return
		}
		if err != nil {
			browserFailed(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, browserAnswer{Running: true, Spaces: spaces})
	})

	// A page asks for the next picture once it has shown the last: a slow network gets fewer pictures,
	// never late ones.
	mux.HandleFunc("GET /api/browser/{space}/picture", func(w http.ResponseWriter, r *http.Request) {
		after, _ := strconv.ParseInt(r.URL.Query().Get("after"), 10, 64)
		ctx, cancel := context.WithTimeout(r.Context(), pictureWait)
		defer cancel()
		picture, err := deps.Browser.Picture(ctx, r.PathValue("space"), after)
		if err != nil {
			browserFailed(w, r, err)
			return
		}
		if picture.JPEG == nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"at": picture.At, "jpeg": picture.JPEG})
	})

	mux.HandleFunc("POST /api/browser/{space}/actions", func(w http.ResponseWriter, r *http.Request) {
		var action browser.Action
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, requestBodyLimit)).Decode(&action); err != nil || action.Do == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the body is not an action"})
			return
		}
		if err := deps.Browser.Act(r.Context(), r.PathValue("space"), action); err != nil {
			browserFailed(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

func browserFailed(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, browser.ErrGone):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, browser.ErrNotYours):
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
	case errors.Is(err, browser.ErrOff):
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
	default:
		slog.ErrorContext(r.Context(), "reach the shared browser", "error", err)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "the shared browser failed"})
	}
}
