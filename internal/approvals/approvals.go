// Package approvals keeps what the sessions of a machine ask the user before they do it.
package approvals

import (
	"context"
	"errors"
	"fmt"
	"path"
	"slices"
	"time"

	"github.com/chrismoussounda/control-room/internal/checks"
	"github.com/chrismoussounda/control-room/internal/sharedlist"
	"github.com/chrismoussounda/control-room/internal/turns"
)

var (
	ErrGone     = errors.New("this request is no longer there")
	ErrAnswered = errors.New("this request already has an answer")
	ErrMoved    = errors.New("the branch has changed since this was asked")
)

const (
	lookEvery = time.Second
	headEvery = 15 * time.Second
)

// Request is about one action on one commit, but for an admin one: a yes is worth nothing for another.
type Request struct {
	ID     string `json:"id"`
	Action Action `json:"action"`
	Place
	Title   string `json:"title"`
	Body    string `json:"body,omitempty"`
	Command string `json:"command,omitempty"`
	// Checks is what the session says it ran, not a proof.
	Checks string `json:"checks,omitempty"`
	// Wants are the checks of the project for this work, whose results are read when the user looks.
	Wants []checks.Want `json:"wants,omitempty"`
	// Process is the one that waits for the answer; the request ends with it.
	Process turns.Process `json:"process"`
	// Session is the Claude session it was asked from, if any.
	Session turns.Process `json:"session"`
	AskedAt time.Time     `json:"askedAt"`
	Answer  *Answer       `json:"answer,omitempty"`
}

type Answer struct {
	Yes  bool      `json:"yes"`
	Word string    `json:"word,omitempty"`
	At   time.Time `json:"at"`
}

type Book struct {
	file  sharedlist.File[Request]
	Alive func(pid int, procStart string) bool
	// Head gives the commit a branch is at.
	Head func(ctx context.Context, folder, branch string) (string, error)
}

// Beside names its file after the config, as the jobs are.
func Beside(config string) *Book {
	return &Book{file: sharedlist.File[Request]{Path: config + ".approvals"}}
}

func (b *Book) Ask(ctx context.Context, request Request) error {
	return b.change(ctx, func(requests []Request) []Request { return append(requests, request) })
}

// Waiting lists the requests without an answer, the oldest first.
func (b *Book) Waiting() ([]Request, error) {
	requests, err := b.all()
	return slices.DeleteFunc(requests, func(request Request) bool { return request.Answer != nil }), err
}

func (r Request) Project() string { return path.Base(r.Folder) }

func (b *Book) Find(id string) (Request, error) {
	requests, err := b.all()
	if err != nil {
		return Request{}, err
	}
	at := slices.IndexFunc(requests, func(request Request) bool { return request.ID == id })
	if at < 0 {
		return Request{}, ErrGone
	}
	return requests[at], nil
}

// Answer returns the request it answered.
func (b *Book) Answer(ctx context.Context, id string, answer Answer) (Request, error) {
	request, err := b.Find(id)
	if err != nil {
		return Request{}, err
	}
	// A no is right whatever the branch became.
	if answer.Yes {
		if err := b.unmoved(ctx, request); err != nil {
			return Request{}, err
		}
	}
	var outcome error
	err = b.change(ctx, func(requests []Request) []Request {
		outcome = ErrGone
		for i := range requests {
			switch {
			case requests[i].ID != id:
			case requests[i].Answer != nil:
				outcome = ErrAnswered
			default:
				requests[i].Answer, outcome = &answer, nil
			}
		}
		return requests
	})
	if err == nil {
		err = outcome
	}
	return request, err
}

// Wait returns the answer, and takes the request out of the list however it ends.
func (b *Book) Wait(ctx context.Context, id string) (answer Answer, err error) {
	defer func() { err = errors.Join(err, b.drop(context.WithoutCancel(ctx), id)) }()
	var checked time.Time
	for {
		request, err := b.Find(id)
		if err != nil {
			return Answer{}, err
		}
		if request.Answer != nil && !request.Answer.Yes {
			return *request.Answer, nil
		}
		if request.Answer != nil || time.Since(checked) >= headEvery {
			if err := b.unmoved(ctx, request); err != nil {
				return Answer{}, err
			}
			checked = time.Now()
		}
		if request.Answer != nil {
			return *request.Answer, nil
		}
		select {
		case <-ctx.Done():
			return Answer{}, ctx.Err()
		case <-time.After(lookEvery):
		}
	}
}

func (b *Book) unmoved(ctx context.Context, request Request) error {
	if request.Action == Admin {
		return nil
	}
	head, err := b.Head(ctx, request.Folder, request.Branch)
	if err != nil {
		return err
	}
	if head != request.Commit {
		return ErrMoved
	}
	return nil
}

func (b *Book) drop(ctx context.Context, id string) error {
	return b.change(ctx, func(requests []Request) []Request {
		return slices.DeleteFunc(requests, func(request Request) bool { return request.ID == id })
	})
}

func (b *Book) all() ([]Request, error) {
	requests, err := b.file.Read()
	if err != nil {
		return nil, fmt.Errorf("read the requests: %w", err)
	}
	return b.current(requests), nil
}

func (b *Book) current(requests []Request) []Request {
	return slices.DeleteFunc(requests, func(request Request) bool {
		return !b.Alive(request.Process.PID, request.Process.Start)
	})
}

func (b *Book) change(ctx context.Context, apply func([]Request) []Request) error {
	if err := b.file.Change(ctx, func(requests []Request) []Request { return apply(b.current(requests)) }); err != nil {
		return fmt.Errorf("change the requests: %w", err)
	}
	return nil
}
