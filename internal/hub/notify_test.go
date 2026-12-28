package hub

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chrismoussounda/control-room/internal/push"
	"github.com/chrismoussounda/control-room/internal/relay"
	"github.com/chrismoussounda/control-room/internal/store"
)

type fakeNotifier struct{ sent chan push.Message }

func (fakeNotifier) PublicKey() string { return "the-key" }

func (n fakeNotifier) Send(_ context.Context, message push.Message) { n.sent <- message }

func withNotifier(f *fixture, after time.Duration) fakeNotifier {
	n := fakeNotifier{sent: make(chan push.Message, 10)}
	f.hub.notifier = n
	f.hub.notifyAfter = after
	return n
}

func (n fakeNotifier) next(t *testing.T) push.Message {
	t.Helper()
	select {
	case message := <-n.sent:
		return message
	case <-time.After(5 * time.Second):
		t.Fatal("no notification")
		return push.Message{}
	}
}

func (n fakeNotifier) none(t *testing.T) {
	t.Helper()
	select {
	case message := <-n.sent:
		t.Fatalf("notified of %+v", message)
	case <-time.After(150 * time.Millisecond):
	}
}

const (
	oldQuestion  = `{"id":"a","pid":1,"name":"bank","status":"waiting","statusSince":"2026-12-26T08:00:00Z"}`
	newQuestion  = `{"id":"b","pid":2,"name":"shop","status":"waiting","waitingFor":"permission","statusSince":"2026-12-26T09:00:00Z","terminalId":"t1"}`
	nextQuestion = `{"id":"b","pid":2,"cwd":"C:\\work\\site","status":"waiting","statusSince":"2026-12-26T09:05:00Z"}`
	atWork       = `{"id":"b","pid":2,"name":"shop","status":"busy","statusSince":"2026-12-26T09:01:00Z"}`
)

// linkedMachine gives a machine the hub takes for linked, with no agent behind it.
func linkedMachine(f *fixture) (id string, says func(sessions string)) {
	link := &relay.Link{}
	f.hub.mu.Lock()
	f.hub.machines["m1"] = store.Machine{ID: "m1", Name: "desk"}
	f.hub.links["m1"] = link
	f.hub.mu.Unlock()
	f.t.Cleanup(func() {
		f.hub.mu.Lock()
		delete(f.hub.links, "m1")
		f.hub.mu.Unlock()
	})
	return "m1", func(sessions string) { f.hub.setSessions("m1", link, []byte("["+sessions+"]")) }
}

func TestADeviceHearsOnceOfASessionThatBeginsToWait(t *testing.T) {
	f := newFixture(t)
	n := withNotifier(f, time.Millisecond)
	_, says := linkedMachine(f)

	says(oldQuestion)
	n.none(t)

	says(oldQuestion + "," + newQuestion)
	want := push.Message{Title: "shop · desk", Body: "permission", Path: "/machines/m1/terminals/t1", Tag: "b"}
	if got := n.next(t); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	says(oldQuestion)
	says(newQuestion)
	n.none(t)

	says(nextQuestion)
	want = push.Message{Title: "site · desk", Body: `C:\work\site`, Path: "/machines/m1/sessions/b", Tag: "b"}
	if got := n.next(t); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestADeviceHearsOnceOfARequestAndNotOfOneAnsweredAtOnce(t *testing.T) {
	f := newFixture(t)
	n := withNotifier(f, 50*time.Millisecond)
	_, says := linkedMachine(f)
	const asking = `{"id":"b","pid":2,"name":"shop","status":"busy","statusSince":"2026-12-26T09:01:00Z","asks":[{"id":"r1","action":"push","title":"feat: two","project":"shop","askedAt":"2026-12-26T09:02:00Z"}]}`
	says(atWork)
	says(asking)
	want := push.Message{Title: "shop · desk", Body: "push: feat: two", Tag: "r1", Path: "/machines/m1/approvals/r1"}
	if got := n.next(t); got != want {
		t.Fatalf("notified of %+v", got)
	}
	says(asking)
	n.none(t)
	says(strings.ReplaceAll(asking, "r1", "r2"))
	says(atWork)
	n.none(t)
}

func TestAQuestionIsNoNewsAfterAQuietWhile(t *testing.T) {
	f := newFixture(t)
	n := withNotifier(f, time.Millisecond)
	_, says := linkedMachine(f)
	clock := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)
	f.hub.now = func() time.Time { return clock }
	says("")
	says(newQuestion)
	n.next(t)

	clock = clock.Add(5 * missingLimit)
	says(newQuestion + "," + oldQuestion)
	if got := n.next(t); got.Tag != "a" {
		t.Errorf("notified of %+v again", got)
	}
	n.none(t)
}

func TestASessionThatIsGoneIsNotNotified(t *testing.T) {
	f := newFixture(t)
	n := withNotifier(f, 50*time.Millisecond)
	_, says := linkedMachine(f)
	says("")
	says(newQuestion)
	says("")
	n.none(t)

	says(newQuestion)
	n.next(t)
}

func TestAQuestionAnsweredAtOnceIsNotNotified(t *testing.T) {
	f := newFixture(t)
	n := withNotifier(f, 50*time.Millisecond)
	_, says := linkedMachine(f)
	says("")
	says(newQuestion)
	says(atWork)
	n.none(t)
}

func TestAQuestionIsNotifiedOnceTheLinkIsBack(t *testing.T) {
	f := newFixture(t)
	n := withNotifier(f, 20*time.Millisecond)
	id, says := linkedMachine(f)
	says("")
	says(newQuestion)
	f.hub.mu.Lock()
	delete(f.hub.sessions, id)
	f.hub.mu.Unlock()
	n.none(t)

	says(newQuestion)
	n.next(t)
}

func TestADeviceSubscribesWithItsLogin(t *testing.T) {
	f := newFixture(t)
	withNotifier(f, time.Millisecond)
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
