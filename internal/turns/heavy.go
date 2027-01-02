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

const heavyFile = ".regie/heavy.json"

var (
	goesFirst = regexp.MustCompile(`^\s*cd\s+(?:"([^"]+)"|'([^']+)'|([^\s;&|]+))\s*(?:&&|;|\n)`)
	continued = regexp.MustCompile("[\\\\`]\r?\n")
	gitBash   = regexp.MustCompile(`^/([a-zA-Z])(/|$)`)
)

type heavyCommand struct {
	Match string `json:"match"`
	// Both are in MB, as people write them.
	Memory uint64 `json:"memory"`
	Disk   uint64 `json:"disk"`
}

func heavyNeeds(folder, command string, escape rune) (memory, disk uint64, err error) {
	parts := programs(continued.ReplaceAllString(command, " "), escape)
	for dir := startFolder(folder, command); ; dir = filepath.Dir(dir) {
		path := filepath.Join(dir, heavyFile)
		content, err := os.ReadFile(path) //nolint:gosec // the project's own file
		if errors.Is(err, fs.ErrNotExist) {
			if dir == filepath.Dir(dir) {
				return 0, 0, nil
			}
			continue
		}
		if err != nil {
			return 0, 0, fmt.Errorf("read the heavy commands: %w", err)
		}
		var list struct {
			Commands []heavyCommand `json:"commands"`
		}
		if err := json.Unmarshal(content, &list); err != nil {
			return 0, 0, fmt.Errorf("read %s: %w", path, err)
		}
		for _, heavy := range list.Commands {
			match, err := regexp.Compile(heavy.Match)
			if err != nil {
				return 0, 0, fmt.Errorf("read %s: %w", path, err)
			}
			if heavy.Match != "" && slices.ContainsFunc(parts, match.MatchString) {
				return heavy.Memory << 20, heavy.Disk << 20, nil
			}
		}
		return 0, 0, nil
	}
}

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
