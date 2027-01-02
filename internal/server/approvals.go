package server

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/chrismoussounda/control-room/internal/approvals"
	"github.com/chrismoussounda/control-room/internal/checks"
)

const wordLimit = 1000

type ApprovalBook interface {
	Waiting() ([]approvals.Request, error)
	Find(id string) (approvals.Request, error)
	Answer(ctx context.Context, id string, answer approvals.Answer) (approvals.Request, error)
}

type CheckResults interface {
	Get(key string) (checks.Result, bool, error)
	Log(key string) (text string, cut bool, err error)
}

type checkView struct {
	Commit string       `json:"commit"`
	Name   string       `json:"name"`
	Light  bool         `json:"light"`
	State  checks.State `json:"state"`
	Took   int64        `json:"tookMs"`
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
	Passkey bool             `json:"passkey"`
}

type approvalWhole struct {
	approvalView
	Body    string `json:"body"`
	Command string `json:"command"`
	Checks  string `json:"checks"`
	Seal    string `json:"seal"`
	Folder  string `json:"folder"`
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
		whole := approvalWhole{approvalView: viewOf(request), Body: request.Body, Command: request.Command, Checks: request.Checks, Seal: request.Seal(), Folder: request.Folder}
		if request.Commit == "" {
			whole.Commits = []approvals.Commit{}
			writeJSON(w, http.StatusOK, whole)
			return
		}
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
	mux.HandleFunc("GET /api/approvals/{id}/checks", func(w http.ResponseWriter, r *http.Request) {
		request, err := deps.Approvals.Find(r.PathValue("id"))
		if err != nil {
			refuseApproval(w, r, err)
			return
		}
		views := make([]checkView, 0, len(request.Wants))
		for _, want := range request.Wants {
			result, _, err := deps.Checks.Get(want.Key)
			if err != nil {
				refuseApproval(w, r, err)
				return
			}
			views = append(views, checkView{
				Commit: want.Commit, Name: want.Check, Light: want.Light, State: result.State, Took: result.Took.Milliseconds(),
			})
		}
		writeJSON(w, http.StatusOK, map[string][]checkView{"checks": views})
	})
	mux.HandleFunc("GET /api/approvals/{id}/checks/{at}/log", func(w http.ResponseWriter, r *http.Request) {
		request, err := deps.Approvals.Find(r.PathValue("id"))
		if err != nil {
			refuseApproval(w, r, err)
			return
		}
		at, err := strconv.Atoi(r.PathValue("at"))
		if err != nil || at < 0 || at >= len(request.Wants) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "no such check"})
			return
		}
		text, cut, err := deps.Checks.Log(request.Wants[at].Key)
		if errors.Is(err, fs.ErrNotExist) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "this check has no log"})
			return
		}
		if err != nil {
			refuseApproval(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"text": text, "cut": cut})
	})
	mux.HandleFunc("POST /api/approvals/{id}/answer", func(w http.ResponseWriter, r *http.Request) {
		var asked struct {
			Yes     *bool  `json:"yes"`
			Word    string `json:"word"`
			Passkey bool   `json:"passkey"`
			Seal    string `json:"seal"`
		}
		err := json.NewDecoder(http.MaxBytesReader(w, r.Body, requestBodyLimit)).Decode(&asked)
		if err != nil || asked.Yes == nil || len(asked.Word) > wordLimit {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the body is not an answer"})
			return
		}
		answer := approvals.Answer{Yes: *asked.Yes, Word: strings.TrimSpace(asked.Word), At: time.Now().UTC(), Passkey: asked.Passkey, Seal: asked.Seal}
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
		ID: request.ID, Action: request.Action, Project: request.Project(), Branch: request.Branch,
		Commit: request.Commit, Base: request.Base, Title: request.Title, AskedAt: request.AskedAt, Passkey: request.Action.NeedsPasskey(),
	}
}

func refuseApproval(w http.ResponseWriter, r *http.Request, err error) {
	for known, status := range map[error]int{
		approvals.ErrGone: http.StatusNotFound, approvals.ErrAnswered: http.StatusGone, approvals.ErrMoved: http.StatusConflict,
		approvals.ErrChanged: http.StatusConflict, approvals.ErrPasskey: http.StatusForbidden,
	} {
		if errors.Is(err, known) {
			writeJSON(w, status, map[string]string{"error": known.Error()})
			return
		}
	}
	slog.ErrorContext(r.Context(), "handle a request for approval", "error", err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not read or answer the request"})
}
