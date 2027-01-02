package hub

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/chrismoussounda/control-room/internal/store"
)

const sendTimeout = 10 * time.Minute

func (h *Hub) fileRoutes(mux *http.ServeMux) {
	path := func(r *http.Request, end string) string {
		return "/api/projects/" + url.PathEscape(r.PathValue("project")) + end + "?" + url.Values{"at": {r.URL.Query().Get("at")}}.Encode()
	}
	mux.HandleFunc("GET /api/machines/{machine}/projects/{project}/files", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, path(r, "/files"))
	})
	mux.HandleFunc("GET /api/machines/{machine}/projects/{project}/search", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, "/api/projects/"+url.PathEscape(r.PathValue("project"))+"/search?"+url.Values{"for": {r.URL.Query().Get("for")}}.Encode())
	})
	mux.HandleFunc("GET /api/machines/{machine}/projects/{project}/changes", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, path(r, "/changes"))
	})
	mux.HandleFunc("GET /api/machines/{machine}/projects/{project}/changes/diff", func(w http.ResponseWriter, r *http.Request) {
		h.relayWhole(w, r, "", path(r, "/changes/diff"))
	})
	mux.HandleFunc("GET /api/machines/{machine}/projects/{project}/file", func(w http.ResponseWriter, r *http.Request) {
		// A page of a project opened at this address would act for the user.
		w.Header().Set("Content-Disposition", "attachment")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "sandbox")
		h.relayWhole(w, r, "", path(r, "/file"))
	})
	mux.HandleFunc("POST /api/machines/{machine}/projects/{project}/file", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), sendTimeout)
		defer cancel()
		if err := http.NewResponseController(w).SetReadDeadline(time.Now().Add(sendTimeout)); err != nil {
			slog.WarnContext(r.Context(), "give a file more time", "error", err)
		}
		if err := http.NewResponseController(w).SetWriteDeadline(time.Now().Add(sendTimeout + relayTimeout)); err != nil {
			slog.WarnContext(r.Context(), "give a file more time", "error", err)
		}
		status, _, _ := h.relayUpTo(ctx, relaySizes{ask: relayWholeLimit, answer: relayAnswerLimit}, w, r, "", path(r, "/file"))
		if status == http.StatusNoContent {
			h.record(r, store.KindFileSent, r.PathValue("machine"), r.PathValue("project")+"/"+r.URL.Query().Get("at"))
		}
	})
}
