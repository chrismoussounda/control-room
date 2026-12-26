package server

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chrismoussounda/control-room/internal/session"
)

type fakeMessages struct{}

func answered(call, id string, at session.Position) (session.Page, error) {
	switch id {
	case "gone":
		return session.Page{}, session.ErrNoTranscript
	case "broken":
		return session.Page{}, errors.New("disk gone")
	}
	said := fmt.Sprintf("%s %s %s %d", call, id, at.Transcript, at.Offset)
	return session.Page{Transcript: "t", Messages: []session.Message{{Text: said}}}, nil
}

func (fakeMessages) LatestMessages(id string) (session.Page, error) {
	return answered("latest", id, session.Position{})
}

func (fakeMessages) MessagesAfter(id string, at session.Position) (session.Page, error) {
	return answered("after", id, at)
}

func (fakeMessages) MessagesBefore(id string, at session.Position) (session.Page, error) {
	return answered("before", id, at)
}

func TestMessagesEndpoint(t *testing.T) {
	tests := []struct {
		path   string
		status int
		want   string
	}{
		{"abc/messages", http.StatusOK, `"text":"latest abc  0"`},
		{"abc/messages?transcript=t&after=12", http.StatusOK, `"text":"after abc t 12"`},
		{"abc/messages?transcript=t&before=12", http.StatusOK, `"text":"before abc t 12"`},
		{"abc/messages?after=x", http.StatusBadRequest, "not a number"},
		{"gone/messages", http.StatusNotFound, "no transcript"},
		{"broken/messages", http.StatusInternalServerError, "could not read"},
	}
	handler := API(Deps{Messages: fakeMessages{}})
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/sessions/"+tt.path, nil))
			if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.want) {
				t.Errorf("status %d, body %s", rec.Code, rec.Body)
			}
		})
	}
}
