// Package message writes from one Claude session to another, whatever their profiles.
package message

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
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
	ErrInvalid = errors.New("this is not a message")
	// ErrUnconfirmed tells that the message left and that the session does not show it: it may hold it
	// for the user's yes, or refuse it.
	ErrUnconfirmed = errors.New("sent, but the session has not taken it: it may wait there for the user's yes")
)

type Message struct {
	ID string
	// From is the id of the session that writes, Name what the other one sees.
	From string
	Name string
	// Bypass tells that the sender works without asking for permissions: Claude Code then asks the user
	// before it hands the message over.
	Bypass bool
	Text   string
	// Answer is the command that answers, for the one who reads.
	Answer string
}

type Service struct {
	Inbox      func(ctx context.Context, sessionID string) (session.Inbox, error)
	Transcript func(ctx context.Context, sessionID string) (string, error)
	// Patience is how long the session has to show the message; zero for the usual time.
	Patience time.Duration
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

func address(m Message) string { return "regie:" + m.From + "/" + m.ID }

var unsafeInName = strings.NewReplacer(`"`, "", "<", "", ">", "", "\n", " ", "\r", " ")

// frames are the lines Claude Code 2.1.358 exchanges between sessions. Only the first is documented.
func frames(key string, m Message) []byte {
	mode := ""
	if m.Bypass {
		mode = ` from-mode="bypass"`
	}
	text := m.Text
	if m.Answer != "" {
		text += "\n\n(To answer, run: " + m.Answer + ")"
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

// confirm waits for the message in the conversation: the inbox answers nothing, even to a wrong key.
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
