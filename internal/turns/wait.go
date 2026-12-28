package turns

import (
	"context"
	"errors"
	"time"
)

const (
	lookEvery = 2 * time.Second
	tellEvery = time.Minute
	// lookFailures in a row are borne: another program can keep the list for a moment.
	lookFailures = 5
)

var ErrWaitedTooLong = errors.New("no room for this job in the time it was given")

// Wait returns once the job has started. It tells why it waits, at first and then every minute.
func (b *Book) Wait(ctx context.Context, job Job, holder Process, limit time.Duration, tell func(reason string)) error {
	var told time.Time
	failures := 0
	for deadline := time.Now().Add(limit); ; {
		now := time.Now()
		reason, err := b.Take(ctx, job, holder, now)
		if ctx.Err() != nil {
			// The list is told without the context, which has ended.
			return errors.Join(ctx.Err(), b.Drop(context.WithoutCancel(ctx), job.ID))
		}
		if err == nil && reason == "" {
			return nil
		}
		if err == nil {
			failures = 0
		} else if failures++; failures >= lookFailures || errors.Is(err, ErrNeverFits) {
			// The caller may run it all the same: in the list it would keep room as one that waits.
			_ = b.Drop(context.WithoutCancel(ctx), job.ID)
			return err
		}
		if err == nil && now.Sub(told) >= tellEvery {
			tell(reason)
			told = now
		}
		if now.After(deadline) {
			return errors.Join(ErrWaitedTooLong, b.Drop(ctx, job.ID))
		}
		select {
		case <-ctx.Done():
		case <-time.After(lookEvery):
		}
	}
}
