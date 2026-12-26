package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/chrismoussounda/control-room/internal/session"
	"github.com/chrismoussounda/control-room/internal/terminal"
)

const streamTimeout = 20 * time.Second

type fakeLauncher struct{}

func (fakeLauncher) Spec(req terminal.Request) (terminal.Spec, error) {
	if req.Kind != terminal.KindShell {
		return terminal.Spec{}, fmt.Errorf("%w: unknown kind %q", terminal.ErrInvalidRequest, req.Kind)
	}
	spec := terminal.Spec{Title: "test shell", Command: "sh", Cols: req.Cols, Rows: req.Rows}
	if runtime.GOOS == "windows" {
		spec.Command, spec.Args = "cmd.exe", []string{"/d", "/q"}
	}
	return spec, nil
}

func startTerminalServer(t *testing.T) *httptest.Server {
	t.Helper()
	terminals := terminal.NewManager()
	srv := httptest.NewServer(New(Deps{
		Sessions:  fakeLister{},
		Feed:      session.NewFeed(),
		Profiles:  func() ([]string, error) { return []string{"claude", "claude-profile2"}, nil },
		Launcher:  fakeLauncher{},
		Terminals: terminals,
	}))
	t.Cleanup(func() {
		terminals.CloseAll()
		srv.Close()
	})
	return srv
}

func do(t *testing.T, method, url, body string, headers map[string]string) (int, []byte) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close() //nolint:errcheck
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(res.Body); err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, buf.Bytes()
}

func createTerminal(t *testing.T, srv *httptest.Server) terminal.Info {
	t.Helper()
	status, body := do(t, http.MethodPost, srv.URL+"/api/terminals", `{"kind":"shell","cols":90,"rows":30}`, nil)
	if status != http.StatusCreated {
		t.Fatalf("create: status %d, body %s", status, body)
	}
	var info terminal.Info
	if err := json.Unmarshal(body, &info); err != nil || info.ID == "" {
		t.Fatalf("create: body %s (%v)", body, err)
	}
	return info
}

