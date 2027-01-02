package busy

import (
	"regexp"
	"slices"
	"strings"
)

var (
	assignment = regexp.MustCompile(`^(?:\w+|(?:\[[\w.]+\])?\$[\w:]+)\+?=`)
	variable   = regexp.MustCompile(`^(?:\[[\w.]+\])?\$[\w:]+$`)
	production = regexp.MustCompile(`(?i)\bprod(?:uction)?\b`)
	runsText   = regexp.MustCompile(`^(?:-[a-z]*c|-command|//?[ck])$`)
	extension  = regexp.MustCompile(`\.(?:exe|cmd|bat|ps1)$`)

	keywords = []string{"if", "then", "elif", "else", "while", "until", "do", "!"}
	// wrappers run the command that follows their own options; these are the options that take a value.
	wrappers = map[string][]string{
		"sudo": {"-u", "-g", "-h", "-p", "-C"}, "env": {"-u", "-C"}, "time": {"-f", "-o"}, "nice": {"-n"},
		"timeout": {"-s", "-k"}, "xargs": {"-n", "-P", "-I", "-L", "-d", "-a", "-s", "-E"}, "exec": {"-a"},
		"nohup": nil, "command": nil, "builtin": nil, "winpty": nil,
		"npx": packageOptions, "pnpx": packageOptions, "bunx": packageOptions,
	}
	packageOptions = []string{"-p", "--package", "--prefix", "-C", "--dir", "--cwd", "-F", "--filter", "-w", "--workspace"}
	posixShells    = []string{"bash", "sh", "zsh"}
	shells         = append([]string{"pwsh", "powershell", "cmd"}, posixShells...)
	evaluators     = []string{"eval", "iex", "invoke-expression"}
	starters       = []string{"start-process", "saps", "start"}
	deleters       = []string{"rm", "rmdir", "rd", "del", "erase", "ri", "unlink", "remove-item"}
	packagers      = []string{"npm", "pnpm", "yarn", "bun"}
	deployers      = []string{"vercel", "netlify", "wrangler", "fly", "flyctl"}
	goingLive      = []string{"deploy", "redeploy", "--prod", "promote", "rollback", "remove", "rm", "delete", "destroy"}
)

// A net under the rules of the sessions and no wall: a script that does it goes through.
func reservedForUser(text string, powershell bool) bool {
	return AnyCommand(text, powershell, reserved)
}

type Judge func(name string, args []string) bool

// AnyCommand also judges what a wrapper, a shell or find starts.
func AnyCommand(text string, powershell bool, judge Judge) bool {
	return slices.ContainsFunc(commandsIn(text, powershell), judge.words)
}

func (judge Judge) words(words []string) bool {
	words = afterAssignments(words)
	if len(words) == 0 {
		return false
	}
	name, args := program(words[0]), words[1:]
	if withValue, wraps := wrappers[name]; wraps {
		return judge.wrapped(name, args, withValue)
	}
	switch {
	case slices.Contains(shells, name):
		return judge.shell(name, args)
	case slices.Contains(evaluators, name):
		return AnyCommand(strings.Join(args, " "), name != "eval", judge)
	case slices.Contains(starters, name):
		values := slices.DeleteFunc(slices.Clone(args), func(arg string) bool { return strings.HasPrefix(arg, "-") })
		return judge.words(strings.Fields(strings.ReplaceAll(strings.Join(values, " "), ",", " ")))
	case name == "find" && judge.find(args):
		return true
	case slices.Contains(packagers, name) && judge.packager(args):
		return true
	}
	return judge(name, args)
}

func reserved(name string, args []string) bool {
	switch {
	case name == "git":
		return gitReserved(args)
	case name == "gh":
		return ghReserved(args)
	case name == "find":
		return slices.Contains(args, "-delete")
	case slices.Contains(deleters, name):
		return true
	case slices.Contains(packagers, name):
		return packagerReserved(args)
	case slices.Contains(deployers, name):
		return deployerReserved(name, args)
	case name == "docker-compose", name == "docker" && slices.Contains(args, "compose"):
		return slices.ContainsFunc(args, production.MatchString) && containsAny(args, "up", "down", "rm", "start", "stop", "restart")
	}
	return false
}

func containsAny(args []string, wanted ...string) bool {
	return slices.ContainsFunc(args, func(arg string) bool { return slices.Contains(wanted, arg) })
}

func afterAssignments(words []string) []string {
	for len(words) > 0 {
		given := assignment.FindString(words[0])
		switch {
		case slices.Contains(keywords, words[0]):
			words = words[1:]
		case strings.Contains(given, "$") && given != words[0]:
			return append([]string{strings.TrimPrefix(words[0], given)}, words[1:]...)
		case given != "":
			words = words[1:]
		case len(words) > 1 && variable.MatchString(words[0]) && (words[1] == "=" || words[1] == "+="):
			words = words[2:]
		default:
			return words
		}
	}
	return nil
}

