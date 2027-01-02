package limits

import (
	"testing"
	"time"
)

func TestAdvise(t *testing.T) {
	profile := func(name string, used float64) Candidate {
		return Candidate{Profile: name, Limits: Limits{FiveHour: window(used, time.Hour)}}
	}
	used := func(handoffAt int, cache time.Duration) SessionUse {
		until := now.Add(cache)
		return SessionUse{Profile: "home", HandoffAt: handoffAt, CacheUntil: &until}
	}
	busyHome := []Candidate{profile("home", 60), profile("free", 10)}
	tests := []struct {
		name       string
		tokens     int
		use        SessionUse
		candidates []Candidate
		want       Advice
	}{
		{"short", 50_000, used(200_000, time.Hour), busyHome, Advice{Profile: "free"}},
		{"long and still in the cache", 100_000, used(200_000, time.Hour), busyHome, Advice{Profile: "home", HandOver: true}},
		{"long and out of the cache", 100_000, used(200_000, 0), busyHome, Advice{Profile: "free", HandOver: true}},
		{"in the cache of a spent profile", 100_000, used(200_000, time.Hour), []Candidate{profile("home", 95), profile("free", 10)}, Advice{Profile: "free", HandOver: true}},
		{"in the cache of a profile that is gone", 100_000, used(200_000, time.Hour), []Candidate{profile("free", 10)}, Advice{Profile: "free", HandOver: true}},
		{"short for a later handoff", 150_000, used(400_000, time.Hour), busyHome, Advice{Profile: "free"}},
		{"long without a handoff", 100_000, SessionUse{}, busyHome, Advice{Profile: "free", HandOver: true}},
		{"short without a handoff", 99_999, SessionUse{}, busyHome, Advice{Profile: "free"}},
		{"size told by the status line alone", 0, SessionUse{Tokens: 120_000}, busyHome, Advice{Profile: "free", HandOver: true}},
		{"no room anywhere", 50_000, SessionUse{}, []Candidate{profile("home", 95), profile("free", 92)}, Advice{}},
		{"unknown limits rather than none", 50_000, SessionUse{}, []Candidate{profile("home", 95), {Profile: "new"}}, Advice{Profile: "new"}},
		{"no profile", 50_000, SessionUse{}, nil, Advice{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Advise(tt.tokens, tt.use, tt.candidates, now); got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
