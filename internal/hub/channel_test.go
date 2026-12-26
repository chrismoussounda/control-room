package hub

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/chrismoussounda/control-room/internal/auth"
)

// liveAgent stands in for an agent with one session list it can change and terminals that echo.
type liveAgent struct {
	lists chan string
}

func newLiveAgent() *liveAgent {
	return &liveAgent{lists: make(chan string, 4)}
}

func (a *liveAgent) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/sessions/stream", func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow() //nolint:errcheck
		ctx := conn.CloseRead(r.Context())
		for {
			select {
			case <-ctx.Done():
				return
			case list := <-a.lists:
				if conn.Write(ctx, websocket.MessageText, []byte(`{"sessions":`+list+`}`)) != nil {
					return
				}
			}
		}
	})
	mux.HandleFunc("GET /api/terminals/{id}/stream", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == "missing" {
			writeError(w, http.StatusNotFound, "unknown terminal")
			return
		}
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow() //nolint:errcheck
		ctx := r.Context()
		if id == "behind" {
			_ = conn.Close(websocket.StatusTryAgainLater, "the reader fell behind")
			return
		}
		_ = conn.Write(ctx, websocket.MessageText, []byte(`{"type":"replay","answer":false}`))
		_ = conn.Write(ctx, websocket.MessageBinary, []byte("replay of "+id))
		_ = conn.Write(ctx, websocket.MessageText, []byte(`{"type":"ready","answers":true}`))
		for {
			kind, data, err := conn.Read(ctx)
			if err != nil {
				return
			}
			switch {
			case kind == websocket.MessageText:
				_ = conn.Write(ctx, websocket.MessageBinary, append([]byte("control "), data...))
			case string(data) == "exit":
				_ = conn.Write(ctx, websocket.MessageText, []byte(`{"type":"exit","code":3}`))
				_ = conn.Close(websocket.StatusNormalClosure, "the terminal has exited")
				return
			default:
				_ = conn.Write(ctx, websocket.MessageBinary, []byte(strings.ToUpper(string(data))))
			}
		}
	})
	return mux
}

type testPage struct {
	t    *testing.T
	conn *websocket.Conn
	ctx  context.Context
}

func (f *fixture) page() *testPage {
	f.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	f.t.Cleanup(cancel)
	//nolint:bodyclose // websocket.Dial closes the response body itself
	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(f.url, "http")+"/api/channel", &websocket.DialOptions{
		HTTPHeader: http.Header{"Cookie": {f.login.Name + "=" + f.login.Value}},
	})
	if err != nil {
		f.t.Fatal(err)
	}
	f.t.Cleanup(func() { _ = conn.CloseNow() })
	conn.SetReadLimit(-1)
	return &testPage{t: f.t, conn: conn, ctx: ctx}
}

func (p *testPage) send(text string) {
	p.t.Helper()
	if err := p.conn.Write(p.ctx, websocket.MessageText, []byte(text)); err != nil {
		p.t.Fatal(err)
	}
}

func (p *testPage) sendBytes(channel uint32, data string) {
	p.t.Helper()
	frame := binary.BigEndian.AppendUint32(nil, channel)
	if err := p.conn.Write(p.ctx, websocket.MessageBinary, append(frame, data...)); err != nil {
		p.t.Fatal(err)
	}
}

// next returns the first frame that want accepts; text frames are given as they came, binary ones
// as "<channel>:<bytes>".
func (p *testPage) next(what string, want func(frame string) bool) string {
	p.t.Helper()
	for {
		kind, data, err := p.conn.Read(p.ctx)
		if err != nil {
			p.t.Fatalf("waiting for %s: %v", what, err)
		}
		frame := string(data)
		if kind == websocket.MessageBinary {
			frame = string(rune('0'+binary.BigEndian.Uint32(data))) + ":" + string(data[channelHeader:])
		}
		if want(frame) {
			return frame
		}
	}
}

func (p *testPage) expect(frame string) {
	p.t.Helper()
	p.next(frame, func(got string) bool { return got == frame })
}

