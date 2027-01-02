package limits

import (
	"cmp"
	"slices"
	"time"
)

const longWithoutHandoff = 100_000

// Advice is the cheapest way to go on with a past conversation. Profile is empty when none has room left.
type Advice struct {
	Profile string `json:"profile,omitempty"`
	// A long conversation costs less when it only hands its work over to a new session.
	HandOver bool `json:"handOver"`
}

// Advise takes the profiles that are signed in and hold the conversation.
func Advise(tokens int, use SessionUse, candidates []Candidate, now time.Time) Advice {
	advice := Advice{HandOver: cmp.Or(tokens, use.Tokens) >= cmp.Or(use.HandoffAt/2, longWithoutHandoff)}
	open := slices.DeleteFunc(slices.Clone(candidates), Candidate.spent)
	// The cache belongs to the account: any other one reads the whole conversation again at full price.
	warm := use.CacheUntil != nil && use.CacheUntil.After(now)
	if advice.HandOver && warm && slices.ContainsFunc(open, func(c Candidate) bool { return c.Profile == use.Profile }) {
		advice.Profile = use.Profile
		return advice
	}
	advice.Profile = Best(open, now)
	if advice.Profile == "" && len(open) > 0 {
		advice.Profile = open[0].Profile
	}
	return advice
}
