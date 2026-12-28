package busy

import "strings"

// commandsIn splits a shell text into its simple commands, each as its words without their quotes. It
// knows as much of Bash and PowerShell as it takes to tell a command from a text that speaks of one.
func commandsIn(text string, powershell bool) [][]string {
	r := &reader{text: []rune(strings.ReplaceAll(text, "\r\n", "\n")), powershell: powershell, escape: '\\'}
	if powershell {
		r.escape = '`'
	}
	for r.at < len(r.text) {
		r.step()
	}
	r.endCommand()
	return r.commands
}

type reader struct {
	text       []rune
	at         int
	powershell bool
	escape     rune
	word       []rune
	inWord     bool
	command    []string
	commands   [][]string
	heredocs   []string
}

func (r *reader) step() {
	c := r.text[r.at]
	switch {
	case c == r.escape && r.at+1 < len(r.text):
		// An escaped end of line goes on with the same command.
		if next := r.text[r.at+1]; next == '\n' {
			r.endWord()
		} else {
			r.add(next)
		}
		r.at += 2
	case r.powershell && c == '@' && (r.sees("@'\n") || r.sees("@\"\n")):
		r.hereString()
	case c == '\'' || c == '"':
		r.quoted(c)
	case c == '$' && r.sees("${"):
		for r.at < len(r.text) && r.text[r.at] != '}' {
			r.add(r.text[r.at])
			r.at++
		}
		r.at++
	case c == '#' && !r.inWord:
		for r.at < len(r.text) && r.text[r.at] != '\n' {
			r.at++
		}
	case !r.powershell && r.sees("<<") && !r.sees("<<<"):
		r.heredoc()
	case c == '\n':
		r.endCommand()
		r.at++
		r.skipHeredocs()
	case c == '&' && r.at > 0 && r.text[r.at-1] == '>':
		r.add(c)
		r.at++
	case strings.ContainsRune(";|&(){}`", c):
		r.endCommand()
		r.at++
	case c == ' ' || c == '\t':
		r.endWord()
		r.at++
	default:
		r.add(c)
		r.at++
	}
}

func (r *reader) sees(ahead string) bool {
	return strings.HasPrefix(string(r.text[r.at:min(len(r.text), r.at+len(ahead))]), ahead)
}

func (r *reader) add(c rune) {
	r.word = append(r.word, c)
	r.inWord = true
}

func (r *reader) endWord() {
	if r.inWord {
		r.command = append(r.command, string(r.word))
	}
	r.word, r.inWord = nil, false
}

func (r *reader) endCommand() {
	r.endWord()
	if len(r.command) > 0 {
		r.commands = append(r.commands, r.command)
	}
	r.command = nil
}

func (r *reader) quoted(quote rune) {
	r.inWord = true
	for r.at++; r.at < len(r.text); r.at++ {
		c := r.text[r.at]
		if c == quote {
			r.at++
			return
		}
		if c == r.escape && quote == '"' && r.at+1 < len(r.text) {
			r.at++
			c = r.text[r.at]
		}
		r.add(c)
	}
}

func (r *reader) hereString() {
	end := "\n" + string(r.text[r.at+1]) + "@"
	r.inWord = true
	for r.at += 2; r.at < len(r.text); r.at++ {
		if r.sees(end) {
			r.at += len(end)
			return
		}
		r.add(r.text[r.at])
	}
}

func (r *reader) heredoc() {
	r.endWord()
	r.at += 2
	for r.at < len(r.text) && strings.ContainsRune("- \t", r.text[r.at]) {
		r.at++
	}
	var end []rune
	for r.at < len(r.text) && !strings.ContainsRune(" \t\n;|&()<>", r.text[r.at]) {
		if !strings.ContainsRune(`'"\`, r.text[r.at]) {
			end = append(end, r.text[r.at])
		}
		r.at++
	}
	if len(end) > 0 {
		r.heredocs = append(r.heredocs, string(end))
	}
}

func (r *reader) skipHeredocs() {
	for _, end := range r.heredocs {
		for r.at < len(r.text) {
			start := r.at
			for r.at < len(r.text) && r.text[r.at] != '\n' {
				r.at++
			}
			line := string(r.text[start:r.at])
			r.at = min(r.at+1, len(r.text))
			if strings.TrimLeft(line, "\t") == end {
				break
			}
		}
	}
	r.heredocs = nil
}
