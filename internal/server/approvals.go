package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/chrismoussounda/control-room/internal/approvals"
)

const wordLimit = 1000

type ApprovalBook interface {
	Waiting() ([]approvals.Request, error)
	Find(id string) (approvals.Request, error)
	Answer(ctx context.Context, id string, answer approvals.Answer) (approvals.Request, error)
}

type approvalView struct {
	ID      string           `json:"id"`
	Action  approvals.Action `json:"action"`
	Project string           `json:"project"`
	Branch  string           `json:"branch"`
	Commit  string           `json:"commit"`
	Base    string           `json:"base"`
	Title   string           `json:"title"`
	AskedAt time.Time        `json:"askedAt"`
}

type approvalWhole struct {
	approvalView
	Body   string `json:"body"`
	Checks string `json:"checks"`
	approvals.Counts
	Commits []approvals.Commit `json:"commits"`
	Diff    approvals.Diff     `json:"diff"`
}

func approvalRoutes(mux *http.ServeMux, deps Deps) {
	mux.HandleFunc("GET /api/approvals", func(w http.ResponseWriter, r *http.Request) {
		requests, err := deps.Approvals.Waiting()
		if err != nil {
			refuseApproval(w, r, err)
			return
		}
		views := make([]approvalView, 0, len(requests))
		for _, request := range requests {
			views = append(views, viewOf(request))
		}
		writeJSON(w, http.StatusOK, map[string][]approvalView{"approvals": views})
	})
	mux.HandleFunc("GET /api/approvals/{id}", func(w http.ResponseWriter, r *http.Request) {
		request, err := deps.Approvals.Find(r.PathValue("id"))
		if err != nil {
			refuseApproval(w, r, err)
			return
		}
		whole := approvalWhole{approvalView: viewOf(request), Body: request.Body, Checks: request.Checks}
		if whole.Counts, err = request.Counts(r.Context()); err == nil {
			whole.Commits, err = request.Commits(r.Context())
		}
		if err == nil {
			whole.Diff, err = request.Diff(r.Context())
		}
		if err != nil {
			refuseApproval(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, whole)
	})
	mux.HandleFunc("POST /api/approvals/{id}/answer", func(w http.ResponseWriter, r *http.Request) {
		var asked struct {
			Yes  *bool  `json:"yes"`
			Word string `json:"word"`
		}
		err := json.NewDecoder(http.MaxBytesReader(w, r.Body, requestBodyLimit)).Decode(&asked)
		if err != nil || asked.Yes == nil || len(asked.Word) > wordLimit {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the body is not an answer"})
			return
		}
		answer := approvals.Answer{Yes: *asked.Yes, Word: strings.TrimSpace(asked.Word), At: time.Now().UTC()}
		request, err := deps.Approvals.Answer(r.Context(), r.PathValue("id"), answer)
		if err != nil {
			refuseApproval(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, viewOf(request))
	})
}

func viewOf(request approvals.Request) approvalView {
	return approvalView{
		ID: request.ID, Action: request.Action, Project: path.Base(request.Folder), Branch: request.Branch,
		Commit: request.Commit, Base: request.Base, Title: request.Title, AskedAt: request.AskedAt,
	}
}

func refuseApproval(w http.ResponseWriter, r *http.Request, err error) {
	for known, status := range map[error]int{
		approvals.ErrGone: http.StatusNotFound, approvals.ErrAnswered: http.StatusGone, approvals.ErrMoved: http.StatusConflict,
	} {
		if errors.Is(err, known) {
			writeJSON(w, status, map[string]string{"error": known.Error()})
			return
		}
	}
	slog.ErrorContext(r.Context(), "handle a request for approval", "error", err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not read or answer the request"})
}