func program(word string) string {
	word = strings.ToLower(word)
	return extension.ReplaceAllString(word[strings.LastIndexAny(word, `/\`)+1:], "")
}

func (judge Judge) wrapped(name string, args, withValue []string) bool {
	if name == "command" && containsAny(args[:min(1, len(args))], "-v", "-V") {
		return false
	}
	args = afterOptions(args, withValue...)
	if name == "timeout" && len(args) > 0 {
		args = args[1:]
	}
	return judge.words(args)
}

func (judge Judge) shell(name string, args []string) bool {
	run := slices.IndexFunc(args, func(arg string) bool { return runsText.MatchString(strings.ToLower(arg)) })
	if run < 0 || run+1 == len(args) {
		return false
	}
	if slices.Contains(posixShells, name) {
		return AnyCommand(args[run+1], false, judge)
	}
	return AnyCommand(strings.Join(args[run+1:], " "), true, judge)
}

func (judge Judge) find(args []string) bool {
	for i := 0; i < len(args); i++ {
		if !slices.Contains([]string{"-exec", "-execdir", "-ok", "-okdir"}, args[i]) {
			continue
		}
		run := args[i+1:]
		if end := slices.IndexFunc(run, func(arg string) bool { return arg == ";" || arg == "+" }); end >= 0 {
			run = run[:end]
		}
		if judge.words(run) {
			return true
		}
		i += len(run)
	}
	return false
}

func (judge Judge) packager(args []string) bool {
	rest := afterOptions(args, packageOptions...)
	if len(rest) == 0 {
		return false
	}
	if containsAny(rest[:1], "dlx", "exec", "x") {
		return judge.words(afterOptions(rest[1:], packageOptions...))
	}
	return slices.Contains(deployers, program(rest[0])) && judge.words(rest)
}

func packagerReserved(args []string) bool {
	return slices.Contains(args, "publish") && !slices.Contains(args, "run")
}

func deployerReserved(name string, args []string) bool {
	if containsAny(args, goingLive...) {
		return true
	}
	if name != "vercel" || containsAny(args, "-h", "--help", "-v", "--version") {
		return false
	}
	// Vercel deploys when it is given no command, or only a folder.
	rest := afterOptions(args, "-t", "--token", "-S", "--scope", "--cwd", "-A", "--local-config")
	return len(rest) == 0 || strings.ContainsAny(rest[0], `./\`)
}

func gitReserved(args []string) bool {
	args = afterOptions(args, "-C", "-c", "--git-dir", "--work-tree", "--namespace")
	if len(args) == 0 {
		return false
	}
	command, args := args[0], args[1:]
	first := ""
	if len(args) > 0 {
		first = args[0]
	}
	switch command {
	case "push":
		return true
	case "branch":
		return hasFlag(args, "dD", "--delete")
	case "tag":
		return hasFlag(args, "d", "--delete")
	case "reset":
		return slices.Contains(args, "--hard")
	case "clean":
		return hasFlag(args, "f", "--force") && !hasFlag(args, "n", "--dry-run")
	case "checkout":
		return containsAny(args, "--", ".") || hasFlag(args, "f", "--force")
	case "switch":
		return hasFlag(args, "f", "--force") || slices.Contains(args, "--discard-changes")
	case "rm":
		return !slices.Contains(args, "--cached")
	case "restore":
		return !hasFlag(args, "S", "--staged") || hasFlag(args, "W", "--worktree")
	case "stash":
		return first == "drop" || first == "clear"
	case "worktree":
		return first == "remove"
	}
	return false
}

func ghReserved(args []string) bool {
	args = afterOptions(args, "-R", "--repo")
	if len(args) < 2 {
		return false
	}
	if args[0] == "api" {
		return ghWrites(args[1:])
	}
	rest := afterOptions(args[1:], "-R", "--repo")
	if len(rest) == 0 {
		return false
	}
	switch args[0] {
	case "pr":
		return containsAny(rest[:1], "create", "merge") || rest[0] == "close" && hasFlag(rest, "d", "--delete-branch")
	case "release":
		return containsAny(rest[:1], "create", "delete", "upload", "edit")
	case "repo":
		return containsAny(rest[:1], "create", "delete", "archive", "rename", "edit")
	case "workflow":
		return rest[0] == "run"
	}
	return false
}

// gh leaves GET as soon as a field is given. GraphQL sends its reads that way too, and names the others.
func ghWrites(args []string) bool {
	fields := false
	for i, arg := range args {
		method, given := strings.CutPrefix(arg, "--method=")
		if !given {
			method, given = strings.CutPrefix(arg, "-X")
		}
		if (arg == "-X" || arg == "--method") && i+1 < len(args) {
			method, given = args[i+1], true
		}
		if given {
			return !strings.EqualFold(strings.TrimPrefix(method, "="), "GET")
		}
		name, _, _ := strings.Cut(arg, "=")
		fields = fields || containsAny([]string{name}, "-f", "-F", "--field", "--raw-field", "--input")
	}
	if slices.Contains(args, "graphql") {
		return slices.ContainsFunc(args, func(arg string) bool { return strings.Contains(arg, "mutation") })
	}
	return fields
}

func afterOptions(args []string, withValue ...string) []string {
	for len(args) > 0 && strings.HasPrefix(args[0], "-") {
		skip := 1
		if slices.Contains(withValue, args[0]) {
			skip = 2
		}
		args = args[min(skip, len(args)):]
	}
	return args
}

func hasFlag(args []string, letters, long string) bool {
	return slices.ContainsFunc(args, func(arg string) bool {
		if strings.HasPrefix(arg, "--") {
			return arg == long
		}
		return strings.HasPrefix(arg, "-") && strings.ContainsAny(arg, letters)
	})
}
