// Package browser reaches the shared browser of this machine, which every Claude session works in. Its
// token stays here: the hub and the pages are only given pictures and take actions.
package browser

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	defaultAddress = "http://127.0.0.1:8951"
	askLimit       = 10 * time.Second
	// An action waits for the step a session has begun, which can be a page load of 30 seconds.
	actLimit    = 45 * time.Second
	answerLimit = 1 << 20
)

var (
	ErrOff  = errors.New("the shared browser is not running")
	ErrGone = errors.New("no such space")
	// ErrNotYours answers an action while a Claude session, and not the user, has control.
	ErrNotYours = errors.New("take control first")
)

// Space is one browser window of a session, as the shared browser tells it.
type Space struct {
	ID      string `json:"id"`
	Project string `json:"project"`
	Name    string `json:"name"`
	Kept    bool   `json:"kept"`
	Yours   bool   `json:"yours"`
	URL     string `json:"url"`
	// Zero when the shared browser is too old to tell or change its size.
	Width  int `json:"width,omitempty"`
	Height int `json:"height,omitempty"`
}

// Action is what the user does in a space; X and Y go from 0 to 1 across the picture.
type Action struct {
	Do     string   `json:"do"`
	X      *float64 `json:"x,omitempty"`
	Y      *float64 `json:"y,omitempty"`
	Value  any      `json:"value,omitempty"`
	Width  int      `json:"width,omitempty"`
	Height int      `json:"height,omitempty"`
}

type Shared struct {
	address   string
	tokenFile string
	client    *http.Client

	mu      sync.Mutex
	watches map[string]*watch
}

func New() *Shared {
	return at(defaultAddress, filepath.Join(os.Getenv("LOCALAPPDATA"), "shared-browser", "token"))
}

func at(address, tokenFile string) *Shared {
	return &Shared{address: address, tokenFile: tokenFile, client: &http.Client{}, watches: map[string]*watch{}}
}

func (s *Shared) Spaces(ctx context.Context) ([]Space, error) {
	ctx, cancel := context.WithTimeout(ctx, askLimit)
	defer cancel()
	resp, err := s.ask(ctx, http.MethodGet, "/spaces", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close() //nolint:errcheck
	spaces := []Space{}
	if err := json.NewDecoder(io.LimitReader(resp.Body, answerLimit)).Decode(&spaces); err != nil {
		return nil, fmt.Errorf("read the spaces: %w", err)
	}
	return spaces, nil
}

func (s *Shared) Act(ctx context.Context, space string, action Action) error {
	body, err := json.Marshal(struct {
		Space string `json:"space"`
		Action
	}{space, action})
	if err != nil {
		return fmt.Errorf("write the action: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, actLimit)
	defer cancel()
	resp, err := s.ask(ctx, http.MethodPost, "/input", body)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

// ask gives the answer of the shared browser when it is a good one.
func (s *Shared) ask(ctx context.Context, method, path string, body []byte) (*http.Response, error) {
	token, err := os.ReadFile(s.tokenFile)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrOff
	}
	if err != nil {
		return nil, fmt.Errorf("read the token of the shared browser: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, method, s.address+path, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("ask the shared browser: %w", err)
	}
	req.AddCookie(&http.Cookie{Name: "key", Value: strings.TrimSpace(string(token))}) //nolint:gosec // sent, not set: the attributes are for a browser
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("ask the shared browser: %w", ctx.Err())
		}
		return nil, ErrOff
	}
	switch resp.StatusCode {
	case http.StatusOK:
		return resp, nil
	case http.StatusNotFound:
		err = ErrGone
	case http.StatusConflict:
		err = ErrNotYours
	default:
		err = fmt.Errorf("the shared browser answered %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
	return nil, err
}

func streamPath(space string) string {
	return "/stream?space=" + url.QueryEscape(space)
}