func (p *testPage) expectHangUp() {
	p.t.Helper()
	for {
		if _, _, err := p.conn.Read(p.ctx); err != nil {
			if p.ctx.Err() != nil {
				p.t.Fatal("the hub kept the page connected")
			}
			return
		}
	}
}

func has(parts ...string) func(string) bool {
	return func(frame string) bool {
		for _, part := range parts {
			if !strings.Contains(frame, part) {
				return false
			}
		}
		return true
	}
}

func TestPageIsToldAboutMachinesAndSessionsAsTheyChange(t *testing.T) {
	f := newFixture(t)
	desk := f.enrol("desk")
	p := f.page()
	p.next("the machine offline", has(`"type":"machines"`, `"name":"desk"`, `"online":false`))
	p.expect(`{"machine":"` + desk.MachineID + `","sessions":[],"type":"sessions"}`)

	agent := newLiveAgent()
	agent.lists <- `[{"id":"s1"}]`
	stop := f.connect(desk, agent.handler())
	p.next("the machine online", has(`"type":"machines"`, `"online":true`))
	p.expect(`{"machine":"` + desk.MachineID + `","sessions":[{"id":"s1"}],"type":"sessions"}`)

	agent.lists <- `[{"id":"s1"},{"id":"s2"}]`
	p.next("the second session", has(`"type":"sessions"`, `"s2"`))

	late := f.page()
	late.next("the machines on a later page", has(`"type":"machines"`, `"online":true`))
	late.next("the sessions on a later page", has(`"type":"sessions"`, `"s2"`))

	if err := stop(); err != nil {
		t.Fatal(err)
	}
	p.next("the machine offline again", has(`"type":"machines"`, `"online":false`, `"lastSeenAt":"`))
	p.expect(`{"machine":"` + desk.MachineID + `","sessions":[],"type":"sessions"}`)

	laptop := f.enrol("laptop")
	p.next("the new machine", has(`"type":"machines"`, `"name":"laptop"`))
	p.expect(`{"machine":"` + laptop.MachineID + `","sessions":[],"type":"sessions"}`)
	if status, _ := f.do(http.MethodDelete, "/api/machines/"+laptop.MachineID, ""); status != http.StatusNoContent {
		t.Fatalf("revoke = %d", status)
	}
	p.next("the machine gone", func(frame string) bool {
		return has(`"type":"machines"`)(frame) && !strings.Contains(frame, "laptop")
	})
}

func TestTerminalsShareTheChannel(t *testing.T) {
	f := newFixture(t)
	desk := f.enrol("desk")
	laptop := f.enrol("laptop")
	f.connect(desk, newLiveAgent().handler())
	f.connect(laptop, newLiveAgent().handler())
	p := f.page()

	p.send(`{"type":"open","channel":1,"machine":"` + desk.MachineID + `","terminal":"a"}`)
	p.expect(`{"type":"control","channel":1,"message":{"type":"replay","answer":false}}`)
	p.expect("1:replay of a")
	p.expect(`{"type":"control","channel":1,"message":{"type":"ready","answers":true}}`)

	p.send(`{"type":"open","channel":2,"machine":"` + laptop.MachineID + `","terminal":"b"}`)
	p.expect("2:replay of b")

	p.sendBytes(1, "to desk")
	p.expect("1:TO DESK")
	p.sendBytes(2, "to laptop")
	p.expect("2:TO LAPTOP")
	p.send(`{"type":"control","channel":2,"message":{"type":"resize","cols":80,"rows":24}}`)
	p.expect(`2:control {"type":"resize","cols":80,"rows":24}`)
	p.sendBytes(7, "to nobody")

	p.sendBytes(1, "exit")
	p.expect(`{"type":"control","channel":1,"message":{"type":"exit","code":3}}`)
	p.expect(`{"type":"closed","channel":1,"reason":"exited"}`)

	p.send(`{"type":"close","channel":2}`)
	p.send(`{"type":"open","channel":3,"machine":"` + laptop.MachineID + `","terminal":"c"}`)
	frame := p.next("the next channel", has(`channel":`))
	if !strings.Contains(frame, `"channel":3`) {
		t.Fatalf("after the page closed channel 2 it was sent %s", frame)
	}
}

