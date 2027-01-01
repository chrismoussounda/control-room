package rules

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/chrismoussounda/control-room/internal/busy"
)

type Rule string

const (
	OnePull     Rule = "one-open-pull-request"
	NoForcePush Rule = "no-force-push"
	NoTrailer   Rule = "no-ai-trailer"
)

type Project struct {
	Rules []Rule `json:"rules"`
	Block bool   `json:"block,omitempty"`
}

type Book struct {
	Path       string
	Repository func(folder string) string
	Pulls      func(ctx context.Context, folder, repository string) ([]Pull, error)
}

type Pull struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
}

type Broken struct {
	Rule Rule
	Why  string
}

type Verdict struct {
	Broken []Broken
	Block  bool
}

var trailer = regexp.MustCompile(`(?i)co-authored-by:\s*claude|generated with \[?claude|noreply@anthropic\.com`)

func (b *Book) Judge(ctx context.Context, event busy.Event) (Verdict, error) {
	if event.Name != "PreToolUse" || event.Input.Command == "" {
		return Verdict{}, nil
	}
	projects, err := b.projects()
	if err != nil || len(projects) == 0 {
		return Verdict{}, err
	}
	var verdict Verdict
	var failed []error
	tell := func(project Project, rule Rule, why string) {
		if !slices.Contains(project.Rules, rule) {
			return
		}
		verdict.Block = verdict.Block || project.Block
		if !slices.ContainsFunc(verdict.Broken, func(one Broken) bool { return one.Rule == rule }) {
			verdict.Broken = append(verdict.Broken, Broken{rule, why})
		}
	}
	isSigned := func(project Project, folder string, args []string) bool {
		if !slices.Contains(project.Rules, NoTrailer) {
			return false
		}
		found, err := signed(event.Input.Command, folder, args)
		failed = append(failed, err)
		return found
	}
	folder := event.Cwd
	busy.AnyCommand(event.Input.Command, event.Tool == "PowerShell", func(name string, args []string) bool {
		switch name {
		case "cd", "set-location", "pushd":
			if len(args) > 0 {
				folder = within(folder, args[len(args)-1])
			}
		case "git":
			to, command, rest := gitCommand(args)
			if command != "push" && command != "commit" {
				return false
			}
			at := within(folder, to)
			project := projects[strings.ToLower(b.Repository(at))]
			if command == "push" && forced(rest) {
				tell(project, NoForcePush, "Force-pushes stay in the history of GitHub. Add a commit on top and push normally.")
			}
			if command == "commit" && isSigned(project, at, rest) {
				tell(project, NoTrailer, "No trace of an AI in a commit: drop the trailer.")
			}
		case "gh":
			repository, rest := ghCommand(args)
			if len(rest) < 2 || rest[0] != "pr" || !slices.Contains([]string{"create", "new", "edit"}, rest[1]) {
				return false
			}
			project := projects[strings.ToLower(cmp.Or(repository, b.Repository(folder)))]
			if isSigned(project, folder, rest) {
				tell(project, NoTrailer, "No trace of an AI in a pull request: drop the line.")
			}
			if rest[1] != "edit" && slices.Contains(project.Rules, OnePull) {
				pulls, err := b.Pulls(ctx, folder, repository)
				failed = append(failed, err)
				if len(pulls) > 0 {
					tell(project, OnePull, fmt.Sprintf("Pull request %d (%s) is open. One at a time: put this work on its branch, or wait until it is merged.", pulls[0].Number, pulls[0].Title))
				}
			}
		}
		return false
	})
	return verdict, errors.Join(failed...)
}

func (b *Book) projects() (map[string]Project, error) {
	content, err := os.ReadFile(b.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the rules: %w", err)
	}
	var file struct {
		Projects map[string]Project `json:"projects"`
	}
	if err := json.Unmarshal(content, &file); err != nil {
		return nil, fmt.Errorf("read the rules: %w", err)
	}
	projects := make(map[string]Project, len(file.Projects))
	for name, project := range file.Projects {
		projects[strings.ToLower(name)] = project
	}
	return projects, nil
}

