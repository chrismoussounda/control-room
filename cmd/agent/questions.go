package main

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"os"

	"github.com/chrismoussounda/control-room/internal/agent"
	"github.com/chrismoussounda/control-room/internal/questions"
	"github.com/chrismoussounda/control-room/internal/session"
)

// One file for the machine, whatever -config says: the hook cannot know which agents run.
func openQuestions() (*questions.Book, error) {
	config, err := agent.DefaultConfigPath()
	if err != nil {
		return nil, err
	}
	book := questions.Beside(config)
	lister, err := newLister()
	if err != nil {
		return nil, err
	}
	book.Alive = session.Alive
	book.Since = lister.WaitingSince
	return book, nil
}

func questionHook(ctx context.Context, args []string, input io.Reader, output io.Writer) error {
	if len(args) > 0 {
		return errors.New("usage: agent question-hook")
	}
	book, err := openQuestions()
	if err != nil {
		return err
	}
	return book.Hook(ctx, input, output, rand.Text(), processOf(os.Getpid()))
}
