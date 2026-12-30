package git

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// Checkout is the working folder that a folder belongs to.
type Checkout struct {
	Root string `json:"root"`
	// Branch is empty when none is checked out.
	Branch string `json:"branch,omitempty"`
	// Repository is the end of the origin's address, such as owner/name: the address itself can hold a
	// password, and its host can be an alias of one machine.
	Repository string `json:"repository,omitempty"`
}

// CheckoutOf reads git's files instead of running git: it is asked for every open session, every few seconds.
func CheckoutOf(folder string) *Checkout {
	if !filepath.IsAbs(folder) {
		return nil
	}
	root := filepath.Clean(folder)
	for {
		if gitDir := gitDirOf(root); gitDir != "" {
			return read(root, gitDir)
		}
		parent := filepath.Dir(root)
		if parent == root {
			return nil
		}
		root = parent
	}
}

func gitDirOf(root string) string {
	path := filepath.Join(root, ".git")
	info, err := os.Stat(path)
	if err != nil {
		return ""
	}
	if !info.IsDir() {
		// A worktree or a submodule has a file that names the folder.
		named, found := strings.CutPrefix(firstLine(path), "gitdir: ")
		if !found {
			return ""
		}
		path = from(root, named)
	}
	if firstLine(filepath.Join(path, "HEAD")) == "" {
		return ""
	}
	return path
}

func read(root, gitDir string) *Checkout {
	checkout := &Checkout{Root: root}
	// Two sessions can name one folder by two paths, or in another case on Windows.
	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		checkout.Root = resolved
	}
	// A repository that keeps its refs in a reftable has a HEAD that says nothing.
	if branch, found := strings.CutPrefix(firstLine(filepath.Join(gitDir, "HEAD")), "ref: refs/heads/"); found && branch != ".invalid" {
		checkout.Branch = branch
	}
	common := gitDir
	if named := firstLine(filepath.Join(gitDir, "commondir")); named != "" {
		common = from(gitDir, named)
	}
	checkout.Repository = repositoryOf(originOf(filepath.Join(common, "config")))
	return checkout
}

func from(folder, path string) string {
	path = filepath.FromSlash(path)
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(folder, path)
}

func firstLine(path string) string {
	data, err := os.ReadFile(path) //nolint:gosec // a file of git's, beside the folder of a session
	if err != nil {
		return ""
	}
	line, _, _ := strings.Cut(string(data), "\n")
	return strings.TrimSpace(line)
}

func originOf(config string) string {
	file, err := os.Open(config) //nolint:gosec // as firstLine
	if err != nil {
		return ""
	}
	defer file.Close() //nolint:errcheck
	inOrigin := false
	for lines := bufio.NewScanner(file); lines.Scan(); {
		line := strings.TrimSpace(lines.Text())
		if strings.HasPrefix(line, "[") {
			inOrigin = line == `[remote "origin"]`
			continue
		}
		if key, value, found := strings.Cut(line, "="); inOrigin && found && strings.EqualFold(strings.TrimSpace(key), "url") {
			return strings.Trim(strings.TrimSpace(value), `"`)
		}
	}
	return ""
}

func repositoryOf(address string) string {
	address = strings.TrimSuffix(strings.TrimRight(strings.ReplaceAll(address, `\`, "/"), "/"), ".git")
	if _, path, found := strings.Cut(address, "://"); found {
		_, address, _ = strings.Cut(path, "/")
	} else if _, path, found := strings.Cut(address, ":"); found {
		address = path
	}
	parts := strings.FieldsFunc(address, func(r rune) bool { return r == '/' })
	if len(parts) > 2 {
		parts = parts[len(parts)-2:]
	}
	return strings.ToLower(strings.Join(parts, "/"))
}
