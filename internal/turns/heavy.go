package turns

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// heavyFile lists the heavy commands of a project, at its root.
const heavyFile = ".regie/heavy.json"

var (
	goesFirst = regexp.MustCompile(`^\s*cd\s+(?:"([^"]+)"|'([^']+)'|([^\s;&|]+))\s*(?:&&|;|\n)`)
	continued = regexp.MustCompile("[\\\\`]\r?\n")
	gitBash   = regexp.MustCompile(`^/([a-zA-Z])(/|$)`)
)

type heavyCommand struct {
	// Match is a regular expression for the command, from its program on: see programs.
	Match string `json:"match"`
	// Memory is in MB, as people write it.
	Memory uint64 `json:"memory"`
}

// heavyMemory is what a command run in folder needs, in bytes; none for one that does not have to wait.
// The nearest list above the folder is the one that counts, and the first command that matches.
func heavyMemory(folder, command string, escape rune) (uint64, error) {
	parts := programs(continued.ReplaceAllString(command, " "), escape)
	for dir := startFolder(folder, command); ; dir = filepath.Dir(dir) {
		path := filepath.Join(dir, heavyFile)
		content, err := os.ReadFile(path) //nolint:gosec // the project's own file
		if errors.Is(err, fs.ErrNotExist) {
			if dir == filepath.Dir(dir) {
				return 0, nil
			}
			continue
		}
		if err != nil {
			return 0, fmt.Errorf("read the heavy commands: %w", err)
		}
		var list struct {
			Commands []heavyCommand `json:"commands"`
		}
		if err := json.Unmarshal(content, &list); err != nil {
			return 0, fmt.Errorf("read %s: %w", path, err)
		}
		for _, heavy := range list.Commands {
			match, err := regexp.Compile(heavy.Match)
			if err != nil {
				return 0, fmt.Errorf("read %s: %w", path, err)
			}
			if heavy.Match != "" && slices.ContainsFunc(parts, match.MatchString) {
				return heavy.Memory << 20, nil
			}
		}
		return 0, nil
	}
}

// startFolder follows the cd that often opens a command run from above the project.
func startFolder(folder, command string) string {
	found := goesFirst.FindStringSubmatch(command)
	if found == nil {
		return filepath.Clean(folder)
	}
	to := gitBash.ReplaceAllString(found[1]+found[2]+found[3], "$1:/")
	if rest, home := strings.CutPrefix(to, "~"); home {
		if dir, err := os.UserHomeDir(); err == nil {
			to = dir + rest
		}
	}
	if !filepath.IsAbs(to) {
		to = filepath.Join(folder, to)
	}
	return filepath.Clean(to)
}
