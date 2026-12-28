// Package checks runs the checks of a project and keeps what they said of each content.
package checks

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/chrismoussounda/control-room/internal/git"
)

// planFile lists the checks of a project, at its root.
const planFile = ".regie/checks.json"

const defaultMemory = 1000

// ErrNoPlan tells that the project lists no checks.
var ErrNoPlan = errors.New("the commit has no " + planFile)

type Check struct {
	Name string `json:"name"`
	// Run is a command line for the system's shell: cmd on Windows, sh elsewhere.
	Run string `json:"run"`
	// Folder is where it runs, from the root of the project.
	Folder string            `json:"folder"`
	Env    map[string]string `json:"env"`
	// Memory is in MB, as people write it; defaultMemory when none is given.
	Memory uint64 `json:"memory"`
	// Paths are git's pathspecs: the check is for a change that touches one of them, or for any when empty.
	Paths []string `json:"paths"`
}

type Plan struct {
	// Each are the light checks, for every commit.
	Each []Check `json:"each"`
	// Lend names what the light checks need and git does not hold, from the root of the project.
	Lend []string `json:"lend"`
	// Last are the full checks, for the last commit of a branch only.
	Last []Check `json:"last"`
}

// ReadPlan reads the list as the commit has it: an edit that is not committed must not hide a check.
func ReadPlan(ctx context.Context, root, commit string) (Plan, error) {
	if there, err := has(ctx, root, commit, planFile); err != nil || !there {
		return Plan{}, errors.Join(err, ErrNoPlan)
	}
	content, err := git.Output(ctx, root, "show", commit+":"+planFile)
	if err != nil {
		return Plan{}, err
	}
	var plan Plan
	if err := json.Unmarshal([]byte(content), &plan); err != nil {
		return Plan{}, fmt.Errorf("read %s: %w", planFile, err)
	}
	if err := errors.Join(valid(plan.Each), valid(plan.Last)); err != nil {
		return Plan{}, fmt.Errorf("%s: %w", planFile, err)
	}
	for _, name := range plan.Lend {
		if !filepath.IsLocal(name) || filepath.Clean(name) == "." {
			return Plan{}, fmt.Errorf("%s: %q is not a folder of the project", planFile, name)
		}
	}
	withMemory(plan.Each)
	withMemory(plan.Last)
	return plan, nil
}

func withMemory(checks []Check) {
	for i := range checks {
		if checks[i].Memory == 0 {
			checks[i].Memory = defaultMemory
		}
	}
}

func has(ctx context.Context, root, commit, path string) (bool, error) {
	found, err := git.Output(ctx, root, "ls-tree", "--name-only", "--full-tree", commit, "--", path)
	return found != "", err
}

func valid(checks []Check) error {
	names := map[string]bool{}
	for _, check := range checks {
		if check.Name == "" || check.Run == "" {
			return errors.New("a check needs a name and a command")
		}
		if names[check.Name] {
			return fmt.Errorf("two checks are named %q", check.Name)
		}
		names[check.Name] = true
		if check.Folder != "" && !filepath.IsLocal(check.Folder) {
			return fmt.Errorf("%q runs outside the project", check.Name)
		}
	}
	return nil
}
