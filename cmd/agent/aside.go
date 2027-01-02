package main

import (
	"cmp"
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chrismoussounda/control-room/internal/aside"
	"github.com/chrismoussounda/control-room/internal/limits"
	"github.com/chrismoussounda/control-room/internal/session"
	"github.com/chrismoussounda/control-room/internal/terminal"
)

func sideQuestions(lister session.Lister, spec func(terminal.Request) (terminal.Spec, error)) *aside.Book {
	self, err := os.Executable()
	if err != nil {
		self = "agent"
	}
	return &aside.Book{
		Source: func(ctx context.Context, id string) (session.Resumable, error) {
			from, err := lister.Resumable(ctx, id)
			if len(from.Sharing) > 0 {
				from.Profile = cmp.Or(roomiest(lister.Home, from.Sharing), from.Profile)
			}
			return from, err
		},
		Spec: spec,
		Run:  aside.Claude{Refusal: []string{strings.ReplaceAll(self, `\`, "/"), "aside-hook"}}.Run,
	}
}

// roomiest is empty when no profile is signed in.
func roomiest(home string, profiles []string) string {
	var candidates []limits.Candidate
	first := ""
	for _, profile := range profiles {
		folder := filepath.Join(home, "."+profile)
		if in, err := limits.SignedIn(folder); err != nil || !in {
			continue
		}
		first = cmp.Or(first, profile)
		known, err := limits.Read(folder, time.Now())
		if err == nil {
			candidates = append(candidates, limits.Candidate{Profile: profile, Limits: known})
		}
	}
	return cmp.Or(limits.Best(candidates, time.Now()), first)
}
