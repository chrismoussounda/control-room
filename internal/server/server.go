package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strings"

	"github.com/coder/websocket"

	"github.com/chrismoussounda/control-room/internal/limits"
	"github.com/chrismoussounda/control-room/internal/load"
	"github.com/chrismoussounda/control-room/internal/session"
	"github.com/chrismoussounda/control-room/internal/terminal"
)

type SessionLister interface {
	List(ctx context.Context) ([]session.Session, error)
}

type Deps struct {
	Sessions  SessionLister
	Messages  MessageReader
	Takeover  SessionTaker
	Reply     SessionReplier
	Feed      *session.Feed
	Profiles  func() ([]string, error)
	Limits    func(profile string) (limits.Limits, error)
	SignedIn  func(profile string) (bool, error)
	Working   func(ctx context.Context) (map[string]int, error)
	Load      func(ctx context.Context) (load.Machine, error)
	Launcher  TerminalLauncher
	Terminals *terminal.Manager
	Busy      BusyKeeper
	Turns     TurnBook
	Approvals ApprovalBook
	Questions QuestionBook
	Aside     SideQuestions
	Checks    CheckResults
	Browser   SharedBrowser
	Commands  CommandBook
	Incoming  MessageTaker
	Projects  ProjectBook
	Past      PastLister
	Resumer   SessionResumer
	Usage     func(sessionID string) (limits.SessionUse, error)
}

func New(deps Deps) http.Handler {
	// Without this, any web page open in the browser could start a terminal with a plain form post.
	return loopbackHostOnly(http.NewCrossOriginProtection().Handler(API(deps)))
}

// API has no guard of its own: it is for a caller that has already decided who may come in, as the
// hub does for the requests it relays.
func API(deps Deps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/sessions", func(w http.ResponseWriter, r *http.Request) {
		list, err := deps.Sessions.List(r.Context())
		if err != nil {
			slog.ErrorContext(r.Context(), "list the sessions", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not list the sessions"})
			return
		}
		writeJSON(w, http.StatusOK, map[string][]session.Session{"sessions": list})
	})
	mux.HandleFunc("GET /api/sessions/stream", func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow() //nolint:errcheck
		streamSessions(conn.CloseRead(r.Context()), conn, deps.Feed)
	})
	messageRoutes(mux, deps)
	takeoverRoutes(mux, deps)
	replyRoutes(mux, deps)
	profileRoutes(mux, deps)
	terminalRoutes(mux, deps)
	busyRoutes(mux, deps)
	loadRoutes(mux, deps)
	turnRoutes(mux, deps)
	approvalRoutes(mux, deps)
	questionRoutes(mux, deps)
	asideRoutes(mux, deps)
	browserRoutes(mux, deps)
	commandRoutes(mux, deps)
	incomingRoutes(mux, deps)
	projectRoutes(mux, deps)
	conversationRoutes(mux, deps)
	usageRoutes(mux, deps)
	return mux
}

// A page on another site can reach a loopback server through DNS rebinding; its requests carry that site's Host.
func loopbackHostOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(r.Host); err == nil {
			host = h
		}
		if !isLoopbackHost(strings.Trim(host, "[]")) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "host not allowed"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isLoopbackHost(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func CheckAddr(ctx context.Context, addr string) error {
	_, err := loopbackListenAddr(ctx, addr)
	return err
}

// The API has no authentication yet, so it listens only where other machines cannot reach it.
func loopbackListenAddr(ctx context.Context, addr string) (string, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "", fmt.Errorf("read the address %q: %w", addr, err)
	}
	if ip := net.ParseIP(host); ip != nil {
		if !ip.IsLoopback() {
			return "", fmt.Errorf("address %q is not a loopback address", addr)
		}
		return addr, nil
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return "", fmt.Errorf("resolve %q: %w", host, err)
	}
	if len(ips) == 0 {
		return "", fmt.Errorf("address %q resolves to nothing", addr)
	}
	listenIP := ips[0].IP
	for _, ip := range ips {
		if !ip.IP.IsLoopback() {
			return "", fmt.Errorf("address %q resolves outside the loopback interface", addr)
		}
		// Clients that are given 127.0.0.1 cannot reach a server that listens on ::1 only.
		if listenIP.To4() == nil && ip.IP.To4() != nil {
			listenIP = ip.IP
		}
	}
	return net.JoinHostPort(listenIP.String(), port), nil
}

// Every frame is the whole list, in the shape of the sessions endpoint.
func streamSessions(ctx context.Context, conn *websocket.Conn, feed *session.Feed) {
	current, known, updates, cancel := feed.Subscribe()
	defer cancel()
	if known && writeSessions(ctx, conn, current) != nil {
		return
	}
	for {
		select {
		case <-ctx.Done():
			return
		case list := <-updates:
			if writeSessions(ctx, conn, list) != nil {
				return
			}
		}
	}
}

func writeSessions(ctx context.Context, conn *websocket.Conn, list []session.Session) error {
	frame, err := json.Marshal(map[string][]session.Session{"sessions": list})
	if err != nil {
		return err
	}
	return writeFrame(ctx, conn, websocket.MessageText, frame)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
