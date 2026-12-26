package terminal

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	KindShell  = "shell"
	KindClaude = "claude"

	DefaultProfile = "claude"
)

var ErrInvalidRequest = errors.New("invalid terminal request")

type Request struct {
	Kind    string `json:"kind"`
	Profile string `json:"profile"`
	Cwd     string `json:"cwd"`
	Cols    int    `json:"cols"`
	Rows    int    `json:"rows"`
	// Resume is the id of the session Claude goes on with; only the agent itself sets it.
	Resume string `json:"-"`
}

type Launcher struct {
	Home     string
	Profiles func() ([]string, error)
	Environ  func() []string
	Shell    []string
}

func (l Launcher) Spec(req Request) (Spec, error) {
	dir := req.Cwd
	if dir == "" {
		dir = l.Home
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() || !filepath.IsAbs(dir) {
		return Spec{}, fmt.Errorf("%w: %q is not a folder", ErrInvalidRequest, req.Cwd)
	}
	spec := Spec{Dir: dir, Cols: req.Cols, Rows: req.Rows}

	switch req.Kind {
	case KindShell:
		if len(l.Shell) == 0 {
			return Spec{}, errors.New("no shell is configured")
		}
		spec.Title = "shell · " + filepath.Base(dir)
		spec.Command, spec.Args = l.Shell[0], l.Shell[1:]
		spec.Env = l.Environ()
	case KindClaude:
		profiles, err := l.Profiles()
		if err != nil {
			return Spec{}, fmt.Errorf("list the profiles: %w", err)
		}
		if !slices.Contains(profiles, req.Profile) {
			return Spec{}, fmt.Errorf("%w: unknown profile %q", ErrInvalidRequest, req.Profile)
		}
		spec.Title = req.Profile + " · " + filepath.Base(dir)
		spec.Command = "claude"
		if req.Resume != "" {
			spec.Args = []string{"--resume", req.Resume}
		}
		spec.Env = sessionEnviron(l.Environ())
		// With the variable set, Claude Code reads its global settings inside the folder, which the
		// default profile keeps next to it instead.
		if req.Profile != DefaultProfile {
			spec.Env = append(spec.Env, "CLAUDE_CONFIG_DIR="+filepath.Join(l.Home, "."+req.Profile))
		}
	default:
		return Spec{}, fmt.Errorf("%w: unknown kind %q", ErrInvalidRequest, req.Kind)
	}
	return spec, nil
}

// An agent started from inside a Claude session inherits variables that would make the new session
// its child, which among other things stops it from writing a transcript.
func sessionEnviron(environ []string) []string {
	inSession := slices.ContainsFunc(environ, func(entry string) bool {
		return strings.HasPrefix(strings.ToUpper(entry), "CLAUDECODE=")
	})
	kept := make([]string, 0, len(environ))
	for _, entry := range environ {
		name, _, _ := strings.Cut(strings.ToUpper(entry), "=")
		switch {
		case name == "CLAUDE_CONFIG_DIR":
		case inSession && (name == "CLAUDECODE" || name == "CLAUDE_PID" || name == "CLAUDE_EFFORT" || strings.HasPrefix(name, "CLAUDE_CODE_")):
		default:
			kept = append(kept, entry)
		}
	}
	return kept
}
