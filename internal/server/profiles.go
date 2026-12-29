package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/chrismoussounda/control-room/internal/limits"
)

type profilesAnswer struct {
	Profiles []string                 `json:"profiles"`
	Limits   map[string]limits.Limits `json:"limits"`
	Best     string                   `json:"best,omitempty"`
	// Working counts the sessions at work, which weigh on the choice of the best one.
	Working map[string]int `json:"working,omitempty"`
	// SignedOut can still be opened: that is how one signs in.
	SignedOut []string `json:"signedOut,omitempty"`
}

func profileRoutes(mux *http.ServeMux, deps Deps) {
	mux.HandleFunc("GET /api/profiles", func(w http.ResponseWriter, r *http.Request) {
		profiles, err := deps.Profiles()
		if err != nil {
			slog.ErrorContext(r.Context(), "list the profiles", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not list the profiles"})
			return
		}
		answer := weighProfiles(r.Context(), deps, profiles)
		answer.SignedOut = signedOut(r.Context(), deps, profiles)
		writeJSON(w, http.StatusOK, answer)
	})
}

func signedOut(ctx context.Context, deps Deps, profiles []string) []string {
	var out []string
	for _, profile := range profiles {
		signedIn, err := deps.SignedIn(profile)
		if err != nil {
			slog.ErrorContext(ctx, "read the account", "profile", profile, "error", err)
			continue
		}
		if !signedIn {
			out = append(out, profile)
		}
	}
	return out
}

// BestProfile names the profile with the most room, or nothing when none can be told from the others.
func BestProfile(ctx context.Context, deps Deps) (string, error) {
	profiles, err := deps.Profiles()
	if err != nil {
		return "", fmt.Errorf("list the profiles: %w", err)
	}
	return weighProfiles(ctx, deps, profiles).Best, nil
}

// A profile can be chosen without its limits: what cannot be read is only left out.
func weighProfiles(ctx context.Context, deps Deps, profiles []string) profilesAnswer {
	answer := profilesAnswer{Profiles: profiles, Limits: map[string]limits.Limits{}}
	working, err := deps.Working(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "count the sessions at work", "error", err)
	}
	answer.Working = working
	candidates := make([]limits.Candidate, 0, len(profiles))
	for _, profile := range profiles {
		known, err := deps.Limits(profile)
		if err != nil {
			slog.ErrorContext(ctx, "read the limits", "profile", profile, "error", err)
			continue
		}
		if known != (limits.Limits{}) {
			answer.Limits[profile] = known
		}
		candidates = append(candidates, limits.Candidate{Profile: profile, Limits: known, Working: working[profile]})
	}
	answer.Best = limits.Best(candidates, time.Now())
	return answer
}
