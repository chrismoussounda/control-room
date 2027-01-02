package hub

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/chrismoussounda/control-room/internal/auth"
	"github.com/chrismoussounda/control-room/internal/store"
)

const (
	relayTimeout      = 15 * time.Second
	relayRequestLimit = 64 << 10
	relayAnswerLimit  = 1 << 20
	// Claude Code takes pictures of 5 MB at most, before they are encoded; a whole message stays under that.
	relayWholeLimit   = 8 << 20
	relayWholeTimeout = 2 * time.Minute
	pictureTag        = `"kept"`
	journalShown      = 100
)

func (h *Hub) machineRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/machines", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string][]Machine{"machines": h.Machines()})
	})
	mux.HandleFunc("POST /api/machines/codes", func(w http.ResponseWriter, r *http.Request) {
		h.issueCode(w, r, auth.PurposeMachine)
	})
	mux.HandleFunc("DELETE /api/machines/{machine}", h.revoke)

	mux.HandleFunc("GET /api/machines/{machine}/profiles", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, "/api/profiles")
	})
	for _, method := range []string{http.MethodGet, http.MethodPut} {
		mux.HandleFunc(method+" /api/machines/{machine}/busy", func(w http.ResponseWriter, r *http.Request) {
			h.relay(w, r, "/api/busy")
		})
	}
	mux.HandleFunc("GET /api/machines/{machine}/load", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, "/api/load")
	})
	mux.HandleFunc("GET /api/machines/{machine}/turns", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, "/api/turns")
	})
	mux.HandleFunc("POST /api/machines/{machine}/turns/{job}/first", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, "/api/turns/"+url.PathEscape(r.PathValue("job"))+"/first")
	})
	mux.HandleFunc("POST /api/machines/{machine}/turns/{job}/stop", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, "/api/turns/"+url.PathEscape(r.PathValue("job"))+"/stop")
	})
	mux.HandleFunc("GET /api/machines/{machine}/approvals", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, "/api/approvals")
	})
	mux.HandleFunc("GET /api/machines/{machine}/approvals/{approval}", func(w http.ResponseWriter, r *http.Request) {
		h.relayWhole(w, r, "", "/api/approvals/"+url.PathEscape(r.PathValue("approval")))
	})
	mux.HandleFunc("GET /api/machines/{machine}/approvals/{approval}/checks", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, "/api/approvals/"+url.PathEscape(r.PathValue("approval"))+"/checks")
	})
	mux.HandleFunc("GET /api/machines/{machine}/approvals/{approval}/checks/{at}/log", func(w http.ResponseWriter, r *http.Request) {
		h.relayWhole(w, r, "", "/api/approvals/"+url.PathEscape(r.PathValue("approval"))+"/checks/"+url.PathEscape(r.PathValue("at"))+"/log")
	})
	mux.HandleFunc("POST /api/machines/{machine}/approvals/{approval}/answer", func(w http.ResponseWriter, r *http.Request) {
		status, asked, answer := h.relay(w, r, "/api/approvals/"+url.PathEscape(r.PathValue("approval"))+"/answer")
		if status == http.StatusOK {
			kind, detail := answered(asked, answer)
			h.record(r, kind, r.PathValue("machine"), detail)
		}
	})
	mux.HandleFunc("GET /api/machines/{machine}/absence", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, "/api/absence")
	})
	mux.HandleFunc("GET /api/machines/{machine}/terminals", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, "/api/terminals")
	})
	mux.HandleFunc("POST /api/machines/{machine}/terminals", func(w http.ResponseWriter, r *http.Request) {
		status, asked, answer := h.relay(w, r, "/api/terminals")
		if status == http.StatusCreated {
			h.record(r, store.KindTerminalOpened, r.PathValue("machine"), h.opened(r.PathValue("machine"), asked, answer))
		}
	})
	mux.HandleFunc("DELETE /api/machines/{machine}/terminals/{terminal}", func(w http.ResponseWriter, r *http.Request) {
		status, _, _ := h.relay(w, r, "/api/terminals/"+url.PathEscape(r.PathValue("terminal")))
		if status == http.StatusNoContent {
			h.record(r, store.KindTerminalClosed, r.PathValue("machine"), h.closed(r.PathValue("machine"), r.PathValue("terminal")))
		}
	})
	mux.HandleFunc("GET /api/machines/{machine}/sessions/{session}/subagents", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, "/api/sessions/"+url.PathEscape(r.PathValue("session"))+"/subagents")
	})
	mux.HandleFunc("GET /api/machines/{machine}/sessions/{session}/messages", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, "/api/sessions/"+url.PathEscape(r.PathValue("session"))+"/messages?"+r.URL.Query().Encode())
	})
	mux.HandleFunc("GET /api/machines/{machine}/sessions/{session}/messages/{message}", func(w http.ResponseWriter, r *http.Request) {
		h.relayWhole(w, r, "", "/api/sessions/"+url.PathEscape(r.PathValue("session"))+"/messages/"+
			url.PathEscape(r.PathValue("message"))+"?"+r.URL.Query().Encode())
	})
	mux.HandleFunc("GET /api/machines/{machine}/sessions/{session}/images/{message}/{index}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// The browser asks each time, so that a closed login shows nothing; but what a transcript holds
		// at one place never changes, so a copy it already has is still right.
		if r.Header.Get("If-None-Match") == pictureTag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		h.relayWhole(w, r, pictureTag, "/api/sessions/"+url.PathEscape(r.PathValue("session"))+"/images/"+
			url.PathEscape(r.PathValue("message"))+"/"+url.PathEscape(r.PathValue("index"))+"?"+r.URL.Query().Encode())
	})
	mux.HandleFunc("POST /api/machines/{machine}/sessions/{session}/takeover", func(w http.ResponseWriter, r *http.Request) {
		status, asked, answer := h.relay(w, r, "/api/sessions/"+url.PathEscape(r.PathValue("session"))+"/takeover")
		if status == http.StatusCreated {
			h.record(r, store.KindSessionTaken, r.PathValue("machine"), h.opened(r.PathValue("machine"), asked, answer))
		}
	})
	mux.HandleFunc("POST /api/machines/{machine}/sessions/{session}/reply", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, "/api/sessions/"+url.PathEscape(r.PathValue("session"))+"/reply")
	})
	mux.HandleFunc("GET /api/machines/{machine}/sessions/{session}/questions", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, "/api/sessions/"+url.PathEscape(r.PathValue("session"))+"/questions")
	})
	mux.HandleFunc("POST /api/machines/{machine}/sessions/{session}/questions/{question}", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, "/api/sessions/"+url.PathEscape(r.PathValue("session"))+"/questions/"+url.PathEscape(r.PathValue("question")))
	})
	mux.HandleFunc("GET /api/machines/{machine}/sessions/{session}/usage", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, "/api/sessions/"+url.PathEscape(r.PathValue("session"))+"/usage")
	})
	mux.HandleFunc("GET /api/machines/{machine}/sessions/{session}/commands", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, "/api/sessions/"+url.PathEscape(r.PathValue("session"))+"/commands")
	})
	mux.HandleFunc("GET /api/machines/{machine}/sessions/{session}/dialog", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, "/api/sessions/"+url.PathEscape(r.PathValue("session"))+"/dialog")
	})
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		mux.HandleFunc(method+" /api/machines/{machine}/sessions/{session}/aside", func(w http.ResponseWriter, r *http.Request) {
			h.relay(w, r, "/api/sessions/"+url.PathEscape(r.PathValue("session"))+"/aside")
		})
	}
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		mux.HandleFunc(method+" /api/machines/{machine}/sessions/{session}/mode", func(w http.ResponseWriter, r *http.Request) {
			h.relay(w, r, "/api/sessions/"+url.PathEscape(r.PathValue("session"))+"/mode")
		})
	}
	mux.HandleFunc("GET /api/machines/{machine}/browser", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, "/api/browser")
	})
	mux.HandleFunc("GET /api/machines/{machine}/browser/{space}/picture", func(w http.ResponseWriter, r *http.Request) {
		h.relayWhole(w, r, "", "/api/browser/"+url.PathEscape(r.PathValue("space"))+"/picture?"+r.URL.Query().Encode())
	})
	mux.HandleFunc("POST /api/machines/{machine}/browser/{space}/actions", func(w http.ResponseWriter, r *http.Request) {
		h.relayWhole(w, r, "", "/api/browser/"+url.PathEscape(r.PathValue("space"))+"/actions")
	})
	mux.HandleFunc("GET /api/machines/{machine}/projects", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, "/api/projects")
	})
	mux.HandleFunc("GET /api/machines/{machine}/projects/{project}/conversations", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, "/api/projects/"+url.PathEscape(r.PathValue("project"))+"/conversations")
	})
	mux.HandleFunc("POST /api/machines/{machine}/projects/{project}/conversations/{session}/resume", func(w http.ResponseWriter, r *http.Request) {
		status, asked, answer := h.relay(w, r, "/api/projects/"+url.PathEscape(r.PathValue("project"))+"/conversations/"+url.PathEscape(r.PathValue("session"))+"/resume")
		if status == http.StatusCreated {
			h.record(r, store.KindTerminalOpened, r.PathValue("machine"), h.opened(r.PathValue("machine"), asked, answer))
		}
	})
	mux.HandleFunc("GET /api/machines/{machine}/projects/{project}/handoff", func(w http.ResponseWriter, r *http.Request) {
		h.relayWhole(w, r, "", "/api/projects/"+url.PathEscape(r.PathValue("project"))+"/handoff")
	})
	h.fileRoutes(mux)
	mux.HandleFunc("GET /api/machines/{machine}/pulls", func(w http.ResponseWriter, r *http.Request) {
		h.relay(w, r, "/api/pulls")
	})
	mux.HandleFunc("GET /api/journal", func(w http.ResponseWriter, r *http.Request) {
		entries, err := h.store.Journal(r.Context(), journalShown)
		if err != nil {
			slog.ErrorContext(r.Context(), "read the journal", "error", err)
			writeError(w, http.StatusInternalServerError, "could not read the journal")
			return
		}
		writeJSON(w, http.StatusOK, map[string][]store.Entry{"entries": entries})
	})
}

