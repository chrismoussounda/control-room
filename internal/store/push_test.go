package store

import (
	"testing"
	"time"
)

func TestASettingKeepsItsFirstValue(t *testing.T) {
	s := open(t)
	for _, offered := range []string{"first", "second"} {
		if got, err := s.Setting(t.Context(), "key", offered); err != nil || got != "first" {
			t.Fatalf("Setting(%q) = %q, %v", offered, got, err)
		}
	}
}

func TestASubscriptionLivesAsLongAsItsLogin(t *testing.T) {
	s := open(t)
	now := time.Unix(1_800_000_000, 0)
	phone, tablet := []byte("phone"), []byte("tablet")
	for login, life := range map[string]time.Duration{"phone": time.Hour, "tablet": 2 * time.Hour} {
		if err := s.AddLogin(t.Context(), []byte(login), now.Add(life), now); err != nil {
			t.Fatal(err)
		}
	}
	put := func(endpoint string, login []byte) {
		t.Helper()
		if err := s.PutSubscription(t.Context(), Subscription{Endpoint: endpoint, P256dh: "p", Auth: "a"}, login); err != nil {
			t.Fatal(err)
		}
	}
	endpoints := func(at time.Time) (list []string) {
		t.Helper()
		subs, err := s.Subscriptions(t.Context(), at)
		if err != nil {
			t.Fatal(err)
		}
		for _, sub := range subs {
			list = append(list, sub.Endpoint)
		}
		return list
	}
	expect := func(got []string, want ...string) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("got %v, want %v", got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("got %v, want %v", got, want)
			}
		}
	}

	put("old", phone)
	put("new", phone)
	put("tab", tablet)
	expect(endpoints(now), "new", "tab")
	expect(endpoints(now.Add(90*time.Minute)), "tab")

	if err := s.RemoveLogin(t.Context(), phone); err != nil {
		t.Fatal(err)
	}
	expect(endpoints(now), "tab")
	if err := s.PutSubscription(t.Context(), Subscription{Endpoint: "x"}, phone); err == nil {
		t.Fatal("a login that is closed still subscribes")
	}
	if err := s.RemoveSubscriptionOf(t.Context(), tablet); err != nil {
		t.Fatal(err)
	}
	expect(endpoints(now))
}
