package turns

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/chrismoussounda/control-room/internal/load"
	"github.com/chrismoussounda/control-room/internal/sharedlist"
)

const (
	stopLooksEvery = 500 * time.Millisecond
	// stopPatience is longer than what a job gives its command to end.
	stopPatience = 7 * time.Second
)

var ErrNeverFits = errors.New("this machine has not that much room")

// In a file, because each job waits in a process of its own.
type Book struct {
	file   sharedlist.File[Job]
	Alive  func(pid int, procStart string) bool
	Memory func() (load.Room, error)
	Disk   func() (load.Room, error)
	End    func(ctx context.Context, pid int, procStart string) error
}

func Beside(config string) *Book {
	return &Book{file: sharedlist.File[Job]{Path: config + ".turns"}}
}

// The job keeps its place in the list while the process that asks lives. Once started, it lives as long
// as holder.
func (b *Book) Take(ctx context.Context, job Job, holder Process, now time.Time) (reason string, err error) {
	memory, err := measured(b.Memory)
	if err != nil {
		return "", err
	}
	disk, err := measured(b.Disk)
	if err != nil && job.Disk > 0 {
		return "", err
	}
	if job.Memory > 0 && job.Memory+Spare > memory.Total {
		return "", fmt.Errorf("%w: %d MB asked, %d MB in all", ErrNeverFits, job.Memory>>20, memory.Total>>20)
	}
	if job.Disk > 0 && job.Disk+Spare > disk.Total {
		return "", fmt.Errorf("%w: %d MB of disk asked, %d MB in all", ErrNeverFits, job.Disk>>20, disk.Total>>20)
	}
	free := room{int64(memory.Free), int64(disk.Free)} //nolint:gosec // no machine has that much
	err = b.change(ctx, func(jobs []Job) []Job {
		at := slices.IndexFunc(jobs, func(other Job) bool { return other.ID == job.ID })
		if at >= 0 && jobs[at].StartedAt != nil {
			return jobs
		}
		if at < 0 {
			at = len(jobs)
			job.AskedAt, job.StartedAt = now.UTC(), nil
			jobs = append(jobs, job)
		}
		// An older agent that changes the list drops what it does not know.
		jobs[at].Memory, jobs[at].Disk = job.Memory, job.Disk
		if reason = waitsFor(job.ID, jobs, free, now); reason == "" {
			started := now.UTC()
			jobs[at].StartedAt, jobs[at].Process = &started, holder
		}
		return jobs
	})
	return reason, err
}

func measured(measure func() (load.Room, error)) (load.Room, error) {
	found, err := measure()
	if errors.Is(err, errors.ErrUnsupported) {
		// What cannot be shared is still watched.
		return load.Room{Free: math.MaxInt64, Total: math.MaxInt64}, nil
	}
	return found, err
}

func (b *Book) Start(ctx context.Context, job Job, holder Process, now time.Time) error {
	started := now.UTC()
	job.AskedAt, job.StartedAt, job.Process = started, &started, holder
	return b.change(ctx, func(jobs []Job) []Job {
		jobs = slices.DeleteFunc(jobs, func(other Job) bool { return other.ID == job.ID })
		return append(jobs, job)
	})
}

func (b *Book) First(ctx context.Context, id string) (found bool, err error) {
	err = b.change(ctx, func(jobs []Job) []Job {
		at := slices.IndexFunc(jobs, func(job Job) bool { return job.ID == id && job.StartedAt == nil })
		if found = at >= 0; !found {
			return jobs
		}
		job := jobs[at]
		job.First = true
		jobs = slices.Delete(jobs, at, at+1)
		next := slices.IndexFunc(jobs, func(job Job) bool { return job.StartedAt == nil })
		if next < 0 {
			next = len(jobs)
		}
		return slices.Insert(jobs, next, job)
	})
	return found, err
}

func (b *Book) Stop(ctx context.Context, id string) (found bool, err error) {
	var holder Process
	err = b.change(ctx, func(jobs []Job) []Job {
		for i, job := range jobs {
			if job.ID == id && job.StartedAt != nil && job.Stoppable {
				jobs[i].Stopped, holder, found = true, job.Process, true
			}
		}
		return jobs
	})
	if err != nil || !found {
		return false, err
	}
	for deadline := time.Now().Add(stopPatience); time.Now().Before(deadline); time.Sleep(stopLooksEvery) {
		if !b.Alive(holder.PID, holder.Start) {
			return true, nil
		}
	}
	return true, b.End(ctx, holder.PID, holder.Start)
}

func (b *Book) Stopped(ctx context.Context, id string) bool {
	for {
		select {
		case <-ctx.Done():
			return false
		case <-time.After(stopLooksEvery):
		}
		// A list that cannot be read now is read at the next look.
		jobs, _ := b.file.Read()
		if slices.ContainsFunc(jobs, func(job Job) bool { return job.ID == id && job.Stopped }) {
			return true
		}
	}
}

func (b *Book) Drop(ctx context.Context, id string) error {
	return b.change(ctx, func(jobs []Job) []Job {
		return slices.DeleteFunc(jobs, func(job Job) bool { return job.ID == id })
	})
}

func (b *Book) Release(ctx context.Context, holder Process, needs ...string) (freed []string, err error) {
	err = b.change(ctx, func(jobs []Job) []Job {
		left := []Job{}
		for _, job := range jobs {
			if job.StartedAt != nil && job.Process == holder && len(job.Needs) > 0 {
				held := job.Needs
				job.Needs = slices.DeleteFunc(slices.Clone(held), func(need string) bool {
					return len(needs) == 0 || slices.Contains(needs, need)
				})
				for _, need := range held {
					if !slices.Contains(job.Needs, need) {
						freed = append(freed, need)
					}
				}
				if len(job.Needs) == 0 {
					continue
				}
			}
			left = append(left, job)
		}
		return left
	})
	return freed, err
}

func (b *Book) Jobs() ([]Job, error) {
	jobs, err := b.file.Read()
	if err != nil {
		return nil, fmt.Errorf("read the jobs: %w", err)
	}
	return b.current(jobs), nil
}

func (b *Book) current(jobs []Job) []Job {
	return slices.DeleteFunc(jobs, func(job Job) bool {
		return !b.Alive(job.Process.PID, job.Process.Start) ||
			job.Brief && job.StartedAt != nil && time.Since(*job.StartedAt) > briefLimit
	})
}

func (b *Book) change(ctx context.Context, apply func([]Job) []Job) error {
	if err := b.file.Change(ctx, func(jobs []Job) []Job { return apply(b.current(jobs)) }); err != nil {
		return fmt.Errorf("change the jobs: %w", err)
	}
	return nil
}
