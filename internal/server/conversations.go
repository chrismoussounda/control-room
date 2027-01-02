package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/chrismoussounda/control-room/internal/limits"
	"github.com/chrismoussounda/control-room/internal/projects"
	"github.com/chrismoussounda/control-room/internal/session"
	"github.com/chrismoussounda/control-room/internal/takeover"
	"github.com/chrismoussounda/control-room/internal/terminal"
)

type PastLister interface {
	Past(ctx context.Context, folder string) ([]session.Past, error)
}

type SessionResumer interface {
	Resume(ctx context.Context, folder, sessionID string, req takeover.ResumeRequest) (info terminal.Info, started bool, err error)
}

type pastAnswer struct {
	session.Past
	Advice limits.Advice `json:"advice"`
}

func advised(ctx context.Context, deps Deps, past []session.Past) ([]pastAnswer, error) {
	profiles, err := deps.Profiles()
	if err != nil {
		return nil, fmt.Errorf("list the profiles: %w", err)
	}
	out := signedOut(ctx, deps, profiles)
	profiles = slices.DeleteFunc(slices.Clone(profiles), func(profile string) bool { return slices.Contains(out, profile) })
	candidates, _ := candidatesOf(ctx, deps, profiles)
	answers := make([]pastAnswer, 0, len(past))
	for _, one := range past {
		use, err := deps.Usage(one.ID)
		if err != nil && !errors.Is(err, limits.ErrNoUse) {
			slog.ErrorContext(ctx, "read the use of a session", "error", err)
		}
		holding := slices.DeleteFunc(slices.Clone(candidates), func(c limits.Candidate) bool { return !slices.Contains(one.Profiles, c.Profile) })
		answers = append(answers, pastAnswer{Past: one, Advice: limits.Advise(one.Tokens, use, holding, time.Now())})
	}
	return answers, nil
}

func conversationRoutes(mux *http.ServeMux, deps Deps) {
	refuse := func(w http.ResponseWriter, r *http.Request, err error) {
		status, message := http.StatusInternalServerError, "could not reach the conversations"
		switch {
		case errors.Is(err, projects.ErrUnknown), errors.Is(err, session.ErrNoTranscript):
			status, message = http.StatusNotFound, err.Error()
		case errors.Is(err, session.ErrStillOpen):
			status, message = http.StatusConflict, err.Error()
		case errors.Is(err, terminal.ErrInvalidRequest):
			status, message = http.StatusBadRequest, err.Error()
		case errors.Is(err, terminal.ErrTooMany):
			status, message = http.StatusTooManyRequests, err.Error()
		default:
			slog.ErrorContext(r.Context(), "reach the past conversations", "error", err)
		}
		writeJSON(w, status, map[string]string{"error": message})
	}
	mux.HandleFunc("GET /api/projects/{project}/conversations", func(w http.ResponseWriter, r *http.Request) {
		folder, err := deps.Projects.FolderOf(r.PathValue("project"))
		if err != nil {
			refuse(w, r, err)
			return
		}
		past, err := deps.Past.Past(r.Context(), folder)
		if err != nil {
			refuse(w, r, err)
			return
		}
		answers, err := advised(r.Context(), deps, past)
		if err != nil {
			refuse(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string][]pastAnswer{"conversations": answers})
	})
	mux.HandleFunc("POST /api/projects/{project}/conversations/{id}/resume", func(w http.ResponseWriter, r *http.Request) {
		var req takeover.ResumeRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, requestBodyLimit)).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the body is not a resume request"})
			return
		}
		folder, err := deps.Projects.FolderOf(r.PathValue("project"))
		if err != nil {
			refuse(w, r, err)
			return
		}
		info, started, err := deps.Resumer.Resume(r.Context(), folder, r.PathValue("id"), req)
		if err != nil {
			refuse(w, r, err)
			return
		}
		status := http.StatusOK
		if started {
			status = http.StatusCreated
		}
		writeJSON(w, status, info)
	})
}
