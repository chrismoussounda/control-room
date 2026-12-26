package hub

import (
	"bytes"
	"context"
	"encoding/json"
	"time"

	"github.com/coder/websocket"

	"github.com/chrismoussounda/control-room/internal/relay"
)

const (
	sessionFrameLimit = 4 << 20
	feedRetry         = time.Second
)

var noSessions = json.RawMessage("[]")

// watchSessions keeps the machine's session list as its agent publishes it, for as long as link lives.
func (h *Hub) watchSessions(machineID string, link *relay.Link) {
	ctx, cancel := context.WithCancel(h.ctx)
	defer cancel()
	go func() {
		select {
		case <-link.Done():
			cancel()
		case <-ctx.Done():
		}
	}()
	for ctx.Err() == nil {
		h.readSessions(ctx, machineID, link)
		select {
		case <-ctx.Done():
		case <-time.After(feedRetry):
		}
	}
}

func (h *Hub) readSessions(ctx context.Context, machineID string, link *relay.Link) {
	//nolint:bodyclose // websocket.Dial closes the response body itself
	conn, _, err := websocket.Dial(ctx, "ws://agent/api/sessions/stream", &websocket.DialOptions{HTTPClient: link.Client()})
	if err != nil {
		return
	}
	defer conn.CloseNow() //nolint:errcheck
	conn.SetReadLimit(sessionFrameLimit)
	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return
		}
		var frame struct {
			Sessions json.RawMessage `json:"sessions"`
		}
		if json.Unmarshal(data, &frame) != nil || len(frame.Sessions) == 0 {
			continue
		}
		h.setSessions(machineID, link, frame.Sessions)
	}
}

func (h *Hub) setSessions(machineID string, link *relay.Link, sessions json.RawMessage) {
	h.mu.Lock()
	// A list read on a link that has been replaced or dropped is stale.
	current := h.links[machineID] == link
	if current {
		h.sessions[machineID] = sessions
	}
	h.mu.Unlock()
	if current {
		h.noteWaiting(machineID, sessions)
		h.publish(func(p *page) { p.sessionsChanged(machineID) })
	}
}

func (h *Hub) sessionsOf(machineID string) json.RawMessage {
	h.mu.Lock()
	defer h.mu.Unlock()
	if sessions, known := h.sessions[machineID]; known {
		return sessions
	}
	return noSessions
}

func (h *Hub) publish(mark func(*page)) {
	h.mu.Lock()
	pages := make([]*page, 0, len(h.pages))
	for p := range h.pages {
		pages = append(pages, p)
	}
	h.mu.Unlock()
	for _, p := range pages {
		mark(p)
	}
}

func (h *Hub) machinesChanged() {
	h.publish(func(p *page) { p.machinesChanged() })
}

// dropPages hangs up the pages opened with a login that has just been closed.
func (h *Hub) dropPages(login []byte) {
	h.publish(func(p *page) {
		if bytes.Equal(p.login, login) {
			p.cancel()
		}
	})
}
