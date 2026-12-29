package server

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/chrismoussounda/control-room/internal/limits"
	"github.com/chrismoussounda/control-room/internal/session"
	"github.com/chrismoussounda/control-room/internal/terminal"
)

func TestProfilesComeWithTheirLimitsAndTheBestOne(t *testing.T) {
	used := func(points float64) limits.Limits {
		return limits.Limits{FiveHour: &limits.Window{Used: points, ResetsAt: time.Now().Add(time.Hour)}}
	}
	known := map[string]limits.Limits{"claude": used(20), "claude-profile2": used(25)}
	tests := []struct {
		name    string
		working map[string]int
		failure error
		want    string
	}{
		{"most room", nil, nil, "claude"},
		{"sessions at work count", map[string]int{"claude": 1}, nil, "claude-profile2"},
		{"sessions that cannot be listed", nil, errors.New("disk gone"), "claude"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(New(Deps{
				Sessions: fakeLister{},
				Working:  func(context.Context) (map[string]int, error) { return tt.working, tt.failure },
				Feed:     session.NewFeed(),
				Profiles: func() ([]string, error) {
					return []string{"claude", "claude-profile2", "claude-profile3", "broken"}, nil
				},
				Limits: func(profile string) (limits.Limits, error) {
					if profile == "broken" {
						return limits.Limits{}, errors.New("disk gone")
					}
					return known[profile], nil
				},
				SignedIn: func(profile string) (bool, error) {
					if profile == "broken" {
						return false, errors.New("disk gone")
					}
					return profile != "claude-profile3", nil
				},
				Terminals: terminal.NewManager(),
			}))
			defer srv.Close()

			status, body := do(t, http.MethodGet, srv.URL+"/api/profiles", "", nil)

			var got profilesAnswer
			if err := json.Unmarshal(body, &got); err != nil || status != http.StatusOK {
				t.Fatalf("status %d, body %s (%v)", status, body, err)
			}
			if got.Best != tt.want || len(got.Profiles) != 4 {
				t.Errorf("body %s, want %s as the best of 4", body, tt.want)
			}
			if !maps.Equal(got.Working, tt.working) {
				t.Errorf("working %v, want %v", got.Working, tt.working)
			}
			if !slices.Equal(got.SignedOut, []string{"claude-profile3"}) {
				t.Errorf("signed out %v, want claude-profile3 alone", got.SignedOut)
			}
			if len(got.Limits) != 2 || got.Limits["claude"].FiveHour.Used != 20 {
				t.Errorf("limits %+v, want those of the two known profiles", got.Limits)
			}
		})
	}
}

func TestBestProfileIsNamedOnItsOwn(t *testing.T) {
	deps := Deps{
		Working:  func(context.Context) (map[string]int, error) { return map[string]int{"claude": 1}, nil },
		Profiles: func() ([]string, error) { return []string{"claude", "claude-profile2"}, nil },
		Limits: func(string) (limits.Limits, error) {
			return limits.Limits{FiveHour: &limits.Window{Used: 20, ResetsAt: time.Now().Add(time.Hour)}}, nil
		},
	}
	if best, err := BestProfile(t.Context(), deps); err != nil || best != "claude-profile2" {
		t.Fatalf("best %q, %v", best, err)
	}
	deps.Profiles = func() ([]string, error) { return nil, errors.New("disk gone") }
	if _, err := BestProfile(t.Context(), deps); err == nil {
		t.Fatal("profiles that cannot be listed were not told")
	}
}
