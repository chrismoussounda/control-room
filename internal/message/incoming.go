package message

import (
	"context"
	"errors"
	"time"

	"github.com/chrismoussounda/control-room/internal/session"
)

var (
	ErrClosed         = errors.New("the project of this session takes no messages from other machines")
	ErrUnknownMachine = errors.New("unknown machine")
)

type Incoming struct {
	ID        string `json:"id"`
	From      string `json:"from"`
	Name      string `json:"name"`
	Machine   string `json:"machine"`
	MachineID string `json:"machineId"`
	To        string `json:"to"`
	Bypass    bool   `json:"bypass,omitempty"`
	Text      string `json:"text"`
}

type Gate struct {
	Sessions func(ctx context.Context) ([]session.Session, error)
	Book     *Book
	Service  Service
	Answer   func(machineID, sessionID string) string
}

// Take trusts the machine, which the hub writes, and nothing else the other machine says.
func (g Gate) Take(ctx context.Context, in Incoming) (sessionID string, err error) {
	sessions, err := g.Sessions(ctx)
	if err != nil {
		return "", err
	}
	to, err := session.Named(sessions, in.To)
	if err != nil {
		return "", err
	}
	open, err := g.Book.IsOpen(to.Cwd)
	if err != nil {
		return "", err
	}
	if !open {
		return "", ErrClosed
	}
	if in.From == session.UserInRegie || !plain(in.From) || !plain(in.ID) || !plain(in.MachineID) {
		return "", ErrInvalid
	}
	if err := g.Book.Count(ctx, Entry{At: time.Now().UTC(), From: in.From, Name: in.Name, Machine: in.Machine, To: to.ID}); err != nil {
		return "", err
	}
	return to.ID, g.Service.Send(ctx, to.ID, Message{
		ID: in.ID, From: in.From, Name: in.Name + " (" + in.Machine + ")", Bypass: in.Bypass, Text: in.Text,
		Answer: g.Answer(in.MachineID, in.From),
	})
}

// Ids end up in a command that the other session is told to run.
func plain(id string) bool {
	for _, c := range id {
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') && c != '-' {
			return false
		}
	}
	return id != "" && len(id) <= 64
}
