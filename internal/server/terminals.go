package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/coder/websocket"

	"github.com/chrismoussounda/control-room/internal/terminal"
)

const (
	requestBodyLimit = 4 << 10
	inputFrameLimit  = 64 << 10
	frameWriteLimit  = 10 * time.Second
)

type TerminalLauncher interface {
	Spec(req terminal.Request) (terminal.Spec, error)
}

type controlMessage struct {
	Type string `json:"type"`
	Cols int    `json:"cols,omitempty"`
	Rows int    `json:"rows,omitempty"`
	Code int    `json:"code"`
}

func terminalRoutes(mux *http.ServeMux, deps Deps) {
	mux.HandleFunc("GET /api/profiles", func(w http.ResponseWriter, r *http.Request) {
		profiles, err := deps.Profiles()
		if err != nil {
			slog.ErrorContext(r.Context(), "list the profiles", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not list the profiles"})
			return
		}
		writeJSON(w, http.StatusOK, map[string][]string{"profiles": profiles})
	})

	mux.HandleFunc("GET /api/terminals", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string][]terminal.Info{"terminals": deps.Terminals.List()})
	})

	mux.HandleFunc("POST /api/terminals", func(w http.ResponseWriter, r *http.Request) {
		var req terminal.Request
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, requestBodyLimit)).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the body is not a terminal request"})
			return
		}
		spec, err := deps.Launcher.Spec(req)
		if errors.Is(err, terminal.ErrInvalidRequest) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if err != nil {
			slog.ErrorContext(r.Context(), "prepare a terminal", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not prepare the terminal"})
			return
		}
		term, err := deps.Terminals.Start(spec)
		if errors.Is(err, terminal.ErrTooMany) {
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": err.Error()})
			return
		}
		if err != nil {
			slog.ErrorContext(r.Context(), "start a terminal", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not start the terminal"})
			return
		}
		writeJSON(w, http.StatusCreated, term.Info())
	})

	mux.HandleFunc("DELETE /api/terminals/{id}", func(w http.ResponseWriter, r *http.Request) {
		if err := deps.Terminals.Close(r.PathValue("id")); err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("GET /api/terminals/{id}/stream", func(w http.ResponseWriter, r *http.Request) {
		term, err := deps.Terminals.Get(r.PathValue("id"))
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		// Accept refuses an Origin that is not the request host: a WebSocket is not covered by the
		// browser's same-origin rule, so this check is what keeps other sites out of the terminal.
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow() //nolint:errcheck
		conn.SetReadLimit(inputFrameLimit)
		streamTerminal(r.Context(), conn, term)
	})
}

// Terminal bytes travel in binary frames, control messages (resize and claim in; replay, ready, answers
// and exit out) in JSON text frames.
func streamTerminal(ctx context.Context, conn *websocket.Conn, term *terminal.Terminal) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	replay, output, detach := term.Attach()
	defer detach()

	go func() {
		defer cancel()
		readInput(ctx, conn, term, output)
	}()

	// The replay holds the questions programs once asked the terminal. Answered again, they would
	// reach the program as typed text, so the page is told whether anybody has answered them, where
	// the replay ends, and whether it is the page that answers the live ones.
	if writeFrame(ctx, conn, websocket.MessageText, boolFrame("replay", "answer", term.AnswersReplay(output))) != nil {
		return
	}
	if len(replay) > 0 && writeFrame(ctx, conn, websocket.MessageBinary, replay) != nil {
		return
	}
	roles := term.Roles(output)
	answers := false
	select {
	case answers = <-roles:
	default:
	}
	if writeFrame(ctx, conn, websocket.MessageText, boolFrame("ready", "answers", answers)) != nil {
		return
	}
	for {
		select {
		case <-ctx.Done():
			return
		case answers := <-roles:
			if writeFrame(ctx, conn, websocket.MessageText, boolFrame("answers", "value", answers)) != nil {
				return
			}
		case chunk, open := <-output:
			if !open {
				endStream(ctx, conn, term, output)
				return
			}
			if writeFrame(ctx, conn, websocket.MessageBinary, chunk) != nil {
				return
			}
		}
	}
}

func endStream(ctx context.Context, conn *websocket.Conn, term *terminal.Terminal, output <-chan []byte) {
	info := term.Info()
	// A reader cut off just before the exit has not seen the end of the output: it must come back for the replay.
	if !info.Exited || term.FellBehind(output) {
		_ = conn.Close(websocket.StatusTryAgainLater, "the reader fell behind")
		return
	}
	if exit, err := json.Marshal(controlMessage{Type: "exit", Code: info.ExitCode}); err == nil {
		_ = writeFrame(ctx, conn, websocket.MessageText, exit)
	}
	_ = conn.Close(websocket.StatusNormalClosure, "the terminal has exited")
}

func boolFrame(kind, field string, value bool) []byte {
	return []byte(`{"type":"` + kind + `","` + field + `":` + strconv.FormatBool(value) + `}`)
}

func readInput(ctx context.Context, conn *websocket.Conn, term *terminal.Terminal, output <-chan []byte) {
	for {
		kind, data, err := conn.Read(ctx)
		if err != nil {
			return
		}
		if kind == websocket.MessageBinary {
			if term.Write(data) != nil {
				return
			}
			continue
		}
		var msg controlMessage
		if json.Unmarshal(data, &msg) != nil {
			continue
		}
		switch msg.Type {
		case "resize":
			_ = term.Resize(msg.Cols, msg.Rows)
		case "claim":
			term.Claim(output)
		}
	}
}

func writeFrame(ctx context.Context, conn *websocket.Conn, kind websocket.MessageType, data []byte) error {
	ctx, cancel := context.WithTimeout(ctx, frameWriteLimit)
	defer cancel()
	return conn.Write(ctx, kind, data)
}
