package hub

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/chrismoussounda/control-room/internal/push"
)

type fakeNotifier struct{}

func (fakeNotifier) PublicKey() string { return "the-key" }

func (fakeNotifier) Send(context.Context, push.Message) {}

func TestADeviceSubscribesWithItsLogin(t *testing.T) {
	f := newFixture(t)
	f.hub.notifier = fakeNotifier{}
	// The routes depend on the notifier, which the fixture sets up without.
	f.serveAgain()
	if status, body := f.do(http.MethodGet, "/api/push", ""); status != http.StatusOK || body != `{"publicKey":"the-key"}` {
		t.Fatalf("GET /api/push = %d %s", status, body)
	}
	for _, body := range []string{`{`, `{"endpoint":"http://push.example/1","keys":{"p256dh":"p","auth":"a"}}`, `{"endpoint":"https://push.example/1"}`} {
		if status, _ := f.do(http.MethodPut, "/api/push/subscription", body); status != http.StatusBadRequest {
			t.Errorf("PUT %s = %d", body, status)
		}
	}
	good := `{"endpoint":"https://push.example/1","expirationTime":null,"keys":{"p256dh":"p","auth":"a"}}`
	if status, body := f.do(http.MethodPut, "/api/push/subscription", good); status != http.StatusNoContent {
		t.Fatalf("PUT = %d %s", status, body)
	}
	if subs, err := f.hub.store.Subscriptions(t.Context(), time.Now()); err != nil || len(subs) != 1 {
		t.Fatalf("subscriptions = %v, %v", subs, err)
	}
	if status, _ := f.do(http.MethodDelete, "/api/push/subscription", ""); status != http.StatusNoContent {
		t.Fatalf("DELETE = %d", status)
	}
	if subs, _ := f.hub.store.Subscriptions(t.Context(), time.Now()); len(subs) != 0 {
		t.Fatalf("subscriptions left = %v", subs)
	}
	f.login = nil
	if status, _ := f.do(http.MethodPut, "/api/push/subscription", good); status != http.StatusUnauthorized {
		t.Errorf("a stranger subscribes: %d", status)
	}
}

func (f *fixture) serveAgain() {
	srv := httptest.NewServer(f.hub.Handler())
	f.t.Cleanup(srv.Close)
	f.url = srv.URL
}
