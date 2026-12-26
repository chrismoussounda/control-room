package hub

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
)

const (
	channelHeader     = 4
	pageFrameLimit    = channelHeader + 64<<10
	agentFrameLimit   = 2 << 20
	pageWriteLimit    = 10 * time.Second
	pagePingEvery     = 15 * time.Second
	pageChunk         = 32 << 10
	agentDialLimit    = 15 * time.Second
	channelsPerPage   = 32
	channelInputLimit = 16 << 20

	closedExited = "exited"
	closedRetry  = "retry"
	closedGone   = "gone"
)

// page is one browser page on the shared channel: it is told about the machines and their sessions
// as they change and reaches any number of terminals, each on a numbered channel.
type page struct {
	hub    *Hub
	conn   *websocket.Conn
	login  []byte
	ctx    context.Context
	cancel context.CancelFunc
	wake   chan struct{}

	mu       sync.Mutex
	machines bool
	sessions map[string]bool
	channels map[uint32]*bridge
}

type bridge struct {
	cancel context.CancelFunc
	input  *inputQueue
	// byPage tells a channel the page closed, which gets no answer, from one that failed.
	byPage atomic.Bool
}

type inbound struct {
	kind websocket.MessageType
	data []byte
}

type pageMessage struct {
	Type     string          `json:"type"`
	Channel  uint32          `json:"channel"`
	Machine  string          `json:"machine,omitempty"`
	Terminal string          `json:"terminal,omitempty"`
	Message  json.RawMessage `json:"message,omitempty"`
	Reason   string          `json:"reason,omitempty"`
}

func (h *Hub) channel(w http.ResponseWriter, r *http.Request) {
	// A WebSocket is not covered by the browser's same-origin rule: Accept refuses an Origin that is
	// neither the request's host nor the hub's own address.
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{h.url.Host}})
	if err != nil {
		return
	}
	defer conn.CloseNow() //nolint:errcheck
	conn.SetReadLimit(pageFrameLimit)
	ctx, cancel := context.WithCancel(h.ctx)
	defer cancel()
	p := &page{
		hub:      h,
		conn:     conn,
		login:    h.auth.LoginHash(r),
		ctx:      ctx,
		cancel:   cancel,
		wake:     make(chan struct{}, 1),
		machines: true,
		sessions: map[string]bool{},
		channels: map[uint32]*bridge{},
	}
	for _, m := range h.Machines() {
		p.sessions[m.ID] = true
	}
	p.wake <- struct{}{}

	h.mu.Lock()
	h.pages[p] = struct{}{}
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		delete(h.pages, p)
		h.mu.Unlock()
	}()

	go p.writeState()
	go p.ping()
	p.read()
}

func (p *page) machinesChanged() {
	p.mu.Lock()
	p.machines = true
	p.mu.Unlock()
	p.wakeUp()
}

func (p *page) sessionsChanged(machineID string) {
	p.mu.Lock()
	p.sessions[machineID] = true
	p.mu.Unlock()
	p.wakeUp()
}

func (p *page) wakeUp() {
	select {
	case p.wake <- struct{}{}:
	default:
	}
}

// writeState sends what changed since its last pass, so a slow page gets the newest lists and not
// every one in between.
func (p *page) writeState() {
	defer p.cancel()
	for {
		select {
		case <-p.ctx.Done():
			return
		case <-p.wake:
		}
		p.mu.Lock()
		machines := p.machines
		sessions := p.sessions
		p.machines = false
		p.sessions = map[string]bool{}
		p.mu.Unlock()

		if machines && p.writeJSON(map[string]any{"type": "machines", "machines": p.hub.Machines()}) != nil {
			return
		}
		for machineID := range sessions {
			frame := map[string]any{"type": "sessions", "machine": machineID, "sessions": p.hub.sessionsOf(machineID)}
			if p.writeJSON(frame) != nil {
				return
			}
		}
	}
}

func (p *page) ping() {
	defer p.cancel()
	ticker := time.NewTicker(p.hub.pingEvery)
	defer ticker.Stop()
	for {
		select {
		case <-p.ctx.Done():
			return
		case <-ticker.C:
		}
		// A page cannot see pings: this frame is how it knows that the hub is still there.
		if p.writeJSON(map[string]string{"type": "alive"}) != nil {
			return
		}
		ctx, cancel := context.WithTimeout(p.ctx, pageWriteLimit)
		err := p.conn.Ping(ctx)
		cancel()
		if err != nil {
			return
		}
		// The login was checked when the page connected; it may have run out since.
		if valid, err := p.hub.auth.LoginValid(p.ctx, p.login); err == nil && !valid {
			return
		}
	}
}

