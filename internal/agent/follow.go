package agent

import (
	"context"
	"time"
)

// Follow calls run with the config of a file, and again with the new one each time the file changes: an
// agent without a window cannot be told in another way that its machine was enrolled again.
func Follow(ctx context.Context, path string, every time.Duration, run func(context.Context, Config) error) error {
	cfg, err := Load(path)
	if err != nil {
		return err
	}
	for {
		next, changed, err := runUntilChange(ctx, path, every, cfg, run)
		if !changed {
			return err
		}
		cfg = next
	}
}

func runUntilChange(ctx context.Context, path string, every time.Duration, cfg Config,
	run func(context.Context, Config) error,
) (next Config, changed bool, err error) {
	ctx, cancel := context.WithCancel(ctx)
	watched := make(chan struct{})
	go func() {
		defer close(watched)
		ticker := time.NewTicker(every)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
			if found, err := Load(path); err == nil && found != cfg {
				next, changed = found, true
				cancel()
				return
			}
		}
	}()
	err = run(ctx, cfg)
	cancel()
	<-watched
	return next, changed, err
}
