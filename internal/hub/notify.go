package hub

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/chrismoussounda/control-room/internal/push"
	"github.com/chrismoussounda/control-room/internal/store"
)

const subscriptionLimit = 4 << 10

type Notifier interface {
	PublicKey() string
	Send(ctx context.Context, message push.Message)
}

func (h *Hub) pushRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/push", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"publicKey": h.notifier.PublicKey()})
	})
	mux.HandleFunc("PUT /api/push/subscription", h.subscribe)
	mux.HandleFunc("DELETE /api/push/subscription", func(w http.ResponseWriter, r *http.Request) {
		if err := h.store.RemoveSubscriptionOf(r.Context(), h.auth.LoginHash(r)); err != nil {
			slog.ErrorContext(r.Context(), "stop the notifications of a device", "error", err)
			writeError(w, http.StatusInternalServerError, "could not stop the notifications")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

func (h *Hub) subscribe(w http.ResponseWriter, r *http.Request) {
	var asked struct {
		Endpoint string `json:"endpoint"`
		Keys     struct {
			P256dh string `json:"p256dh"`
			Auth   string `json:"auth"`
		} `json:"keys"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, subscriptionLimit)).Decode(&asked); err != nil {
		writeError(w, http.StatusBadRequest, "the body is not a push subscription")
		return
	}
	endpoint, err := url.Parse(asked.Endpoint)
	if err != nil || endpoint.Scheme != "https" || endpoint.Host == "" || asked.Keys.P256dh == "" || asked.Keys.Auth == "" {
		writeError(w, http.StatusBadRequest, "the body is not a push subscription")
		return
	}
	subscription := store.Subscription{Endpoint: asked.Endpoint, P256dh: asked.Keys.P256dh, Auth: asked.Keys.Auth}
	if err := h.store.PutSubscription(r.Context(), subscription, h.auth.LoginHash(r)); err != nil {
		slog.ErrorContext(r.Context(), "notify a device", "error", err)
		writeError(w, http.StatusInternalServerError, "could not keep the subscription")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