func TestSessionsStreamSendsTheListAndEveryChange(t *testing.T) {
	feed := session.NewFeed()
	feed.Publish([]session.Session{{ID: "a", Status: session.StatusBusy}})
	srv := httptest.NewServer(New(Deps{Sessions: fakeLister{}, Feed: feed, Terminals: terminal.NewManager()}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(t.Context(), streamTimeout)
	defer cancel()

	conn, res, err := websocket.Dial(ctx, srv.URL+"/api/sessions/stream", nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Body != nil {
		defer res.Body.Close() //nolint:errcheck
	}
	defer conn.CloseNow() //nolint:errcheck

	if first, err := readStreamUntil(ctx, conn, websocket.MessageText, `"id":"a"`); err != nil {
		t.Fatalf("no first list: %v; got %q", err, first)
	}
	feed.Publish([]session.Session{{ID: "b", Status: session.StatusWaiting}})
	if second, err := readStreamUntil(ctx, conn, websocket.MessageText, `"status":"waiting"`); err != nil {
		t.Fatalf("no update: %v; got %q", err, second)
	}
}

func TestSessionsStreamRefusesAnotherSite(t *testing.T) {
	srv := startTerminalServer(t)

	_, res, err := websocket.Dial(t.Context(), srv.URL+"/api/sessions/stream",
		&websocket.DialOptions{HTTPHeader: http.Header{"Origin": {"https://evil.example"}}})
	if res != nil && res.Body != nil {
		defer res.Body.Close() //nolint:errcheck
	}

	if err == nil || res == nil || res.StatusCode != http.StatusForbidden {
		t.Errorf("dial from another origin: err %v, response %v, want 403", err, res)
	}
}

func TestProfilesEndpoint(t *testing.T) {
	srv := startTerminalServer(t)

	status, body := do(t, http.MethodGet, srv.URL+"/api/profiles", "", nil)

	if status != http.StatusOK || strings.TrimSpace(string(body)) != `{"profiles":["claude","claude-profile2"]}` {
		t.Errorf("status %d, body %s", status, body)
	}
}

func TestTerminalIsCreatedListedAndClosed(t *testing.T) {
	srv := startTerminalServer(t)
	info := createTerminal(t, srv)

	_, list := do(t, http.MethodGet, srv.URL+"/api/terminals", "", nil)
	if !strings.Contains(string(list), info.ID) || !strings.Contains(string(list), `"title":"test shell"`) {
		t.Errorf("list %s does not hold the new terminal", list)
	}

	if status, _ := do(t, http.MethodDelete, srv.URL+"/api/terminals/"+info.ID, "", nil); status != http.StatusNoContent {
		t.Errorf("close: status %d, want 204", status)
	}
	if status, _ := do(t, http.MethodDelete, srv.URL+"/api/terminals/"+info.ID, "", nil); status != http.StatusNotFound {
		t.Errorf("second close: status %d, want 404", status)
	}
	if _, list := do(t, http.MethodGet, srv.URL+"/api/terminals", "", nil); strings.TrimSpace(string(list)) != `{"terminals":[]}` {
		t.Errorf("list after close: %s", list)
	}
}

func TestTerminalCreationRejectsBadRequests(t *testing.T) {
	srv := startTerminalServer(t)

	for _, body := range []string{`{"kind":"ssh"}`, `not json`, `{"kind":"shell","pad":"` + strings.Repeat("x", requestBodyLimit) + `"}`} {
		if status, _ := do(t, http.MethodPost, srv.URL+"/api/terminals", body, nil); status != http.StatusBadRequest {
			t.Errorf("body %.30q: status %d, want 400", body, status)
		}
	}
}

func TestRequestsFromOtherSitesCannotStartATerminal(t *testing.T) {
	srv := startTerminalServer(t)

	status, _ := do(t, http.MethodPost, srv.URL+"/api/terminals", `{"kind":"shell"}`,
		map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "https://evil.example"})

	if status != http.StatusForbidden {
		t.Errorf("status %d, want 403", status)
	}
	if _, list := do(t, http.MethodGet, srv.URL+"/api/terminals", "", nil); strings.TrimSpace(string(list)) != `{"terminals":[]}` {
		t.Errorf("a terminal was started: %s", list)
	}
}

func TestStreamRefusesAnotherSite(t *testing.T) {
	srv := startTerminalServer(t)
	info := createTerminal(t, srv)

	_, res, err := websocket.Dial(t.Context(), srv.URL+"/api/terminals/"+info.ID+"/stream",
		&websocket.DialOptions{HTTPHeader: http.Header{"Origin": {"https://evil.example"}}})
	if res != nil && res.Body != nil {
		defer res.Body.Close() //nolint:errcheck
	}

	if err == nil || res == nil || res.StatusCode != http.StatusForbidden {
		t.Errorf("dial from another origin: err %v, response %v, want 403", err, res)
	}
}

func TestStreamOfAnUnknownTerminalIsNotFound(t *testing.T) {
	srv := startTerminalServer(t)

	status, _ := do(t, http.MethodGet, srv.URL+"/api/terminals/nope/stream", "", nil)

	if status != http.StatusNotFound {
		t.Errorf("status %d, want 404", status)
	}
}

func readStreamUntil(ctx context.Context, conn *websocket.Conn, kind websocket.MessageType, want string) (string, error) {
	var seen strings.Builder
	for {
		got, data, err := conn.Read(ctx)
		if err != nil {
			return seen.String(), err
		}
		if got != kind {
			continue
		}
		seen.Write(data)
		if strings.Contains(seen.String(), want) {
			return seen.String(), nil
		}
	}
}

func TestStreamCarriesInputOutputResizeAndExit(t *testing.T) {
	srv := startTerminalServer(t)
	info := createTerminal(t, srv)
	ctx, cancel := context.WithTimeout(t.Context(), streamTimeout)
	defer cancel()
	url := srv.URL + "/api/terminals/" + info.ID + "/stream"

	conn, res, err := websocket.Dial(ctx, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Body != nil {
		defer res.Body.Close() //nolint:errcheck
	}
	defer conn.CloseNow() //nolint:errcheck

	if seen, err := readStreamUntil(ctx, conn, websocket.MessageText, `{"type":"ready","answers":true}`); err != nil || !strings.HasPrefix(seen, `{"type":"replay","answer":true}`) {
		t.Fatalf("the first reader got %q (%v), want it to answer its replay and the live queries", seen, err)
	}
	if err := conn.Write(ctx, websocket.MessageText, []byte(`{"type":"resize","cols":0,"rows":0}`)); err != nil {
		t.Fatal(err)
	}
	if err := conn.Write(ctx, websocket.MessageText, []byte(`{"type":"resize","cols":100,"rows":40}`)); err != nil {
		t.Fatal(err)
	}
	if err := conn.Write(ctx, websocket.MessageBinary, []byte("echo stream-$((40+2))-%OS%\r")); err != nil {
		t.Fatal(err)
	}
	want := "stream-42-"
	if runtime.GOOS == "windows" {
		want = "-Windows_NT"
	}
	if seen, err := readStreamUntil(ctx, conn, websocket.MessageBinary, want); err != nil {
		t.Fatalf("no %q on the stream: %v; got %q", want, err, seen)
	}

	second, res2, err := websocket.Dial(ctx, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res2.Body != nil {
		defer res2.Body.Close() //nolint:errcheck
	}
	defer second.CloseNow() //nolint:errcheck
	if seen, err := readStreamUntil(ctx, second, websocket.MessageBinary, want); err != nil {
		t.Fatalf("a second reader got no replay: %v; got %q", err, seen)
	}
	if seen, err := readStreamUntil(ctx, second, websocket.MessageText, `{"type":"ready","answers":false}`); err != nil {
		t.Fatalf("a second reader got %q (%v), want it to leave the answers to the first", seen, err)
	}
	if err := second.Write(ctx, websocket.MessageText, []byte(`{"type":"claim"}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := readStreamUntil(ctx, second, websocket.MessageText, `{"type":"answers","value":true}`); err != nil {
		t.Fatalf("the reader that claimed the role is not told to answer: %v", err)
	}
	if _, err := readStreamUntil(ctx, conn, websocket.MessageText, `{"type":"answers","value":false}`); err != nil {
		t.Fatalf("the first reader is not told to stop answering: %v", err)
	}

	if err := conn.Write(ctx, websocket.MessageBinary, []byte("exit 5\r")); err != nil {
		t.Fatal(err)
	}
	exit, err := readStreamUntil(ctx, conn, websocket.MessageText, `"exit"`)
	if err != nil || !strings.Contains(exit, `"code":5`) {
		t.Fatalf("exit message %q (%v), want code 5", exit, err)
	}
	if _, _, err := conn.Read(ctx); websocket.CloseStatus(err) != websocket.StatusNormalClosure {
		var closeErr websocket.CloseError
		t.Errorf("after exit: %v (close error: %t), want a normal closure", err, errors.As(err, &closeErr))
	}
}
