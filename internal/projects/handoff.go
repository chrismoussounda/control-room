package projects

import (
	"regexp"
	"strings"
)

var (
	heading = regexp.MustCompile(`^(#{1,6})\s+(.+?)\s*$`)
	current = regexp.MustCompile(`(?i)\bopen now\b|\bread first\b|^next\b`)
)

type Section struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

// Sessions write the newest heading at the top; a file where they did not shows an old list, so the title goes with the text.
func currentOf(text string) Section {
	var found Section
	level, fenced := 0, false
	var kept []string
	for line := range strings.Lines(text) {
		line = strings.TrimRight(line, "\r\n")
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			fenced = !fenced
		}
		parts := heading.FindStringSubmatch(line)
		if fenced || parts == nil {
			if level > 0 {
				kept = append(kept, line)
			}
			continue
		}
		if level > 0 {
			if len(parts[1]) <= level {
				break
			}
			kept = append(kept, line)
			continue
		}
		if current.MatchString(parts[2]) {
			level, found.Title = len(parts[1]), parts[2]
		}
	}
	found.Text = strings.TrimSpace(strings.Join(kept, "\n"))
	return found
}
