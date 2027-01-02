package approvals

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/chrismoussounda/control-room/internal/sharedlist"
)

const givenFor = 7 * 24 * time.Hour

// Given is a yes that is kept once the one who waited for it has gone.
type Given struct {
	Action Action    `json:"action"`
	Branch string    `json:"branch"`
	Commit string    `json:"commit"`
	Base   string    `json:"base,omitempty"`
	At     time.Time `json:"at"`
	// Passkey is false for what was given before a passkey was wanted.
	Passkey bool `json:"passkey,omitempty"`
}

// Without a branch or a base, any will do.
func (b *Book) HasYes(action Action, commit, branch, base string) (bool, error) {
	given, err := b.given.Read()
	if err != nil {
		return false, fmt.Errorf("read the answers: %w", err)
	}
	return slices.ContainsFunc(given, func(one Given) bool {
		return one.Action == action && (one.Passkey || !action.NeedsPasskey()) && one.Commit == commit && (branch == "" || one.Branch == branch) && (base == "" || one.Base == base) && time.Since(one.At) < givenFor
	}), nil
}

// The last word counts: a no takes back the yes before it.
func (b *Book) keep(ctx context.Context, request Request, answer Answer) error {
	if request.Commit == "" {
		return nil
	}
	base := strings.TrimPrefix(request.Base, "origin/")
	err := b.given.Change(ctx, func(given []Given) []Given {
		given = slices.DeleteFunc(given, func(one Given) bool {
			same := one.Action == request.Action && one.Commit == request.Commit && one.Branch == request.Branch && (!answer.Yes || one.Base == base)
			return same || time.Since(one.At) >= givenFor
		})
		if !answer.Yes {
			return given
		}
		return append(given, Given{Action: request.Action, Branch: request.Branch, Commit: request.Commit, Base: base, At: answer.At, Passkey: answer.Passkey})
	})
	if err != nil {
		return fmt.Errorf("keep the answer: %w", err)
	}
	return nil
}

func givenBeside(config string) sharedlist.File[Given] {
	return sharedlist.File[Given]{Path: config + ".given"}
}
