package turns

import (
	"fmt"
	"slices"
	"time"
)

const (
	Spare = 500 << 20
	// A job that has started does not use all it asked yet, so what is free still shows it.
	warmup = 3 * time.Minute
	// The disk fills more slowly, as an image is built or files come down.
	diskWarmup = 15 * time.Minute
	// patience is how long smaller jobs may pass before one that does not fit yet.
	patience   = 5 * time.Minute
	briefLimit = 30 * time.Minute
)

// Process is told by its start time too, because Windows reuses pids.
type Process struct {
	PID   int    `json:"pid"`
	Start string `json:"start"`
}

type Job struct {
	ID        string     `json:"id"`
	What      string     `json:"what"`
	Memory    uint64     `json:"memory"`
	Disk      uint64     `json:"disk,omitempty"`
	Needs     []string   `json:"needs"`
	Process   Process    `json:"process"`
	Session   Process    `json:"session"`
	AskedAt   time.Time  `json:"askedAt"`
	StartedAt *time.Time `json:"startedAt,omitempty"`
	// Brief is for a job whose end may never be told: it leaves the list by itself.
	Brief     bool `json:"brief,omitempty"`
	GoesOn    bool `json:"goesOn,omitempty"`
	First     bool `json:"first,omitempty"`
	Stoppable bool `json:"stoppable,omitempty"`
	Stopped   bool `json:"stopped,omitempty"`
}

type room struct{ memory, disk int64 }

func asked(job Job) room {
	return room{int64(job.Memory), int64(job.Disk)} //nolint:gosec // no machine has that much
}

func (r room) minus(other room) room { return room{r.memory - other.memory, r.disk - other.disk} }

func (r room) lacks(asked room) string {
	switch {
	case asked.memory > 0 && asked.memory > r.memory:
		return fmt.Sprintf("needs %d MB, %d MB can be given", asked.memory>>20, max(r.memory, 0)>>20)
	case asked.disk > 0 && asked.disk > r.disk:
		return fmt.Sprintf("needs %d MB of disk, %d MB can be given", asked.disk>>20, max(r.disk, 0)>>20)
	}
	return ""
}

// keep leaves to those behind a job only what it does not wait for. It fails when no running job can
// give back what is missing: waiting for it would serve nobody.
func (r room) keep(asked, running room) (left room, ok bool) {
	left = r.minus(asked)
	if asked.memory > 0 && asked.memory > r.memory {
		if running.memory == 0 {
			return r, false
		}
		left.memory = 0
	}
	if asked.disk > 0 && asked.disk > r.disk {
		if running.disk == 0 {
			return r, false
		}
		left.disk = 0
	}
	return left, true
}

// The list is in the order the jobs came.
func waitsFor(id string, jobs []Job, free room, now time.Time) string {
	left := free.minus(room{Spare, Spare})
	taken := claims{}
	running := room{}
	for _, job := range jobs {
		if job.StartedAt == nil {
			continue
		}
		running.memory += asked(job).memory
		running.disk += asked(job).disk
		taken.held = append(taken.held, job)
		if now.Sub(*job.StartedAt) < warmup {
			left.memory -= asked(job).memory
		}
		if now.Sub(*job.StartedAt) < diskWarmup {
			left.disk -= asked(job).disk
		}
	}
	for _, job := range jobs {
		if job.StartedAt != nil {
			continue
		}
		blocked := taken.block(job)
		patient := !job.First && now.Sub(job.AskedAt) <= patience
		lacks := left.lacks(asked(job))
		if job.ID == id {
			if blocked != "" {
				return blocked
			}
			return lacks
		}
		switch {
		case blocked == "" && lacks == "":
			// It starts at its next look: what it takes is no longer there for those behind it.
			taken.kept = append(taken.kept, job)
			left = left.minus(asked(job))
		case patient:
		case blocked != "":
			// Else those behind it could take its other needs in turn, for as long as they come.
			taken.kept = append(taken.kept, job)
		default:
			if kept, ok := left.keep(asked(job), running); ok {
				taken.kept = append(taken.kept, job)
				left = kept
			}
		}
	}
	return "it is not in the list"
}

type claims struct{ held, kept []Job }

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