func TestChannelSaysWhyATerminalCannotBeReached(t *testing.T) {
	f := newFixture(t)
	desk := f.enrol("desk")
	laptop := f.enrol("laptop")
	stop := f.connect(desk, newLiveAgent().handler())
	p := f.page()

	tests := []struct {
		name     string
		machine  string
		terminal string
		want     string
	}{
		{"unknown terminal", desk.MachineID, "missing", closedGone},
		{"unknown machine", "nobody", "a", closedGone},
		{"machine offline", laptop.MachineID, "a", closedRetry},
		{"reader fell behind", desk.MachineID, "behind", closedRetry},
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			open, err := json.Marshal(pageMessage{Type: "open", Channel: uint32(i + 1), Machine: tt.machine, Terminal: tt.terminal})
			if err != nil {
				t.Fatal(err)
			}
			p.send(string(open))
			closed, _ := json.Marshal(pageMessage{Type: "closed", Channel: uint32(i + 1), Reason: tt.want})
			p.expect(string(closed))
		})
	}

	p.send(`{"type":"open","channel":9,"machine":"` + desk.MachineID + `","terminal":"a"}`)
	p.expect("9:replay of a")
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	p.expect(`{"type":"closed","channel":9,"reason":"retry"}`)
}

func TestChannelNeedsALoginAndTheHubsOrigin(t *testing.T) {
	f := newFixture(t)
	target := "ws" + strings.TrimPrefix(f.url, "http") + "/api/channel"
	cookie := f.login.Name + "=" + f.login.Value
	tests := []struct {
		name   string
		header http.Header
		want   int
	}{
		{"no login", http.Header{}, http.StatusUnauthorized},
		{"another site", http.Header{"Cookie": {cookie}, "Origin": {"https://evil.example"}}, http.StatusForbidden},
		{"the hub's own page", http.Header{"Cookie": {cookie}, "Origin": {"https://hub.example"}}, http.StatusSwitchingProtocols},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			//nolint:bodyclose // websocket.Dial closes the response body itself
			conn, resp, err := websocket.Dial(ctx, target, &websocket.DialOptions{HTTPHeader: tt.header})
			if conn != nil {
				_ = conn.CloseNow()
			}
			if resp == nil || resp.StatusCode != tt.want {
				t.Fatalf("answer = %v, %v, want %d", resp, err, tt.want)
			}
		})
	}
}

func TestSignOutClosesThePagesOfThatLoginOnly(t *testing.T) {
	f := newFixture(t)
	mine := f.page()
	mine.next("the machines", has(`"type":"machines"`))
	desk := f.login
	phone, err := f.hub.auth.Login(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	f.login = phone
	other := f.page()
	other.next("the machines on the other device", has(`"type":"machines"`))

	f.login = desk
	if status, _ := f.do(http.MethodPost, "/api/auth/logout", ""); status != http.StatusNoContent {
		t.Fatalf("logout = %d", status)
	}
	mine.expectHangUp()
	f.enrol("laptop")
	other.next("the new machine", has(`"name":"laptop"`))
}

func TestPageIsHungUpOnceItsLoginHasEnded(t *testing.T) {
	f := newFixture(t)
	f.hub.pingEvery = 10 * time.Millisecond
	p := f.page()
	p.next("the machines", has(`"type":"machines"`))
	if err := f.hub.store.RemoveLogin(context.Background(), auth.HashToken(f.login.Value)); err != nil {
		t.Fatal(err)
	}
	p.expectHangUp()
}

func TestTerminalThatStopsReadingDoesNotHoldTheOthers(t *testing.T) {
	f := newFixture(t)
	f.hub.inputLimit = 1 << 20
	desk := f.enrol("desk")
	agentAPI := http.NewServeMux()
	agentAPI.Handle("/", newLiveAgent().handler())
	agentAPI.HandleFunc("GET /api/terminals/stuck/stream", func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow() //nolint:errcheck
		_ = conn.Write(r.Context(), websocket.MessageText, []byte(`{"type":"ready","answers":true}`))
		<-t.Context().Done()
	})
	f.connect(desk, agentAPI)
	p := f.page()
	p.send(`{"type":"open","channel":1,"machine":"` + desk.MachineID + `","terminal":"stuck"}`)
	p.expect(`{"type":"control","channel":1,"message":{"type":"ready","answers":true}}`)
	p.send(`{"type":"open","channel":2,"machine":"` + desk.MachineID + `","terminal":"b"}`)
	p.expect("2:replay of b")

	started := time.Now()
	pasted := strings.Repeat("x", 16<<10)
	for range 100 {
		p.sendBytes(1, pasted)
	}
	p.expect(`{"type":"closed","channel":1,"reason":"retry"}`)
	p.sendBytes(2, "still here")
	p.expect("2:STILL HERE")
	if took := time.Since(started); took >= pageWriteLimit {
		t.Fatalf("the page waited %v for the stuck terminal", took)
	}
}

