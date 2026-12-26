package push

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chrismoussounda/control-room/internal/store"
)

func openStore(t *testing.T, path string) *store.Store {
	t.Helper()
	db, err := store.Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func subscribe(t *testing.T, db *store.Store, name, endpoint string) {
	t.Helper()
	device, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	encode := base64.RawURLEncoding.EncodeToString
	if err := db.AddLogin(t.Context(), []byte(name), time.Now().Add(time.Hour), time.Now()); err != nil {
		t.Fatal(err)
	}
	sub := store.Subscription{Endpoint: endpoint, P256dh: encode(device.PublicKey().Bytes()), Auth: encode(make([]byte, 16))}
	if err := db.PutSubscription(t.Context(), sub, []byte(name)); err != nil {
		t.Fatal(err)
	}
}

func TestTheKeysOutliveTheHub(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hub.db")
	var seen []string
	for range 2 {
		db := openStore(t, path)
		s, err := New(t.Context(), db, http.DefaultClient, time.Now)
		if err != nil {
			t.Fatal(err)
		}
		seen = append(seen, s.PublicKey())
		_ = db.Close()
	}
	if seen[0] == "" || seen[0] != seen[1] {
		t.Fatalf("keys = %v", seen)
	}
}

func TestSendReachesEveryDeviceAndForgetsTheOnesThatLeft(t *testing.T) {
	db := openStore(t, filepath.Join(t.TempDir(), "hub.db"))
	defer db.Close() //nolint:errcheck
	got := make(chan *http.Request, 3)
	service := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got <- r
		switch r.URL.Path {
		case "/gone":
			w.WriteHeader(http.StatusGone)
		case "/broken":
			w.WriteHeader(http.StatusInternalServerError)
		default:
			w.WriteHeader(http.StatusCreated)
		}
	}))
	defer service.Close()
	for _, name := range []string{"phone", "gone", "broken"} {
		subscribe(t, db, name, service.URL+"/"+name)
	}
	s, err := New(t.Context(), db, service.Client(), time.Now)
	if err != nil {
		t.Fatal(err)
	}

	s.Send(t.Context(), Message{Title: "bank", Body: "permission", Path: "/", Tag: "a"})

	if len(got) != 3 {
		t.Fatalf("%d devices reached, want 3", len(got))
	}
	r := <-got
	if r.Header.Get("Content-Encoding") != "aes128gcm" || !strings.HasPrefix(r.Header.Get("Authorization"), "vapid t=") {
		t.Errorf("headers = %v", r.Header)
	}
	left, err := db.Subscriptions(t.Context(), time.Now())
	if err != nil || len(left) != 2 {
		t.Fatalf("subscriptions left = %v, %v", left, err)
	}
}

func TestALongQuestionIsShortenedAndSent(t *testing.T) {
	db := openStore(t, filepath.Join(t.TempDir(), "hub.db"))
	defer db.Close() //nolint:errcheck
	got := make(chan struct{}, 1)
	service := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		got <- struct{}{}
		w.WriteHeader(http.StatusCreated)
	}))
	defer service.Close()
	subscribe(t, db, "phone", service.URL)
	s, err := New(t.Context(), db, service.Client(), time.Now)
	if err != nil {
		t.Fatal(err)
	}

	id := strings.Repeat("a", 36)
	s.Send(t.Context(), Message{Title: strings.Repeat("<", 5000), Body: strings.Repeat("&", 5000), Path: "/machines/" + id + "/terminals/" + id, Tag: id})

	if len(got) != 1 {
		t.Fatal("the device heard nothing")
	}
}

func TestShortenKeepsWholeLetters(t *testing.T) {
	for _, c := range []struct{ text, want string }{
		{"été", "été"},
		{"abcdefgh", "abcdefgh"},
		{"abcdéfgh", "abcd…"},
	} {
		if got := shorten(c.text, 8); got != c.want {
			t.Errorf("shorten(%q) = %q, want %q", c.text, got, c.want)
		}
	}
}
