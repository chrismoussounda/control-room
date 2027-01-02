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
	Working  map[string]int           `json:"working,omitempty"`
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

func BestProfile(ctx context.Context, deps Deps) (string, error) {
	profiles, err := deps.Profiles()
	if err != nil {
		return "", fmt.Errorf("list the profiles: %w", err)
	}
	return weighProfiles(ctx, deps, profiles).Best, nil
}

func weighProfiles(ctx context.Context, deps Deps, profiles []string) profilesAnswer {
	candidates, working := candidatesOf(ctx, deps, profiles)
	answer := profilesAnswer{Profiles: profiles, Limits: map[string]limits.Limits{}, Working: working}
	for _, c := range candidates {
		if c.Limits != (limits.Limits{}) {
			answer.Limits[c.Profile] = c.Limits
		}
	}
	answer.Best = limits.Best(candidates, time.Now())
	return answer
}

// A profile can be chosen without its limits: what cannot be read is only left out.
func candidatesOf(ctx context.Context, deps Deps, profiles []string) (candidates []limits.Candidate, working map[string]int) {
	working, err := deps.Working(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "count the sessions at work", "error", err)
	}
	candidates = make([]limits.Candidate, 0, len(profiles))
	for _, profile := range profiles {
		known, err := deps.Limits(profile)
		if err != nil {
			slog.ErrorContext(ctx, "read the limits", "profile", profile, "error", err)
		}
		candidates = append(candidates, limits.Candidate{Profile: profile, Limits: known, Working: working[profile]})
	}
	return candidates, working
}