func TestLargePasteReachesASlowTerminalWhole(t *testing.T) {
	const frames, frameSize = 256, 16 << 10
	f := newFixture(t)
	desk := f.enrol("desk")
	received := make(chan int, 1)
	agentAPI := http.NewServeMux()
	agentAPI.Handle("/", newLiveAgent().handler())
	agentAPI.HandleFunc("GET /api/terminals/slow/stream", func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow() //nolint:errcheck
		_ = conn.Write(r.Context(), websocket.MessageText, []byte(`{"type":"ready","answers":true}`))
		time.Sleep(300 * time.Millisecond)
		total := 0
		for total < frames*frameSize {
			_, data, err := conn.Read(r.Context())
			if err != nil {
				break
			}
			total += len(data)
		}
		received <- total
	})
	f.connect(desk, agentAPI)
	p := f.page()
	p.send(`{"type":"open","channel":1,"machine":"` + desk.MachineID + `","terminal":"slow"}`)
	p.expect(`{"type":"control","channel":1,"message":{"type":"ready","answers":true}}`)
	pasted := strings.Repeat("x", frameSize)
	for range frames {
		p.sendBytes(1, pasted)
	}
	select {
	case got := <-received:
		if got != frames*frameSize {
			t.Fatalf("the terminal got %d bytes, want %d", got, frames*frameSize)
		}
	case <-p.ctx.Done():
		t.Fatal("the terminal is still waiting for the paste")
	}
}

func TestLongReplayComesInSmallFrames(t *testing.T) {
	f := newFixture(t)
	desk := f.enrol("desk")
	replay := bytes.Repeat([]byte("0123456789"), 100_000)
	f.connect(desk, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow() //nolint:errcheck
		_ = conn.Write(r.Context(), websocket.MessageBinary, replay)
		_, _, _ = conn.Read(r.Context())
	}))
	p := f.page()
	p.send(`{"type":"open","channel":1,"machine":"` + desk.MachineID + `","terminal":"a"}`)
	var got []byte
	for len(got) < len(replay) {
		kind, data, err := p.conn.Read(p.ctx)
		if err != nil {
			t.Fatal(err)
		}
		if kind != websocket.MessageBinary {
			continue
		}
		if len(data) > channelHeader+pageChunk {
			t.Fatalf("a frame of %d bytes", len(data))
		}
		got = append(got, data[channelHeader:]...)
	}
	if !bytes.Equal(got, replay) {
		t.Fatal("the replay was changed on its way")
	}
}

func TestPageHearsFromTheHubWhenNothingHappens(t *testing.T) {
	f := newFixture(t)
	f.hub.pingEvery = 10 * time.Millisecond
	p := f.page()
	// Pings are answered only while the page reads.
	p.expect(`{"type":"alive"}`)
	p.expect(`{"type":"alive"}`)
}