// Never fails the request: what was asked has already been done.
func (h *Hub) record(r *http.Request, kind, machineID, detail string) {
	h.mu.Lock()
	name := h.machines[machineID].Name
	h.mu.Unlock()
	h.recordNamed(r, kind, name, detail)
}

func (h *Hub) recordNamed(r *http.Request, kind, machineName, detail string) {
	entry := store.Entry{At: h.now().UTC(), Kind: kind, Machine: machineName, Detail: detail}
	// What is recorded has been done, whether or not the client is still there to hear of it.
	if err := h.store.Record(context.WithoutCancel(r.Context()), entry); err != nil {
		slog.ErrorContext(r.Context(), "write the journal", "error", err)
	}
}

func (h *Hub) opened(machineID string, asked, answer []byte) string {
	var request struct {
		Cwd string `json:"cwd"`
	}
	var info struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	}
	_ = json.Unmarshal(asked, &request)
	_ = json.Unmarshal(answer, &info)
	h.mu.Lock()
	if h.titles[machineID] == nil {
		h.titles[machineID] = map[string]string{}
	}
	h.titles[machineID][info.ID] = info.Title
	h.mu.Unlock()
	if request.Cwd == "" {
		return info.Title
	}
	return info.Title + " in " + request.Cwd
}

func answered(asked, answer []byte) (kind, detail string) {
	var given struct {
		Yes bool `json:"yes"`
	}
	var request struct {
		Action  string `json:"action"`
		Title   string `json:"title"`
		Project string `json:"project"`
		Branch  string `json:"branch"`
		Commit  string `json:"commit"`
	}
	_ = json.Unmarshal(asked, &given)
	_ = json.Unmarshal(answer, &request)
	kind = store.KindApprovalNo
	if given.Yes {
		kind = store.KindApprovalYes
	}
	if request.Commit == "" {
		return kind, fmt.Sprintf("%s: %s in %s", request.Action, request.Title, request.Project)
	}
	return kind, fmt.Sprintf("%s %s at %.10s in %s", request.Action, request.Branch, request.Commit, request.Project)
}

