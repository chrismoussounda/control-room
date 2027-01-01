package checks

import (
	"context"
	"errors"
	"sync"

	"github.com/chrismoussounda/control-room/internal/git"
)

type Work struct {
	Folder string
	Lend   []string
	Steps  []Step
	Last   Step
}

type Want struct {
	Commit string `json:"commit"`
	Check  string `json:"check"`
	Light  bool   `json:"light,omitempty"`
	Key    string `json:"key"`
}

func ReadWork(ctx context.Context, root, base, commit string) (Work, error) {
	plan, err := ReadPlan(ctx, root, commit)
	if err != nil {
		return Work{}, err
	}
	work := Work{Folder: root, Lend: plan.Lend, Last: Step{Commit: commit}}
	if work.Last.Tree, err = git.Output(ctx, root, "rev-parse", commit+"^{tree}"); err != nil {
		return Work{}, err
	}
	if work.Steps, err = Steps(ctx, root, base, commit, plan.Each); err != nil {
		return Work{}, err
	}
	work.Last.Checks, err = Wanted(ctx, root, base, commit, plan.Last)
	return work, err
}

func (r Runner) RunAll(ctx context.Context, work Work) (passed bool, err error) {
	var light, full bool
	var lightErr, fullErr error
	var both sync.WaitGroup
	both.Go(func() { light, lightErr = r.RunSteps(ctx, work.Folder, work.Lend, work.Steps) })
	both.Go(func() {
		if full = len(work.Last.Checks) == 0; !full {
			full, fullErr = r.Run(ctx, work.Folder, work.Last.Checks)
		}
	})
	both.Wait()
	return light && full, errors.Join(lightErr, fullErr)
}

func (w Work) Wants() []Want {
	var wants []Want
	add := func(step Step, light bool) {
		for _, check := range step.Checks {
			wants = append(wants, Want{Commit: step.Commit, Check: check.Name, Light: light, Key: key(step.Tree, check)})
		}
	}
	for _, step := range w.Steps {
		add(step, true)
	}
	add(w.Last, false)
	return wants
}
