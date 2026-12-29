package terminal

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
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
	// Prompt is what the resumed session is told at once; only the agent itself sets it.
	Prompt string `json:"-"`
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
		spec.Env = outsideSession(l.Environ())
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
			if req.Prompt != "" {
				spec.Args = append(spec.Args, req.Prompt)
			}
		}
		spec.Env = withoutProfile(outsideSession(l.Environ()))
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

// sessionVariable leaves the user's own CLAUDE_CODE_ settings, as the path of Git Bash, which have the same
// prefix.
var sessionVariable = regexp.MustCompile(`^(CLAUDECODE|NO_COLOR|CLAUDE_PID|CLAUDE_EFFORT|CLAUDE_CODE_((CHILD|SESSION|MESSAGING|STARTER)_\w+|ENTRYPOINT|EXECPATH|SSE_PORT|FORCE_SESSION_PERSISTENCE))$`)

// An agent started from inside a Claude session inherits variables that would make a session it opens, or
// one started from its shells, a child of that session, which among other things stops it from writing a
// transcript. NO_COLOR, which Claude Code sets for its commands, would take the colours away.
func outsideSession(environ []string) []string {
	if !slices.ContainsFunc(environ, func(entry string) bool { return variable(entry) == "CLAUDECODE" }) {
		return environ
	}
	return slices.DeleteFunc(slices.Clone(environ), func(entry string) bool {
		return sessionVariable.MatchString(variable(entry))
	})
}

func withoutProfile(environ []string) []string {
	return slices.DeleteFunc(slices.Clone(environ), func(entry string) bool { return variable(entry) == "CLAUDE_CONFIG_DIR" })
}

func variable(entry string) string {
	name, _, _ := strings.Cut(strings.ToUpper(entry), "=")
	return name
}
