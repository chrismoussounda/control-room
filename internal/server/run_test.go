package server

import (
	"context"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestRunServesUntilCancelledAndFinishesRequestsInFlight(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	started := make(chan struct{})
	release := make(chan struct{})
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-release
		_, _ = io.WriteString(w, "done")
	})
	addrs := make(chan net.Addr, 1)
	result := make(chan error, 1)
	go func() { result <- Run(ctx, "127.0.0.1:0", handler, func(a net.Addr) { addrs <- a }) }()
	addr := <-addrs

	body := make(chan string, 1)
	go func() {
		resp, err := http.Get("http://" + addr.String() + "/")
		if err != nil {
			body <- "request failed: " + err.Error()
			return
		}
		defer resp.Body.Close() //nolint:errcheck
		data, _ := io.ReadAll(resp.Body)
		body <- string(data)
	}()

	<-started
	cancel()
	select {
	case err := <-result:
		t.Fatalf("Run returned %v while a request was in flight", err)
	case <-time.After(200 * time.Millisecond):
	}
	close(release)

	if got := <-body; got != "done" {
		t.Errorf("body %q, want the full answer", got)
	}
	if err := <-result; err != nil {
		t.Errorf("Run returned %v, want nil", err)
	}
}

func TestRunRefusesAnAddressThatIsNotLoopback(t *testing.T) {
	err := Run(t.Context(), "0.0.0.0:0", http.NotFoundHandler(), func(net.Addr) {})
	if err == nil {
		t.Fatal("Run accepted 0.0.0.0")
	}
}

func TestRunReportsAnAddressAlreadyInUse(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close() //nolint:errcheck

	err = Run(t.Context(), listener.Addr().String(), http.NotFoundHandler(), func(net.Addr) {
		t.Error("ready was called although the listen failed")
	})
	if err == nil {
		t.Fatal("Run started on an address already in use")
	}
}
