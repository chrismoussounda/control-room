// Package turns lets the heavy jobs of a machine run side by side while its memory allows, and one at a
// time on what cannot be shared.
package turns

import (
	"fmt"
	"slices"
	"time"
)

const (
	// Spare stays free for the user and the sessions themselves.
	Spare = 500 << 20
	// warmup is how long a job that has started counts for all it asked: it does not use it yet, so the
	// free memory still shows it.
	warmup = 3 * time.Minute
	// patience is how long smaller jobs may pass before one that does not fit yet.
	patience = 5 * time.Minute
	// briefLimit is how long a brief job counts among those that run.
	briefLimit = 30 * time.Minute
)

// Process is told by its start time too, because Windows reuses pids.
type Process struct {
	PID   int    `json:"pid"`
	Start string `json:"start"`
}

type Job struct {
	ID   string `json:"id"`
	What string `json:"what"`
	// Memory is what the job says it needs, in bytes.
	Memory uint64 `json:"memory"`
	// Needs names what only one job can hold, a phone or a port.
	Needs []string `json:"needs"`
	// Process is the one that waits, then the one that holds.
	Process Process `json:"process"`
	// Session is the Claude session the job was asked from, if any: what it holds is there for its jobs.
	Session   Process    `json:"session"`
	AskedAt   time.Time  `json:"askedAt"`
	StartedAt *time.Time `json:"startedAt,omitempty"`
	// Brief is for a job whose end may never be told: it leaves the list by itself.
	Brief bool `json:"brief,omitempty"`
	// GoesOn is for a brief job whose command was left in the background.
	GoesOn bool `json:"goesOn,omitempty"`
	// First is for a job the user put before the others: room is kept for it at once.
	First bool `json:"first,omitempty"`
	// Stoppable is for a job whose process ends with it, and looks whether it was stopped.
	Stoppable bool `json:"stoppable,omitempty"`
	Stopped   bool `json:"stopped,omitempty"`
}

// waitsFor tells why a job of the list cannot start yet, or nothing when it can. The list is in the order
// the jobs came.
func waitsFor(id string, jobs []Job, free uint64, now time.Time) string {
	room := int64(free) - Spare //nolint:gosec // no machine has that much memory
	taken := claims{}
	running := false
	for _, job := range jobs {
		if job.StartedAt == nil {
			continue
		}
		// Waiting for a job that holds no memory would free none.
		running = running || job.Memory > 0
		taken.held = append(taken.held, job)
		if now.Sub(*job.StartedAt) < warmup {
			room -= int64(job.Memory) //nolint:gosec // as above
		}
	}
	for _, job := range jobs {
		if job.StartedAt != nil {
			continue
		}
		memory := int64(job.Memory) //nolint:gosec // as above
		blocked := taken.block(job)
		patient := !job.First && now.Sub(job.AskedAt) <= patience
		fits := memory == 0 || memory <= room
		if job.ID == id {
			switch {
			case blocked != "":
				return blocked
			case !fits:
				return fmt.Sprintf("needs %d MB, %d MB can be given", memory>>20, max(room, 0)>>20)
			}
			return ""
		}
		switch {
		case blocked == "" && fits:
			// It starts at its next look: what it takes is no longer there for those behind it.
			taken.kept = append(taken.kept, job)
			room -= memory
		case patient:
		case blocked != "":
			// Else those behind it could take its other needs in turn, for as long as they come.
			taken.kept = append(taken.kept, job)
		case running:
			taken.kept = append(taken.kept, job)
			room = 0
		}
	}
	return "it is not in the list"
}

// claims are the jobs that hold what they need, and those it is kept for.
type claims struct{ held, kept []Job }

// block tells what keeps a job from having all it needs.
func (c claims) block(job Job) string {
	// Those things are kept for may wait, even through others, for what this session holds: stopping it
	// too would leave them all waiting.
	holding := slices.ContainsFunc(c.held, func(holder Job) bool { return len(holder.Needs) > 0 && holds(job.Session, holder) })
	for _, need := range job.Needs {
		for _, holder := range c.held {
			if slices.Contains(holder.Needs, need) && !holds(job.Session, holder) {
				return fmt.Sprintf("%s is held by: %s", need, Short(holder.What))
			}
		}
		for _, next := range c.kept {
			if !holding && slices.Contains(next.Needs, need) {
				return fmt.Sprintf("%s is kept for: %s", need, Short(next.What))
			}
		}
	}
	return ""
}

func holds(session Process, job Job) bool { return session.PID != 0 && job.Process == session }
