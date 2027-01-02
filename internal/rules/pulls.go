package rules

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
)

const textInFile = "Write the text of the pull request to a file, and give it with --body-file."

// The reader of commands leaves a $ for what a command gives.
var shellValue = regexp.MustCompile(`^\s*\$(\w*|\{\w+\})\s*$`)

var leftToFill = regexp.MustCompile(`@@\w+@@`)

// An edit that leaves the text alone has nothing to check.
func (p Project) textToFix(folder string, args []string, isNew bool) string {
	given := readOptions(args, createValues)
	text, path := given.value("--body", "-b"), given.value("--body-file", "-F")
	if !isNew && !given.has("--body", "-b", "--body-file", "-F") {
		return ""
	}
	if path == "-" || strings.Contains(path, "$") || shellValue.MatchString(text) || text == "" && path == "" {
		return textInFile
	}
	if path != "" {
		content, err := os.ReadFile(within(folder, path))
		if err != nil {
			return fmt.Sprintf("The text of the pull request could not be read (%v). Write the file first, in a command of its own.", err)
		}
		text = strings.TrimPrefix(string(content), "\ufeff")
	}
	lines := strings.Split(text, "\n")
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	var missing []string
	for _, heading := range p.Headings {
		if !slices.Contains(lines, heading) {
			missing = append(missing, heading)
		}
	}
	if len(missing) > 0 {
		return "The text of the pull request lacks: " + strings.Join(missing, ", ") + "."
	}
	if left := leftToFill.FindString(text); left != "" {
		return "The text of the pull request still holds " + left + ": fill it in."
	}
	return ""
}

func (b *Book) behind(ctx context.Context, folder, repository string, args []string) string {
	asked, why := b.proposed(ctx, folder, repository, args)
	if why != "" {
		return why
	}
	holds, err := b.Holds(ctx, folder, asked.commit, asked.base)
	if err != nil {
		return fmt.Sprintf("The branch could not be compared with its base (%v). Fetch it first.", err)
	}
	if !holds {
		return "On origin, " + asked.branch + " lacks the last commits of " + asked.base + ": bring them in, run the checks again and push first."
	}
	return ""
}