func (p *page) read() {
	for {
		kind, data, err := p.conn.Read(p.ctx)
		if err != nil {
			return
		}
		if kind == websocket.MessageBinary {
			if len(data) < channelHeader {
				continue
			}
			p.forward(binary.BigEndian.Uint32(data), inbound{kind: websocket.MessageBinary, data: data[channelHeader:]})
			continue
		}
		var msg pageMessage
		if json.Unmarshal(data, &msg) != nil {
			continue
		}
		switch msg.Type {
		case "open":
			p.open(msg)
		case "close":
			p.close(msg.Channel)
		case "control":
			if len(msg.Message) > 0 {
				p.forward(msg.Channel, inbound{kind: websocket.MessageText, data: msg.Message})
			}
		}
	}
}

func (p *page) forward(channel uint32, in inbound) {
	p.mu.Lock()
	b := p.channels[channel]
	p.mu.Unlock()
	if b == nil {
		return
	}
	// The page's one reader must not wait on a terminal that is slow to take input: the other
	// terminals and the pings share it. Past the limit the page has to open the channel again.
	if !b.input.push(in) {
		b.cancel()
	}
}

func (p *page) open(msg pageMessage) {
	p.close(msg.Channel)
	ctx, cancel := context.WithCancel(p.ctx)
	b := &bridge{cancel: cancel, input: newInputQueue(p.hub.inputLimit)}
	p.mu.Lock()
	full := len(p.channels) >= channelsPerPage
	if !full {
		p.channels[msg.Channel] = b
	}
	p.mu.Unlock()
	if full {
		cancel()
		_ = p.writeJSON(pageMessage{Type: "closed", Channel: msg.Channel, Reason: closedGone})
		return
	}
	go func() {
		reason := p.run(ctx, b, msg)
		// A channel the page closed itself gets no answer: the page has already forgotten its number.
		stopped := b.byPage.Load() || p.ctx.Err() != nil
		cancel()
		p.mu.Lock()
		if p.channels[msg.Channel] == b {
			delete(p.channels, msg.Channel)
		}
		p.mu.Unlock()
		if !stopped {
			_ = p.writeJSON(pageMessage{Type: "closed", Channel: msg.Channel, Reason: reason})
		}
	}()
}

func (p *page) close(channel uint32) {
	p.mu.Lock()
	b := p.channels[channel]
	delete(p.channels, channel)
	p.mu.Unlock()
	if b != nil {
		b.byPage.Store(true)
		b.cancel()
	}
}

// run carries one terminal between the page and its machine and returns why it ended.
func (p *page) run(ctx context.Context, b *bridge, msg pageMessage) string {
	link, known := p.hub.link(msg.Machine)
	if !known {
		return closedGone
	}
	if link == nil {
		return closedRetry
	}
	target := "ws://agent/api/terminals/" + url.PathEscape(msg.Terminal) + "/stream"
	dialCtx, dialed := context.WithTimeout(ctx, agentDialLimit)
	//nolint:bodyclose // websocket.Dial closes the response body itself
	agent, resp, err := websocket.Dial(dialCtx, target, &websocket.DialOptions{HTTPClient: link.Client()})
	dialed()
	if err != nil {
		if resp != nil && resp.StatusCode == http.StatusNotFound {
			return closedGone
		}
		return closedRetry
	}
	defer agent.CloseNow() //nolint:errcheck
	agent.SetReadLimit(agentFrameLimit)

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-b.input.ready:
			}
			for in, any := b.input.pop(); any; in, any = b.input.pop() {
				// No time limit: a program may be busy for long before it reads what was typed.
				if agent.Write(ctx, in.kind, in.data) != nil {
					b.cancel()
					return
				}
			}
		}
	}()

	exited := false
	for {
		kind, data, err := agent.Read(ctx)
		if err != nil {
			if exited {
				return closedExited
			}
			return closedRetry
		}
		if kind == websocket.MessageBinary {
			// A replay is large: in one frame it would hold back the pings and, on a slow network,
			// not be written within the limit.
			for chunk := range slices.Chunk(data, pageChunk) {
				frame := make([]byte, channelHeader, channelHeader+len(chunk))
				binary.BigEndian.PutUint32(frame, msg.Channel)
				if p.write(websocket.MessageBinary, append(frame, chunk...)) != nil {
					return closedRetry
				}
			}
			continue
		}
		var control struct {
			Type string `json:"type"`
		}
		if json.Unmarshal(data, &control) != nil {
			continue
		}
		exited = exited || control.Type == "exit"
		if p.writeJSON(pageMessage{Type: "control", Channel: msg.Channel, Message: data}) != nil {
			return closedRetry
		}
	}
}

func (p *page) writeJSON(frame any) error {
	data, err := json.Marshal(frame)
	if err != nil {
		return err
	}
	return p.write(websocket.MessageText, data)
}

func (p *page) write(kind websocket.MessageType, data []byte) error {
	ctx, cancel := context.WithTimeout(p.ctx, pageWriteLimit)
	defer cancel()
	err := p.conn.Write(ctx, kind, data)
	if err != nil {
		p.cancel()
	}
	return err
}
