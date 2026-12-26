package hub

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/chrismoussounda/control-room/internal/auth"
	"github.com/chrismoussounda/control-room/internal/store"
)

const (
	relayTimeout      = 15 * time.Second
	relayRequestLimit = 4 << 10
	relayAnswerLimit  = 1 << 20
)

func (h *Hub) machineRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/machines", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string][]Machine{"machines": h.Machines()})
	})
	mux.HandleFunc("POST /api/machines/codes", func(w http.ResponseWriter, r *http.Request) {
		h.issueCode(w, r, auth.PurposeMachine)
	})
	mux.HandleFunc("DELETE /api/machines/{machine}", h.revoke)

	mux.HandleFunc("GET /api/machines/{machine}/profiles", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, "/api/profiles")
	})
	mux.HandleFunc("GET /api/machines/{machine}/terminals", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, "/api/terminals")
	})
	mux.HandleFunc("POST /api/machines/{machine}/terminals", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, "/api/terminals")
	})
	mux.HandleFunc("DELETE /api/machines/{machine}/terminals/{terminal}", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, "/api/terminals/"+url.PathEscape(r.PathValue("terminal")))
	})
}

func (h *Hub) issueCode(w http.ResponseWriter, r *http.Request, purpose string) {
	code, expiresAt, err := h.codes.Issue(r.Context(), purpose)
	if err != nil {
		slog.ErrorContext(r.Context(), "issue a code", "purpose", purpose, "error", err)
		writeError(w, http.StatusInternalServerError, "could not issue a code")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"code": code, "expiresAt": expiresAt})
}

func (h *Hub) revoke(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("machine")
	err := h.store.RemoveMachine(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "unknown machine")
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "revoke a machine", "error", err)
		writeError(w, http.StatusInternalServerError, "could not revoke the machine")
		return
	}
	h.mu.Lock()
	link := h.links[id]
	delete(h.links, id)
	delete(h.machines, id)
	delete(h.sessions, id)
	h.mu.Unlock()
	if link != nil {
		_ = link.Close()
	}
	h.machinesChanged()
	w.WriteHeader(http.StatusNoContent)
}

// relay sends the request to the machine's agent and copies the answer back.
func (h *Hub) relay(w http.ResponseWriter, r *http.Request, agentPath string) {
	link, known := h.link(r.PathValue("machine"))
	if !known {
		writeError(w, http.StatusNotFound, "unknown machine")
		return
	}
	if link == nil {
		writeError(w, http.StatusServiceUnavailable, "machine offline")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), relayTimeout)
	defer cancel()
	// The host is a placeholder: the link's client reaches the agent whatever the name, so the
	// request cannot be steered to another server.
	//nolint:gosec
	req, err := http.NewRequestWithContext(ctx, r.Method, "http://agent"+agentPath,
		http.MaxBytesReader(w, r.Body, relayRequestLimit))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not relay the request")
		return
	}
	if contentType := r.Header.Get("Content-Type"); contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := link.Client().Do(req) //nolint:gosec
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "machine offline")
		return
	}
	defer resp.Body.Close() //nolint:errcheck
	if contentType := resp.Header.Get("Content-Type"); contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, io.LimitReader(resp.Body, relayAnswerLimit))
}
