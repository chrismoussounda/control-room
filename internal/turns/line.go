package turns

import (
	"path"
	"regexp"
	"slices"
	"strings"
)

var assignment = regexp.MustCompile(`^\w+=`)

type word struct {
	text   string
	quoted bool
}

// programs gives the programs a line starts, each with its arguments, but those that agent run or agent turn
// already looks after. What is in quotes is only named, as in a commit message, unless a shell is to run it.
func programs(line string, escape rune) []string {
	var found []string
	for _, words := range split(line, escape) {
		for len(words) > 0 && assignment.MatchString(words[0].text) {
			words = words[1:]
		}
		if len(words) == 0 {
			continue
		}
		program := strings.TrimSuffix(strings.ToLower(path.Base(strings.ReplaceAll(words[0].text, `\`, "/"))), ".exe")
		if program == "agent" && len(words) > 1 && (words[1].text == "run" || words[1].text == "turn") {
			continue
		}
		shell := slices.Contains([]string{"bash", "sh", "cmd", "powershell", "pwsh"}, program)
		texts := []string{words[0].text}
		for _, word := range words[1:] {
			switch {
			case !word.quoted:
				texts = append(texts, word.text)
			case shell:
				found = append(found, programs(word.text, escape)...)
			default:
				texts = append(texts, `""`)
			}
		}
		found = append(found, strings.Join(texts, " "))
	}
	return found
}

// split cuts a line into its commands and those into words, without the quotes and the comments.
func split(line string, escape rune) [][]word {
	var commands [][]word
	var words []word
	var text strings.Builder
	var quote rune
	quoted, escaped, comment := false, false, false
	endWord := func() {
		if text.Len() > 0 || quoted {
			words = append(words, word{text: text.String(), quoted: quoted})
		}
		text.Reset()
		quoted = false
	}
	endCommand := func() {
		endWord()
		if len(words) > 0 {
			commands = append(commands, words)
		}
		words = nil
	}
	for _, r := range line {
		switch {
		case comment && r != '\n':
		case escaped:
			if quote != 0 && !strings.ContainsRune("\"$`\\", r) {
				text.WriteRune(escape)
			}
			text.WriteRune(r)
			escaped = false
		case r == escape && quote != '\'':
			escaped = true
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				text.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote, quoted = r, true
		case strings.ContainsRune("&|;\n", r):
			comment = false
			endCommand()
		case r == '#' && text.Len() == 0 && !quoted:
			comment = true
		case r == ' ' || r == '\t' || r == '\r':
			endWord()
		default:
			text.WriteRune(r)
		}
	}
	endCommand()
	return commands
}
