package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chrismoussounda/control-room/internal/session"
)

type fakeMessages struct{}

func answered(call string, of session.Conversation, at session.Position) (session.Page, error) {
	switch of.Session {
	case "gone":
		return session.Page{}, session.ErrNoTranscript
	case "broken":
		return session.Page{}, errors.New("disk gone")
	}
	said := fmt.Sprintf("%s %s%s %s %d", call, of.Session, of.Subagent, at.Transcript, at.Offset)
	return session.Page{Transcript: "t", Messages: []session.Message{{Text: said}}}, nil
}

func (fakeMessages) LatestMessages(of session.Conversation) (session.Page, error) {
	return answered("latest", of, session.Position{})
}

func (fakeMessages) MessagesAfter(of session.Conversation, at session.Position) (session.Page, error) {
	return answered("after", of, at)
}

func (fakeMessages) MessagesBefore(of session.Conversation, at session.Position) (session.Page, error) {
	return answered("before", of, at)
}

func (fakeMessages) WholeMessage(of session.Conversation, transcript, message string) (session.Message, error) {
	if of.Session == "broken" {
		return session.Message{}, errors.New("disk gone")
	}
	if transcript != "t" || message != "12-0" {
		return session.Message{}, session.ErrNoMessage
	}
	return session.Message{ID: message, Text: "all of it", Whole: true}, nil
}

func (fakeMessages) Subagents(_ context.Context, id string) ([]session.SubagentReport, error) {
	if id == "broken" {
		return nil, errors.New("disk gone")
	}
	return []session.SubagentReport{{Subagent: session.Subagent{ID: "a1"}}}, nil
}

func (fakeMessages) Picture(of session.Conversation, transcript, message string, index int) (session.Picture, error) {
	if of.Session == "broken" {
		return session.Picture{}, errors.New("disk gone")
	}
	if transcript != "t" || message != "12-0" || index != 1 {
		return session.Picture{}, session.ErrNoPicture
	}
	return session.Picture{Type: "image/png", Data: []byte("png")}, nil
}

func TestPictureEndpoint(t *testing.T) {
	handler := API(Deps{Messages: fakeMessages{}})
	for path, want := range map[string]int{
		"abc/images/12-0/1?transcript=t": http.StatusOK, "abc/images/12-0/2?transcript=t": http.StatusNotFound,
		"abc/images/12-0/x?transcript=t": http.StatusBadRequest, "broken/images/12-0/1?transcript=t": http.StatusInternalServerError,
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/sessions/"+path, nil))
		if rec.Code != want {
			t.Errorf("%s: status %d, want %d", path, rec.Code, want)
		}
		if want == http.StatusOK && (rec.Header().Get("Content-Type") != "image/png" || rec.Header().Get("X-Content-Type-Options") != "nosniff" || rec.Body.String() != "png") {
			t.Errorf("%s: %v %s", path, rec.Header(), rec.Body)
		}
	}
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
		{"abc/messages?subagent=-a1&transcript=t&after=12", http.StatusOK, `"text":"after abc-a1 t 12"`},
		{"abc/subagents", http.StatusOK, `{"subagents":[{"id":"a1"`},
		{"broken/subagents", http.StatusInternalServerError, "could not list"},
		{"abc/messages?after=x", http.StatusBadRequest, "not a number"},
		{"abc/messages/12-0?transcript=t", http.StatusOK, `"text":"all of it"`},
		{"abc/messages/13-0?transcript=t", http.StatusNotFound, "no such message"},
		{"broken/messages/12-0?transcript=t", http.StatusInternalServerError, "could not read"},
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
