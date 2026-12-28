package server

import (
	"errors"
	"log/slog"
	"net/http"
)

func loadRoutes(mux *http.ServeMux, deps Deps) {
	mux.HandleFunc("GET /api/load", func(w http.ResponseWriter, r *http.Request) {
		measured, err := deps.Load(r.Context())
		switch {
		case errors.Is(err, errors.ErrUnsupported):
			writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "this machine cannot be measured"})
		case err != nil:
			slog.ErrorContext(r.Context(), "measure the machine", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not measure the machine"})
		default:
			writeJSON(w, http.StatusOK, measured)
		}
	})
}
