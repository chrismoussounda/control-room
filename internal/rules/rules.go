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

	"github.com/chrismoussounda/control-room/internal/approvals"
	"github.com/chrismoussounda/control-room/internal/busy"
	"github.com/chrismoussounda/control-room/internal/git"
)

type Rule string

const (
	OnePull     Rule = "one-open-pull-request"
	NoForcePush Rule = "no-force-push"
	NoTrailer   Rule = "no-ai-trailer"
	UserYes     Rule = "user-yes"
	PullText    Rule = "pull-request-text"
	UpToDate    Rule = "up-to-date"
)

type Project struct {
	Rules []Rule `json:"rules"`
	Block bool   `json:"block,omitempty"`
	// Headings that the text of a pull request has, each on its line.
	Headings []string `json:"headings,omitempty"`
}

type Book struct {
	Path       string
	Repository func(folder string) string
	Pulls      func(ctx context.Context, folder, repository string) ([]Pull, error)
	Commit     func(ctx context.Context, folder, ref string) (string, error)
	PullHead   func(ctx context.Context, folder, repository, pull string) (Head, error)
	Remote     func(ctx context.Context, folder, branch string) (git.Remote, error)
	ByName     func(ctx context.Context, folder string) (bool, error)
	Branch     func(ctx context.Context, folder string) (string, error)
	HasYes     func(action approvals.Action, commit, branch, base string) (bool, error)
	Holds      func(ctx context.Context, folder, branch, base string) (bool, error)
}

type Head struct {
	Commit string `json:"headRefOid"`
	Base   string `json:"baseRefName"`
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
	moved, sent := map[string]bool{}, map[string]bool{}
	needsYes := func(project Project, unsure bool, missing func() string) {
		if !slices.Contains(project.Rules, UserYes) {
			return
		}
		why := onItsOwn
		if !unsure {
			why = missing()
		}
		if why != "" {
			tell(project, UserYes, why)
		}
	}
	folder, lost := event.Cwd, false
	busy.AnyCommand(event.Input.Command, event.Tool == "PowerShell", func(name string, args []string) bool {
		switch name {
		case "cd", "set-location", "pushd":
			if len(args) > 0 {
				to := args[len(args)-1]
				folder, lost = within(folder, to), lost || unresolved(to)
			}
		case "git":
			to, command, rest := gitCommand(args)
			before := args[:len(args)-len(rest)]
			at := within(folder, to)
			name := strings.ToLower(b.Repository(at))
			project := projects[name]
			if command != "push" {
				moved[name] = moved[name] || !slices.Contains(readOnly, command)
			}
			if command == "push" && forced(rest) {
				tell(project, NoForcePush, "Force-pushes stay in the history of GitHub. Add a commit on top and push normally.")
			}
			if command == "commit" && isSigned(project, at, rest) {
				tell(project, NoTrailer, "No trace of an AI in a commit: drop the trailer.")
			}
			if command == "push" {
				needsYes(project, moved[name] || lost || unresolved(to), func() string { return b.pushWithoutYes(ctx, at, before, rest) })
				sent[name] = true
			}
		case "gh":
			repository, rest := ghCommand(args)
			if len(rest) < 2 || rest[0] != "pr" || !slices.Contains([]string{"create", "new", "edit", "merge", "checkout", "co"}, rest[1]) {
				return false
			}
			pull := cmp.Or(append(readOptions(rest[2:], mergeValues).plain, "")...)
			if address := pullAddress.FindStringSubmatch(pull); address != nil {
				repository = address[1]
			}
			here := strings.ToLower(b.Repository(folder))
			at := strings.ToLower(cmp.Or(repository, here))
			project := projects[at]
			if isSigned(project, folder, rest) {
				tell(project, NoTrailer, "No trace of an AI in a pull request: drop the line.")
			}
			isNew := rest[1] == "create" || rest[1] == "new"
			if slices.Contains(project.Rules, PullText) && (isNew || rest[1] == "edit") {
				if why := project.textToFix(folder, rest[2:], isNew); why != "" {
					tell(project, PullText, why)
				}
			}
			if slices.Contains(project.Rules, UpToDate) && isNew {
				why := "Run this on its own line: what comes before it can change the branch."
				if !moved[here] && !sent[here] && !lost {
					why = b.behind(ctx, folder, at, rest[2:])
				}
				if why != "" {
					tell(project, UpToDate, why)
				}
			}
			switch rest[1] {
			case "checkout", "co":
				moved[here] = true
				return false
			case "merge":
				needsYes(project, sent[at] || lost, func() string { return b.mergeWithoutYes(ctx, folder, repository, pull, rest[2:]) })
				// With --delete-branch, gh goes back to the main branch and pulls it.
				moved[here] = true
				return false
			case "edit":
				sent[at] = sent[at] || readOptions(rest[2:], createValues).has("--base", "-B")
				return false
			}
			needsYes(project, moved[here] || sent[here] || lost, func() string { return b.pullWithoutYes(ctx, folder, at, rest[2:]) })
			if slices.Contains(project.Rules, OnePull) {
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

var homes = []string{"~", "$HOME", "${HOME}"}

func unresolved(to string) bool {
	for _, start := range homes {
		to = strings.TrimPrefix(to, start)
	}
	return strings.Contains(to, "$")
}

// A folder that only the shell can work out is most often the top of this one.
func within(folder, to string) string {
	if unresolved(to) {
		return folder
	}
	if home, err := os.UserHomeDir(); err == nil {
		for _, start := range homes {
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
