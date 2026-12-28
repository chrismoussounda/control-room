package turns

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/chrismoussounda/control-room/internal/agent"
	"github.com/chrismoussounda/control-room/internal/load"
)

const (
	lockLimit = 5 * time.Second
	lockRetry = 50 * time.Millisecond
	readLimit = time.Second
	readRetry = 5 * time.Millisecond
)

var errBroken = errors.New("the list is not one of jobs")

// ErrNeverFits tells that waiting would be of no use.
var ErrNeverFits = errors.New("this machine has not that much memory")

// Book keeps the jobs in a file, because each one waits in a process of its own.
type Book struct {
	path   string
	Alive  func(pid int, procStart string) bool
	Memory func() (load.Room, error)
}

// Beside names its file after the config, as the busy state is.
func Beside(config string) *Book {
	return &Book{path: config + ".turns"}
}

// Take starts the job if it can and tells why not otherwise. The caller asks again until it can: the job
// keeps its place in the list while the process that asks lives. Once started, it lives as long as holder.
func (b *Book) Take(ctx context.Context, job Job, holder Process, now time.Time) (reason string, err error) {
	memory, err := b.Memory()
	if errors.Is(err, errors.ErrUnsupported) {
		// What cannot be shared is still watched.
		memory, err = load.Room{Free: math.MaxInt64, Total: math.MaxInt64}, nil
	}
	if err != nil {
		return "", err
	}
	if job.Memory > 0 && job.Memory+spare > memory.Total {
		return "", fmt.Errorf("%w: %d MB asked, %d MB in all", ErrNeverFits, job.Memory>>20, memory.Total>>20)
	}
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
		if reason = waitsFor(job.ID, jobs, memory.Free, now); reason == "" {
			started := now.UTC()
			jobs[at].StartedAt, jobs[at].Process = &started, holder
		}
		return jobs
	})
	return reason, err
}

// Start lists a job that starts whatever the room left, so that the others count with it.
func (b *Book) Start(ctx context.Context, job Job, holder Process, now time.Time) error {
	started := now.UTC()
	job.AskedAt, job.StartedAt, job.Process = started, &started, holder
	return b.change(ctx, func(jobs []Job) []Job {
		jobs = slices.DeleteFunc(jobs, func(other Job) bool { return other.ID == job.ID })
		return append(jobs, job)
	})
}

// First puts a job before the others that wait. It tells false when that job no longer waits.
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

func (b *Book) Drop(ctx context.Context, id string) error {
	return b.change(ctx, func(jobs []Job) []Job {
		return slices.DeleteFunc(jobs, func(job Job) bool { return job.ID == id })
	})
}

// Release frees the needs a process holds, all of them when none is named, and gives those it freed.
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

// Jobs lists those whose process still runs, in the order they came.
func (b *Book) Jobs() ([]Job, error) {
	content, err := b.read()
	if errors.Is(err, fs.ErrNotExist) {
		return []Job{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the jobs: %w", err)
	}
	jobs := []Job{}
	if err := json.Unmarshal(content, &jobs); err != nil {
		return nil, fmt.Errorf("read the jobs: %w: %w", errBroken, err)
	}
	return slices.DeleteFunc(jobs, func(job Job) bool {
		return !b.Alive(job.Process.PID, job.Process.Start) ||
			job.Brief && job.StartedAt != nil && time.Since(*job.StartedAt) > briefLimit
	}), nil
}

// read tries for a moment: Windows refuses while the file is being replaced.
func (b *Book) read() ([]byte, error) {
	for deadline := time.Now().Add(readLimit); ; time.Sleep(readRetry) {
		content, err := os.ReadFile(b.path)
		if err == nil || errors.Is(err, fs.ErrNotExist) || time.Now().After(deadline) {
			return content, err
		}
	}
}

func (b *Book) change(ctx context.Context, apply func([]Job) []Job) error {
	release, err := b.lock(ctx)
	if err != nil {
		return err
	}
	defer release()
	jobs, err := b.Jobs()
	if errors.Is(err, errBroken) {
		// Left as it is, a broken file would stop every job from now on.
		jobs, err = nil, nil
	}
	if err != nil {
		return err
	}
	content, err := json.Marshal(apply(jobs))
	if err != nil {
		return fmt.Errorf("write the jobs: %w", err)
	}
	if err := agent.ReplaceFile(b.path, content); err != nil {
		return fmt.Errorf("write the jobs: %w", err)
	}
	return nil
}

func (b *Book) lock(ctx context.Context) (release func(), err error) {
	if err := os.MkdirAll(filepath.Dir(b.path), 0o700); err != nil {
		return nil, fmt.Errorf("lock the jobs: %w", err)
	}
	for deadline := time.Now().Add(lockLimit); ; {
		release, err := agent.Lock(b.path)
		if err == nil {
			return release, nil
		}
		if !errors.Is(err, agent.ErrRunning) {
			return nil, err
		}
		if time.Now().After(deadline) {
			return nil, errors.New("lock the jobs: another process keeps the list")
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(lockRetry):
		}
	}
}
