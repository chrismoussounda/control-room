package limits

import (
	"math"
	"slices"
	"time"
)

const (
	week = 7 * 24 * time.Hour
	// sessionShare is what a session at work is expected to spend of the five hours, in points.
	sessionShare = 10
	// Under this much room a new session would soon be cut.
	leastRoom = 10
)

type Candidate struct {
	Profile string
	Limits  Limits
	Working int
}

func Best(candidates []Candidate, now time.Time) string {
	best, most := "", math.Inf(-1)
	for _, c := range slices.SortedStableFunc(slices.Values(candidates), byWork) {
		if room, open := c.room(now); open && room > most {
			best, most = c.Profile, room
		}
	}
	return best
}

func byWork(a, b Candidate) int { return a.Working - b.Working }

// Only the real figures close a profile, never the sessions at work.
func (c Candidate) spent() bool {
	return slices.ContainsFunc([]*Window{c.Limits.FiveHour, c.Limits.SevenDay}, func(w *Window) bool {
		return w != nil && 100-w.Used <= leastRoom
	})
}

func (c Candidate) room(now time.Time) (points float64, open bool) {
	if c.spent() {
		return 0, false
	}
	points = 100
	if w := c.Limits.FiveHour; w != nil {
		points, open = 100-w.Used, true
	}
	points -= float64(c.Working * sessionShare)
	if w := c.Limits.SevenDay; w != nil {
		points, open = min(points, weekRoom(*w, now)), true
	}
	return points, open
}

// Half of the week's use left is little on the first day and plenty on the last.
func weekRoom(w Window, now time.Time) float64 {
	left := 100 - w.Used
	ahead := w.ResetsAt.Sub(now)
	if left <= 0 || ahead <= 0 {
		return left
	}
	return min(100, left/min(1, ahead.Hours()/week.Hours()))
}
