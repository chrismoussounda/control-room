package hub

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/chrismoussounda/control-room/internal/auth"
	"github.com/chrismoussounda/control-room/internal/message"
	"github.com/chrismoussounda/control-room/internal/store"
)

func (h *Hub) machineOf(w http.ResponseWriter, r *http.Request) (store.Machine, bool) {
	token, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !found {
		writeError(w, http.StatusUnauthorized, "a machine token is required")
		return store.Machine{}, false
	}
	machine, err := h.store.MachineByToken(r.Context(), auth.HashToken(token))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusUnauthorized, "unknown machine token")
		return store.Machine{}, false
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "find the machine of a token", "error", err)
		writeError(w, http.StatusInternalServerError, "could not check the machine token")
		return store.Machine{}, false
	}
	return machine, true
}

// A text of 100 KB can be much longer once written as JSON.
const messageLimit = 1 << 20

func (h *Hub) passMessage(w http.ResponseWriter, r *http.Request) {
	sender, ok := h.machineOf(w, r)
	if !ok {
		return
	}
	var in message.Incoming
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, messageLimit)).Decode(&in); err != nil {
		if tooLarge := new(http.MaxBytesError); errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, "the message is too long")
			return
		}
		writeError(w, http.StatusBadRequest, "the body is not a message")
		return
	}
	target, err := h.machineNamed(r.PathValue("machine"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	link, _ := h.link(target.ID)
	if link == nil {
		writeError(w, http.StatusServiceUnavailable, "machine offline")
		return
	}
	in.Machine, in.MachineID = sender.Name, sender.ID
	body, err := json.Marshal(in)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not pass the message")
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), relayTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://agent/api/messages", bytes.NewReader(body))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not pass the message")
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := link.Client().Do(req)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "machine offline")
		return
	}
	defer resp.Body.Close() //nolint:errcheck
	if resp.StatusCode < http.StatusMultipleChoices {
		h.recordNamed(r, store.KindMessageSent, sender.Name, in.Name+" → "+target.Name+"/"+in.To)
	}
	w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, io.LimitReader(resp.Body, relayAnswerLimit))
}

func (h *Hub) machineNamed(name string) (store.Machine, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var found []store.Machine
	for _, m := range h.machines {
		if m.ID == name {
			return m, nil
		}
		if strings.EqualFold(m.Name, name) {
			found = append(found, m)
		}
	}
	switch len(found) {
	case 0:
		return store.Machine{}, message.ErrUnknownMachine
	case 1:
		return found[0], nil
	}
	return store.Machine{}, errors.New("several machines have this name")
}
