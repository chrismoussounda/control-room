package message

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/chrismoussounda/control-room/internal/session"
)

const (
	maxText  = 100 << 10
	patience = 5 * time.Second
	pause    = 100 * time.Millisecond
)

var (
	ErrInvalid     = errors.New("this is not a message")
	ErrUnconfirmed = errors.New("sent, but the session has not taken it: it may wait there for the user's yes")
)

type Message struct {
	ID   string
	From string
	Name string
	// Claude Code holds the messages of a sender that bypasses permissions until the user accepts them.
	Bypass bool
	Text   string
	Answer string
}

type Service struct {
	Inbox      func(ctx context.Context, sessionID string) (session.Inbox, error)
	Transcript func(ctx context.Context, sessionID string) (string, error)
	Patience   time.Duration
}

func (s Service) Send(ctx context.Context, to string, m Message) error {
	if strings.TrimSpace(m.Text) == "" || len(m.Text) > maxText || m.From == "" || m.ID == "" || m.From == to {
		return ErrInvalid
	}
	inbox, err := s.Inbox(ctx, to)
	if err != nil {
		return err
	}
	transcript, err := s.Transcript(ctx, to)
	if err != nil {
		return err
	}
	from := sizeOf(transcript)
	if err := post(ctx, inbox, frames(inbox.Key, m)); err != nil {
		return fmt.Errorf("write in the inbox of the session: %w", err)
	}
	return s.confirm(ctx, to, transcript, from, address(m))
}

// Say passes on what the user writes in Régie. Claude Code still tells the session that no user typed it,
// so it is never worth a permission.
func (s Service) Say(ctx context.Context, to, text string) error {
	return s.Send(ctx, to, Message{ID: rand.Text(), From: session.UserInRegie, Name: "Régie", Text: text})
}

func address(m Message) string { return session.RegieAddress + m.From + "/" + m.ID }

var unsafeInName = strings.NewReplacer(`"`, "", "<", "", ">", "", "\n", " ", "\r", " ")

// Seen in Claude Code 2.1.358; its docs only give the auth line.
// A message could otherwise close its envelope and go on as the user or as Claude Code.
var envelope = regexp.MustCompile(`(?i)<(\s*/?\s*(?:cross-session-message|system-reminder|task-notification))`)

func frames(key string, m Message) []byte {
	mode := ""
	if m.Bypass {
		mode = ` from-mode="bypass"`
	}
	text := envelope.ReplaceAllString(m.Text, "&lt;$1")
	if m.Answer != "" {
		text += "\n\n(To answer, run: " + m.Answer + ")"
	} else if m.From == session.UserInRegie {
		text += session.RegieNote
	}
	content := fmt.Sprintf("<cross-session-message from=%q from-name=\"%s\"%s>\n%s\n</cross-session-message>",
		address(m), unsafeInName.Replace(m.Name), mode, text)
	var out bytes.Buffer
	lines := json.NewEncoder(&out)
	lines.SetEscapeHTML(false)
	if key != "" {
		_ = lines.Encode(map[string]string{"type": "auth", "token": key})
	}
	_ = lines.Encode(map[string]any{
		"msgV": 1, "msg_id": m.ID, "type": "user", "priority": "next", "from": address(m),
		"message": map[string]string{"role": "user", "content": content},
	})
	return out.Bytes()
}

// The inbox never answers, even to a wrong key.
func (s Service) confirm(ctx context.Context, to, transcript string, from int64, mark string) error {
	wait := s.Patience
	if wait == 0 {
		wait = patience
	}
	ctx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	for {
		if transcript == "" {
			transcript, _ = s.Transcript(ctx, to)
		}
		if shows(transcript, from, mark) {
			return nil
		}
		select {
		case <-ctx.Done():
			return ErrUnconfirmed
		case <-time.After(pause):
		}
	}
}

func sizeOf(path string) int64 {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return info.Size()
}

func shows(path string, from int64, mark string) bool {
	file, err := os.Open(path) //nolint:gosec // the path comes from the session list
	if err != nil {
		return false
	}
	defer func() { _ = file.Close() }()
	if _, err := file.Seek(from, io.SeekStart); err != nil {
		return false
	}
	data, err := io.ReadAll(file)
	return err == nil && bytes.Contains(data, []byte(mark))
}
