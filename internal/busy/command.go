package busy

import (
	"regexp"
	"slices"
	"strings"
)

var (
	assignment = regexp.MustCompile(`^\w+=`)
	production = regexp.MustCompile(`(?i)\bprod(?:uction)?\b`)

	keywords  = []string{"if", "then", "elif", "else", "while", "until", "do", "!"}
	wrappers  = []string{"sudo", "env", "time", "timeout", "nohup", "command", "exec", "xargs", "npx", "bunx"}
	shells    = []string{"bash", "sh", "zsh", "pwsh", "powershell", "cmd"}
	shellRuns = []string{"-c", "-lc", "/c", "-command"}
	deleters  = []string{"rm", "rmdir", "rd", "del", "erase", "ri", "unlink", "remove-item"}
	packagers = []string{"npm", "pnpm", "yarn", "bun"}
	deployers = []string{"vercel", "netlify", "wrangler", "fly", "flyctl"}
)

// reservedForUser tells whether a shell command does what only the user may decide. It is a net under
// the rules of the sessions and no wall: a script that does it goes through.
func reservedForUser(text string, powershell bool) bool {
	return slices.ContainsFunc(commandsIn(text, powershell), reserved)
}

func reserved(words []string) bool {
	for len(words) > 0 && (assignment.MatchString(words[0]) || slices.Contains(keywords, words[0])) {
		words = words[1:]
	}
	if len(words) == 0 {
		return false
	}
	name, args := program(words[0]), words[1:]
	switch {
	case slices.Contains(wrappers, name):
		return anyTail(args)
	case slices.Contains(shells, name):
		run := slices.IndexFunc(args, func(arg string) bool { return slices.Contains(shellRuns, strings.ToLower(arg)) })
		return run >= 0 && reservedForUser(strings.Join(args[run+1:], " "), name == "pwsh" || name == "powershell")
	case name == "git":
		return gitReserved(args)
	case name == "gh":
		return ghReserved(args)
	case slices.Contains(deleters, name):
		return true
	case slices.Contains(packagers, name):
		if slices.Contains(args, "dlx") || slices.Contains(args, "exec") {
			return anyTail(args)
		}
		return slices.Contains(args, "publish") && !slices.Contains(args, "run")
	case slices.Contains(deployers, name):
		return slices.Contains(args, "deploy") || slices.Contains(args, "--prod")
	case name == "docker-compose", name == "docker" && slices.Contains(args, "compose"):
		return slices.ContainsFunc(args, production.MatchString) && slices.ContainsFunc(args, func(arg string) bool {
			return slices.Contains([]string{"up", "down", "rm", "start", "stop", "restart"}, arg)
		})
	}
	return false
}

// anyTail looks for the command a wrapper runs, wherever the wrapper's own options end.
func anyTail(words []string) bool {
	for i := range words {
		if reserved(words[i:]) {
			return true
		}
	}
	return false
}

func program(word string) string {
	word = strings.ToLower(word)
	return strings.TrimSuffix(word[strings.LastIndexAny(word, `/\`)+1:], ".exe")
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
		return slices.Contains(args, "--") || slices.Contains(args, ".")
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
	rest := afterOptions(args[1:], "-R", "--repo")
	if len(rest) == 0 {
		return false
	}
	switch args[0] {
	case "pr":
		return rest[0] == "create" || rest[0] == "merge"
	case "release", "repo":
		return rest[0] == "create" || rest[0] == "delete"
	case "workflow":
		return rest[0] == "run"
	}
	return false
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

// hasFlag finds a one-letter option, alone or among others as in -xdf, or its long name.
func hasFlag(args []string, letters, long string) bool {
	return slices.ContainsFunc(args, func(arg string) bool {
		if strings.HasPrefix(arg, "--") {
			return arg == long
		}
		return strings.HasPrefix(arg, "-") && strings.ContainsAny(arg, letters)
	})
}
