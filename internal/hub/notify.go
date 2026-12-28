package hub

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/chrismoussounda/control-room/internal/push"
	"github.com/chrismoussounda/control-room/internal/session"
	"github.com/chrismoussounda/control-room/internal/store"
)

const (
	subscriptionLimit = 4 << 10
	// A question answered at once at the keyboard is not worth a buzz in the pocket.
	notifyAfter  = 10 * time.Second
	missingLimit = time.Minute
)

type Notifier interface {
	PublicKey() string
	Send(ctx context.Context, message push.Message)
}

// sessionKey names what waits: a session, or with no pid a request one has made.
type sessionKey struct {
	id  string
	pid int
}

// news is what a device hears of if it still waits after a moment.
type news struct {
	key     sessionKey
	since   time.Time
	message func(machineID, machine string) push.Message
}

type question struct {
	since time.Time
	// missingSince is when the lists stopped holding the session; zero while they do.
	missingSince time.Time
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

// noteWaiting plans a notification for each session or request that has begun to wait since the machine's last
// list. The first list of a machine is only the starting point: its questions may be hours old.
func (h *Hub) noteWaiting(machineID string, list json.RawMessage) {
	if h.notifier == nil {
		return
	}
	var sessions []session.Session
	if json.Unmarshal(list, &sessions) != nil {
		return
	}
	now := h.now()
	noted := make(map[sessionKey]question, len(sessions))
	var begun []news
	h.mu.Lock()
	before, known := h.waiting[machineID]
	listed := make(map[sessionKey]bool, len(sessions))
	for _, s := range sessions {
		key := sessionKey{s.ID, s.PID}
		listed[key] = true
		for _, n := range newsOf(s) {
			if q, planned := before[n.key]; !planned || !q.since.Equal(n.since) {
				begun = append(begun, n)
			}
			noted[n.key] = question{since: n.since}
		}
	}
	// A session is missing from a list while Claude Code rewrites its file: that ends no question.
	for key, q := range before {
		if _, waits := noted[key]; waits || listed[key] {
			continue
		}
		if q.missingSince.IsZero() {
			q.missingSince = now
		}
		if now.Sub(q.missingSince) < missingLimit {
			noted[key] = q
		}
	}
	h.waiting[machineID] = noted
	h.mu.Unlock()
	if !known {
		return
	}
	for _, n := range begun {
		time.AfterFunc(h.notifyAfter, func() { h.notifyIfStillWaiting(machineID, n) })
	}
}

func newsOf(s session.Session) []news {
	var list []news
	if s.Status == session.StatusWaiting {
		list = append(list, news{sessionKey{s.ID, s.PID}, s.StatusSince, func(machineID, machine string) push.Message {
			return waitingMessage(machineID, machine, s)
		}})
	}
	for _, ask := range s.Asks {
		list = append(list, news{sessionKey{id: ask.ID}, ask.AskedAt, func(machineID, machine string) push.Message {
			return push.Message{
				Title: ask.Project + " · " + machine, Body: ask.Action + ": " + ask.Title, Tag: ask.ID,
				Path: "/machines/" + url.PathEscape(machineID) + "/approvals/" + url.PathEscape(ask.ID),
			}
		}})
	}
	return list
}

func (h *Hub) notifyIfStillWaiting(machineID string, n news) {
	if h.ctx.Err() != nil {
		return
	}
	h.mu.Lock()
	machine := h.machines[machineID].Name
	_, linked := h.sessions[machineID]
	q, waiting := h.waiting[machineID][n.key]
	waiting = waiting && q.since.Equal(n.since)
	here := linked && q.missingSince.IsZero()
	if waiting && !here {
		// The list that holds the session again plans it again.
		delete(h.waiting[machineID], n.key)
	}
	h.mu.Unlock()
	if waiting && here {
		h.notifier.Send(h.ctx, n.message(machineID, machine))
	}
}

func waitingMessage(machineID, machine string, s session.Session) push.Message {
	name := s.Name
	if name == "" {
		name = path.Base(strings.ReplaceAll(s.Cwd, `\`, "/"))
	}
	message := push.Message{Title: name + " · " + machine, Body: s.WaitingFor, Tag: s.ID}
	if message.Body == "" {
		message.Body = s.Cwd
	}
	message.Path = "/machines/" + url.PathEscape(machineID)
	if s.TerminalID != "" {
		message.Path += "/terminals/" + url.PathEscape(s.TerminalID)
	} else {
		message.Path += "/sessions/" + url.PathEscape(s.ID)
	}
	return message
}
