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

// Candidate is a profile a session could be started under.
type Candidate struct {
	Profile string
	Limits  Limits
	// Working counts its sessions at work now.
	Working int
}

// Best names the profile with the most room, or none when no limit is known or all are nearly spent.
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

// room ranks the profile among the others; only the real figures close it, never the sessions at work.
func (c Candidate) room(now time.Time) (points float64, open bool) {
	for _, w := range []*Window{c.Limits.FiveHour, c.Limits.SevenDay} {
		if w != nil && 100-w.Used <= leastRoom {
			return 0, false
		}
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

// weekRoom weighs what is left by the time left to spend it: half of the week's use left is little on
// the first day and plenty on the last.
func weekRoom(w Window, now time.Time) float64 {
	left := 100 - w.Used
	ahead := w.ResetsAt.Sub(now)
	if left <= 0 || ahead <= 0 {
		return left
	}
	return min(100, left/min(1, ahead.Hours()/week.Hours()))
}
