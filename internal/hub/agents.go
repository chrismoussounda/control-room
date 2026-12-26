package hub

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/chrismoussounda/control-room/internal/auth"
	"github.com/chrismoussounda/control-room/internal/relay"
	"github.com/chrismoussounda/control-room/internal/store"
)

const (
	enrolBodyLimit   = 1 << 10
	machineNameLimit = 64
	seenLimit        = 5 * time.Second
)

type enrolRequest struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type enrolResponse struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Token string `json:"token"`
}

func (h *Hub) agentRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/agents/enrol", h.enrol)
	mux.HandleFunc("GET /api/agents/connect", h.connect)
}

func (h *Hub) enrol(w http.ResponseWriter, r *http.Request) {
	var req enrolRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, enrolBodyLimit)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "the body is not an enrolment request")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || utf8.RuneCountInString(name) > machineNameLimit {
		writeError(w, http.StatusBadRequest, "the machine name must have 1 to 64 characters")
		return
	}
	err := h.codes.Spend(r.Context(), auth.PurposeMachine, req.Code)
	switch {
	case errors.Is(err, auth.ErrBadCode):
		writeError(w, http.StatusForbidden, err.Error())
		return
	case errors.Is(err, auth.ErrTooManyTries):
		writeError(w, http.StatusTooManyRequests, err.Error())
		return
	case err != nil:
		slog.ErrorContext(r.Context(), "spend an enrolment code", "error", err)
		writeError(w, http.StatusInternalServerError, "could not enrol the machine")
		return
	}

	id := make([]byte, 8)
	_, _ = rand.Read(id)
	token, tokenHash := auth.NewToken()
	machine := store.Machine{ID: hex.EncodeToString(id), Name: name, CreatedAt: h.now().UTC().Truncate(time.Second)}
	if err := h.store.AddMachine(context.WithoutCancel(r.Context()), machine, tokenHash); err != nil {
		slog.ErrorContext(r.Context(), "enrol a machine", "error", err)
		writeError(w, http.StatusInternalServerError, "could not enrol the machine")
		return
	}
	h.mu.Lock()
	h.machines[machine.ID] = machine
	h.mu.Unlock()
	h.machinesChanged()
	// A page waits for the session list of every machine it is shown, even an empty one.
	h.publish(func(p *page) { p.sessionsChanged(machine.ID) })
	h.recordNamed(r, store.KindMachineEnrolled, machine.Name, "")
	writeJSON(w, http.StatusCreated, enrolResponse{ID: machine.ID, Name: machine.Name, Token: token})
}

func (h *Hub) connect(w http.ResponseWriter, r *http.Request) {
	h.linked.Add(1)
	defer h.linked.Done()
	token, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !found {
		writeError(w, http.StatusUnauthorized, "a machine token is required")
		return
	}
	machine, err := h.store.MachineByToken(r.Context(), auth.HashToken(token))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusUnauthorized, "unknown machine token")
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "find the machine of a token", "error", err)
		writeError(w, http.StatusInternalServerError, "could not check the machine token")
		return
	}
	conn, err := relay.Accept(h.ctx, w, r)
	if err != nil {
		return
	}
	link, err := relay.NewLink(conn)
	if err != nil {
		_ = conn.Close()
		return
	}
	defer link.Close() //nolint:errcheck
	if !h.attach(machine.ID, link) {
		return
	}
	defer h.detach(machine.ID, link)
	select {
	case <-link.Done():
	case <-h.ctx.Done():
	}
}

// attach makes link the machine's link; an agent that comes back before its old link is seen as
// dead takes its place.
func (h *Hub) attach(machineID string, link *relay.Link) bool {
	h.mu.Lock()
	if _, known := h.machines[machineID]; !known {
		h.mu.Unlock()
		return false
	}
	previous := h.links[machineID]
	h.links[machineID] = link
	h.mu.Unlock()
	if previous != nil {
		_ = previous.Close()
	}
	h.seen(machineID)
	h.machinesChanged()
	go h.watchSessions(machineID, link)
	return true
}

func (h *Hub) detach(machineID string, link *relay.Link) {
	h.mu.Lock()
	current := h.links[machineID] == link
	if current {
		delete(h.links, machineID)
		delete(h.sessions, machineID)
	}
	h.mu.Unlock()
	if current {
		h.seen(machineID)
		h.machinesChanged()
		h.publish(func(p *page) { p.sessionsChanged(machineID) })
	}
}

func (h *Hub) seen(machineID string) {
	at := h.now().UTC().Truncate(time.Second)
	// A link also drops because the hub stops, and that time must be kept too.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(h.ctx), seenLimit)
	defer cancel()
	if err := h.store.TouchMachine(ctx, machineID, at); err != nil {
		if !errors.Is(err, store.ErrNotFound) {
			slog.Error("mark a machine as seen", "machine", machineID, "error", err)
		}
		return
	}
	h.mu.Lock()
	if m, known := h.machines[machineID]; known {
		m.LastSeenAt = &at
		h.machines[machineID] = m
	}
	h.mu.Unlock()
}
