package relay

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func agentAPI() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "from the agent")
	})
	mux.HandleFunc("GET /echo", func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow() //nolint:errcheck
		kind, data, err := conn.Read(r.Context())
		if err != nil {
			return
		}
		_ = conn.Write(r.Context(), kind, data)
		_ = conn.Close(websocket.StatusNormalClosure, "")
	})
	return mux
}

func get(t *testing.T, ctx context.Context, client *http.Client, url string) string {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close() //nolint:errcheck
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func TestLinkCarriesRequestsAndWebSockets(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	agentEnd, hubEnd := net.Pipe()
	served := make(chan error, 1)
	go func() { served <- Serve(ctx, agentEnd, agentAPI()) }()
	link, err := NewLink(hubEnd)
	if err != nil {
		t.Fatal(err)
	}

	if body := get(t, ctx, link.Client(), "http://agent/hello"); body != "from the agent" {
		t.Fatalf("body = %q", body)
	}

	//nolint:bodyclose // websocket.Dial closes the response body itself
	conn, _, err := websocket.Dial(ctx, "ws://agent/echo", &websocket.DialOptions{HTTPClient: link.Client()})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow() //nolint:errcheck
	sent := []byte(strings.Repeat("x", 30_000))
	if err := conn.Write(ctx, websocket.MessageBinary, sent); err != nil {
		t.Fatal(err)
	}
	_, got, err := conn.Read(ctx)
	if err != nil || len(got) != len(sent) {
		t.Fatalf("echo = %d bytes, %v", len(got), err)
	}

	if err := link.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-link.Done():
	case <-ctx.Done():
		t.Fatal("the link is not done after Close")
	}
	select {
	case err := <-served:
		if err != nil {
			t.Fatalf("Serve after the hub left: %v", err)
		}
	case <-ctx.Done():
		t.Fatal("Serve still runs after the hub left")
	}
}

func TestServeStopsWithItsContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	agentEnd, hubEnd := net.Pipe()
	defer hubEnd.Close() //nolint:errcheck
	served := make(chan error, 1)
	go func() { served <- Serve(ctx, agentEnd, agentAPI()) }()
	cancel()
	select {
	case err := <-served:
		if err != nil {
			t.Fatalf("Serve = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Serve still runs after its context ended")
	}
}

func hubFor(t *testing.T, token string, onLink func(*Link)) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+token {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		conn, err := Accept(r.Context(), w, r)
		if err != nil {
			return
		}
		link, err := NewLink(conn)
		if err != nil {
			return
		}
		onLink(link)
	}))
	t.Cleanup(srv.Close)
	return "ws" + strings.TrimPrefix(srv.URL, "http")
}

func noWait(ctx context.Context, _ time.Duration) error {
	return ctx.Err()
}

func TestAgentComesBackAfterADrop(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var links atomic.Int32
	second := make(chan string, 1)
	url := hubFor(t, "secret", func(link *Link) {
		defer link.Close() //nolint:errcheck
		if links.Add(1) == 2 {
			second <- get(t, ctx, link.Client(), "http://agent/hello")
		}
	})
	var ups atomic.Int32
	agent := Agent{URL: url, Token: "secret", Handler: agentAPI(), wait: noWait, Linked: func(up bool) {
		if up {
			ups.Add(1)
		}
	}}
	done := make(chan error, 1)
	go func() { done <- agent.Run(ctx) }()

	select {
	case body := <-second:
		if body != "from the agent" {
			t.Fatalf("body on the second link = %q", body)
		}
	case <-ctx.Done():
		t.Fatal("the agent did not come back")
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("Run = %v", err)
	}
	if ups.Load() < 2 {
		t.Fatalf("Linked(true) called %d times", ups.Load())
	}
}

func TestAgentStopsWhenRejected(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	url := hubFor(t, "secret", func(*Link) { t.Error("a rejected agent got a link") })
	err := Agent{URL: url, Token: "revoked", Handler: agentAPI(), wait: noWait}.Run(ctx)
	if !errors.Is(err, ErrRejected) {
		t.Fatalf("Run = %v, want ErrRejected", err)
	}
}

func TestRetryDelayDoublesUpToTheLimit(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var delays []time.Duration
	agent := Agent{URL: "ws://127.0.0.1:1/", Token: "t", Handler: agentAPI(), wait: func(_ context.Context, d time.Duration) error {
		delays = append(delays, d)
		if len(delays) == 7 {
			cancel()
		}
		return ctx.Err()
	}}
	if err := agent.Run(ctx); err != nil {
		t.Fatalf("Run = %v", err)
	}
	want := []time.Duration{1, 2, 4, 8, 16, 30, 30}
	for i, d := range delays {
		if d != want[i]*time.Second {
			t.Fatalf("delays = %v", delays)
		}
	}
}

func TestClosingAStreamEndsItsReadWhateverTheOtherEndDoes(t *testing.T) {
	agentEnd, hubEnd := net.Pipe()
	release := make(chan struct{})
	served := make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		defer close(served)
		_ = Serve(ctx, agentEnd, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			conn, err := websocket.Accept(w, r, nil)
			if err != nil {
				return
			}
			defer conn.CloseNow() //nolint:errcheck
			<-release
		}))
	}()
	link, err := NewLink(hubEnd)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		close(release)
		cancel()
		_ = link.Close()
		<-served
	})

	//nolint:bodyclose // websocket.Dial closes the response body itself
	conn, _, err := websocket.Dial(ctx, "ws://agent/", &websocket.DialOptions{HTTPClient: link.Client()})
	if err != nil {
		t.Fatal(err)
	}
	reading, stop := context.WithCancel(ctx)
	ended := make(chan error, 1)
	go func() {
		_, _, err := conn.Read(reading)
		ended <- err
	}()
	time.AfterFunc(50*time.Millisecond, stop)
	select {
	case err := <-ended:
		if err == nil {
			t.Fatal("the read got a message nobody sent")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the read is still waiting for the other end")
	}
}

func TestAgentSaysWhyItCannotReachTheHub(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var told []time.Duration
	agent := Agent{URL: "ws://127.0.0.1:1/", Token: "secret", Handler: agentAPI(), wait: noWait, Failed: func(err error, retry time.Duration) {
		if err == nil || strings.Contains(err.Error(), "secret") {
			t.Errorf("told %v", err)
		}
		if told = append(told, retry); len(told) == 2 {
			cancel()
		}
	}}
	if err := agent.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if len(told) != 2 || told[0] != firstRetry || told[1] != 2*firstRetry {
		t.Fatalf("told of the retries %v", told)
	}
}