// A terminal started before the hub did has only its id.
func (h *Hub) closed(machineID, terminalID string) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	title, known := h.titles[machineID][terminalID]
	delete(h.titles[machineID], terminalID)
	if !known {
		return terminalID
	}
	return title
}

func (h *Hub) issueCode(w http.ResponseWriter, r *http.Request, purpose string) {
	code, expiresAt, err := h.codes.Issue(r.Context(), purpose)
	if err != nil {
		slog.ErrorContext(r.Context(), "issue a code", "purpose", purpose, "error", err)
		writeError(w, http.StatusInternalServerError, "could not issue a code")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"code": code, "expiresAt": expiresAt})
}

func (h *Hub) revoke(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("machine")
	// A client that leaves midway must not leave a machine that is removed but still linked.
	err := h.store.RemoveMachine(context.WithoutCancel(r.Context()), id)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		slog.ErrorContext(r.Context(), "revoke a machine", "error", err)
		writeError(w, http.StatusInternalServerError, "could not revoke the machine")
		return
	}
	h.mu.Lock()
	machine, known := h.machines[id]
	link := h.links[id]
	delete(h.links, id)
	delete(h.machines, id)
	delete(h.sessions, id)
	delete(h.titles, id)
	delete(h.waiting, id)
	h.mu.Unlock()
	if !known {
		writeError(w, http.StatusNotFound, "unknown machine")
		return
	}
	if link != nil {
		_ = link.Close()
	}
	h.machinesChanged()
	h.recordNamed(r, store.KindMachineRevoked, machine.Name, "")
	w.WriteHeader(http.StatusNoContent)
}

