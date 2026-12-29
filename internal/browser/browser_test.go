package browser

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// fake answers as the shared browser does; each text sent on pictures is one picture.
func fake(t *testing.T, pictures <-chan string) *Shared {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /spaces", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `[{"id":"s1","project":"shop","name":"tenant","kept":true,"yours":false,"url":"http://localhost:3000/"}]`)
	})
	mux.HandleFunc("GET /stream", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("space") != "s1" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusOK)
		for {
			_ = http.NewResponseController(w).Flush()
			select {
			case <-r.Context().Done():
				return
			case picture, open := <-pictures:
				if !open {
					return
				}
				_, _ = fmt.Fprintf(w, "data: %s\n\n", base64.StdEncoding.EncodeToString([]byte(picture)))
			}
		}
	})
	mux.HandleFunc("POST /input", func(w http.ResponseWriter, r *http.Request) {
		var got map[string]any
		if json.NewDecoder(r.Body).Decode(&got) != nil || got["space"] != "s1" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if got["do"] == "click" && (got["x"] != 0.0 || got["y"] != 0.5) {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if got["do"] == "text" {
			w.WriteHeader(http.StatusConflict)
		}
	})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if key, err := r.Cookie("key"); err != nil || key.Value != "abc1" || r.Header.Get("Origin") != "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		mux.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.CloseClientConnections)
	token := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(token, []byte("abc1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return at(srv.URL, token)
}

func TestSpacesAndActions(t *testing.T) {
	shared := fake(t, nil)
	spaces, err := shared.Spaces(t.Context())
	if err != nil || len(spaces) != 1 || spaces[0].Project != "shop" || !spaces[0].Kept {
		t.Fatalf("got %+v, %v", spaces, err)
	}
	left, middle := 0.0, 0.5
	for _, tt := range []struct {
		space  string
		action Action
		want   error
	}{
		{"s1", Action{Do: "take"}, nil},
		{"s1", Action{Do: "click", X: &left, Y: &middle}, nil},
		{"s1", Action{Do: "text", Value: "a"}, ErrNotYours},
		{"gone", Action{Do: "take"}, ErrGone},
	} {
		if err := shared.Act(t.Context(), tt.space, tt.action); !errors.Is(err, tt.want) {
			t.Errorf("%s in %s: %v, want %v", tt.action.Do, tt.space, err, tt.want)
		}
	}
}

func TestABrowserThatDoesNotRun(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	token := filepath.Join(t.TempDir(), "token")
	for range 2 {
		if _, err := at(srv.URL, token).Spaces(t.Context()); !errors.Is(err, ErrOff) {
			t.Errorf("got %v, want %v", err, ErrOff)
		}
		if err := os.WriteFile(token, []byte("abc1"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPictureGivesTheLatestThenWaitsForTheNext(t *testing.T) {
	pictures := make(chan string)
	shared := fake(t, pictures)
	go func() { pictures <- "one" }()
	first, err := shared.Picture(t.Context(), "s1", 0)
	if err != nil || string(first.JPEG) != "one" {
		t.Fatalf("got %q, %v", first.JPEG, err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if none, err := shared.Picture(ctx, "s1", first.At); err != nil || none.JPEG != nil {
		t.Errorf("got %q, %v while nothing changed", none.JPEG, err)
	}

	go func() { pictures <- "two" }()
	second, err := shared.Picture(t.Context(), "s1", first.At)
	if err != nil || string(second.JPEG) != "two" || second.At <= first.At {
		t.Errorf("got %q at %d after %d, %v", second.JPEG, second.At, first.At, err)
	}

	close(pictures)
	if _, err := shared.Picture(t.Context(), "s1", second.At); !errors.Is(err, ErrGone) {
		t.Errorf("got %v once the space closed, want %v", err, ErrGone)
	}
	if _, err := shared.Picture(t.Context(), "other", 0); !errors.Is(err, ErrGone) {
		t.Errorf("got %v for a space that is not there, want %v", err, ErrGone)
	}
}
