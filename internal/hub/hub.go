// Package hub is the one place browsers talk to: it knows the machines, holds the link each agent
// opens towards it and relays the agent's API over that link.
package hub

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"sort"
	"sync"
	"time"

	"github.com/chrismoussounda/control-room/internal/auth"
	"github.com/chrismoussounda/control-room/internal/relay"
	"github.com/chrismoussounda/control-room/internal/store"
)

type Machine struct {
	store.Machine
	Online bool `json:"online"`
}

type Config struct {
	Store *store.Store
	Codes *auth.Codes
	Auth  *auth.Service
	Now   func() time.Time
	// URL is the address people type to reach the hub.
	URL *url.URL
	// Web serves the app's pages; nil leaves the hub with its API only.
	Web http.Handler
	// Notifier tells the owner's devices about a session that waits; nil sends nothing.
	Notifier Notifier
}

type Hub struct {
	ctx   context.Context
	store *store.Store
	codes *auth.Codes
	auth  *auth.Service
	now   func() time.Time
	url   *url.URL
	web   http.Handler

	notifier    Notifier
	notifyAfter time.Duration
	pingEvery   time.Duration
	inputLimit  int

	mu       sync.Mutex
	machines map[string]store.Machine
	links    map[string]*relay.Link
	sessions map[string]json.RawMessage
	// titles names the terminals opened through the hub, by machine, for the journal. They outlive
	// a link that drops, as the terminals do.
	titles map[string]map[string]string
	// waiting keeps the questions already planned or sent, by machine, across links: a question asked while
	// the link was down is still news.
	waiting map[string]map[sessionKey]question
	pages   map[*page]struct{}
	linked  sync.WaitGroup
}

// New loads the machines; links opened later live until ctx ends.
func New(ctx context.Context, cfg Config) (*Hub, error) {
	known, err := cfg.Store.Machines(ctx)
	if err != nil {
		return nil, err
	}
	h := &Hub{
		ctx:         ctx,
		store:       cfg.Store,
		codes:       cfg.Codes,
		auth:        cfg.Auth,
		now:         cfg.Now,
		url:         cfg.URL,
		web:         cfg.Web,
		notifier:    cfg.Notifier,
		notifyAfter: notifyAfter,
		pingEvery:   pagePingEvery,
		inputLimit:  channelInputLimit,
		machines:    make(map[string]store.Machine, len(known)),
		links:       map[string]*relay.Link{},
		sessions:    map[string]json.RawMessage{},
		titles:      map[string]map[string]string{},
		waiting:     map[string]map[sessionKey]question{},
		pages:       map[*page]struct{}{},
	}
	for _, m := range known {
		h.machines[m.ID] = m
	}
	cfg.Auth.OnLogout(h.dropPages)
	return h, nil
}

// Wait returns once every link has been let go, after the hub's context has ended: until then the
// store is still written to.
func (h *Hub) Wait() {
	h.linked.Wait()
}

func (h *Hub) Machines() []Machine {
	h.mu.Lock()
	defer h.mu.Unlock()
	list := make([]Machine, 0, len(h.machines))
	for id, m := range h.machines {
		_, online := h.links[id]
		list = append(list, Machine{Machine: m, Online: online})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Name != list[j].Name {
			return list[i].Name < list[j].Name
		}
		return list[i].ID < list[j].ID
	})
	return list
}

func (h *Hub) link(machineID string) (link *relay.Link, known bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	_, known = h.machines[machineID]
	return h.links[machineID], known
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