// The status is 0 when the agent was not reached.
func (h *Hub) relay(w http.ResponseWriter, r *http.Request, agentPath string) (status int, asked, answer []byte) {
	// A client that hangs up must not hide from the journal what its request went on to do.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), relayTimeout)
	defer cancel()
	return h.relayUpTo(ctx, relaySizes{relayRequestLimit, relayAnswerLimit}, w, r, "", agentPath)
}

func (h *Hub) relayWhole(w http.ResponseWriter, r *http.Request, tag, agentPath string) {
	ctx, cancel := context.WithTimeout(r.Context(), relayWholeTimeout)
	defer cancel()
	if err := http.NewResponseController(w).SetWriteDeadline(time.Now().Add(2 * relayWholeTimeout)); err != nil {
		slog.WarnContext(r.Context(), "give a long answer more time", "error", err)
	}
	h.relayUpTo(ctx, relaySizes{relayRequestLimit, relayWholeLimit}, w, r, tag, agentPath)
}

type relaySizes struct{ ask, answer int64 }

func (h *Hub) relayUpTo(ctx context.Context, sizes relaySizes, w http.ResponseWriter, r *http.Request, tag, agentPath string) (status int, asked, answer []byte) {
	link, known := h.link(r.PathValue("machine"))
	if !known {
		writeError(w, http.StatusNotFound, "unknown machine")
		return 0, nil, nil
	}
	if link == nil {
		writeError(w, http.StatusServiceUnavailable, "machine offline")
		return 0, nil, nil
	}
	asked, err := io.ReadAll(http.MaxBytesReader(w, r.Body, sizes.ask))
	if err != nil {
		if tooLarge := new(http.MaxBytesError); errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, "the request is too large")
		} else {
			writeError(w, http.StatusRequestTimeout, "the request did not arrive whole")
		}
		return 0, nil, nil
	}
	// The host is a placeholder: the link's client reaches the agent whatever the name, so the
	// request cannot be steered to another server.
	//nolint:gosec
	req, err := http.NewRequestWithContext(ctx, r.Method, "http://agent"+agentPath, bytes.NewReader(asked))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not relay the request")
		return 0, nil, nil
	}
	if contentType := r.Header.Get("Content-Type"); contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := link.Client().Do(req) //nolint:gosec
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "machine offline")
		return 0, nil, nil
	}
	defer resp.Body.Close() //nolint:errcheck
	answer, err = io.ReadAll(io.LimitReader(resp.Body, sizes.answer+1))
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "machine offline")
		return 0, nil, nil
	}
	if int64(len(answer)) > sizes.answer {
		writeError(w, http.StatusBadGateway, "the answer is too large")
		return 0, nil, nil
	}
	if contentType := resp.Header.Get("Content-Type"); contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	if tag != "" && resp.StatusCode == http.StatusOK {
		w.Header().Set("Cache-Control", "private, no-cache")
		w.Header().Set("ETag", tag)
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = w.Write(answer)
	return resp.StatusCode, asked, answer
}