var drive = regexp.MustCompile(`^/([a-zA-Z])(/|$)`)

func within(folder, to string) string {
	if home, err := os.UserHomeDir(); err == nil {
		for _, start := range []string{"~", "$HOME", "${HOME}"} {
			if rest, found := strings.CutPrefix(to, start); found && (rest == "" || strings.ContainsAny(rest[:1], `/\`)) {
				to = home + rest
			}
		}
	}
	// Git Bash has its own names for the folders of Windows.
	if filepath.Separator == '\\' {
		if at := drive.FindStringSubmatch(to); at != nil {
			to = at[1] + ":/" + strings.TrimPrefix(to[2:], "/")
		} else if to == "/tmp" || strings.HasPrefix(to, "/tmp/") {
			to = os.TempDir() + to[len("/tmp"):]
		} else if strings.HasPrefix(to, "/") {
			to = filepath.VolumeName(folder) + to
		}
	}
	if to == "" || filepath.IsAbs(to) {
		return filepath.Clean(cmp.Or(to, folder))
	}
	return filepath.Join(folder, to)
}

func ghCommand(args []string) (repository string, rest []string) {
	for i := 0; i < len(args); i++ {
		name, value, given := strings.Cut(args[i], "=")
		if name != "-R" && name != "--repo" {
			rest = append(rest, args[i])
			continue
		}
		if !given && i+1 < len(args) {
			i++
			value = args[i]
		}
		repository = strings.TrimPrefix(value, "github.com/")
	}
	return repository, rest
}

func gitCommand(args []string) (folder, command string, rest []string) {
	for i := 0; i < len(args); i++ {
		switch {
		case slices.Contains([]string{"-C", "-c", "--git-dir", "--work-tree", "--namespace"}, args[i]):
			if args[i] == "-C" && i+1 < len(args) {
				folder = args[i+1]
			}
			i++
		case !strings.HasPrefix(args[i], "-"):
			return folder, args[i], args[i+1:]
		}
	}
	return folder, "", nil
}

var shortForce = regexp.MustCompile(`^-[a-zA-Z]*f[a-zA-Z]*$`)

func forced(args []string) bool {
	return slices.ContainsFunc(args, func(arg string) bool {
		return strings.HasPrefix(arg, "--force") || shortForce.MatchString(arg) || len(arg) > 1 && arg[0] == '+'
	})
}

// A heredoc is not among the arguments: then the whole command is searched.
func signed(command, folder string, args []string) (bool, error) {
	if strings.Contains(command, "<<") || strings.Contains(command, "$(") {
		args = append(slices.Clone(args), command)
	}
	if slices.ContainsFunc(args, trailer.MatchString) {
		return true, nil
	}
	for i, arg := range args {
		name, path, given := strings.Cut(arg, "=")
		if !slices.Contains([]string{"-F", "--file", "--body-file"}, name) {
			continue
		}
		if !given && i+1 < len(args) {
			path = args[i+1]
		}
		if path == "-" {
			return trailer.MatchString(command), nil
		}
		text, err := os.ReadFile(within(folder, path))
		if err != nil {
			return false, fmt.Errorf("check a message: %w", err)
		}
		if trailer.Match(text) {
			return true, nil
		}
	}
	return false, nil
}

func (v Verdict) Answer() any {
	if len(v.Broken) == 0 {
		return nil
	}
	lines := make([]string, len(v.Broken))
	for i, broken := range v.Broken {
		lines[i] = fmt.Sprintf("[%s] %s", broken.Rule, broken.Why)
	}
	text := strings.Join(lines, "\n")
	output := map[string]string{"hookEventName": "PreToolUse"}
	if v.Block {
		output["permissionDecision"] = "deny"
		output["permissionDecisionReason"] = "A rule of the user forbids this. Do not look for another way to do it.\n" + text
		return map[string]any{"hookSpecificOutput": output}
	}
	output["additionalContext"] = "This goes against a rule of the user. It was let through for now: tell them, and do not do it again.\n" + text
	return map[string]any{"hookSpecificOutput": output, "systemMessage": "Régie: " + text}
}
