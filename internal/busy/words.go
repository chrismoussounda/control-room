package busy

import (
	"slices"
	"strings"
)

// commandsIn splits a shell text into its simple commands, each as its words without their quotes. It
// knows as much of Bash and PowerShell as it takes to tell a command from a text that speaks of one.
func commandsIn(text string, powershell bool) [][]string {
	r := &reader{text: []rune(strings.ReplaceAll(text, "\r\n", "\n")), powershell: powershell, escape: '\\', missing: map[string]bool{}}
	if powershell {
		r.escape = '`'
	}
	r.run(false)
	return r.commands
}

type reader struct {
	text       []rune
	at         int
	powershell bool
	escape     rune
	commands   [][]string
	// line is where the commands of the present line start among all of them.
	line     int
	heredocs []string
	// missing holds the ends that are nowhere ahead, so that they are looked for only once.
	missing map[string]bool
	current
}

type current struct {
	word    []rune
	inWord  bool
	command []string
	// toFile tells that the next word is the target of a redirection.
	toFile bool
}

// run reads to the end of the text, or of the $(...) it is in.
func (r *reader) run(nested bool) {
	depth := 0
	for r.at < len(r.text) {
		switch r.text[r.at] {
		case '(':
			depth++
		case ')':
			if nested && depth == 0 {
				r.at++
				r.endCommand()
				return
			}
			depth--
		}
		r.step()
	}
	r.endCommand()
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
	case r.powershell && (r.sees("@'\n") || r.sees("@\"\n")):
		r.hereString()
	case !r.powershell && r.sees("$'"):
		r.at++
		r.quoted('\'', true)
	case c == '\'' || c == '"':
		r.quoted(c, c == '"')
	case r.sees("$((") && r.skipTo("))"), len(r.command) == 0 && !r.inWord && r.sees("((") && r.skipTo("))"):
	case r.sees("${") && r.skipTo("}"):
	case c == '#' && !r.inWord:
		for r.at < len(r.text) && r.text[r.at] != '\n' {
			r.at++
		}
	case !r.powershell && r.sees("<<<"):
		r.endWord()
		r.at += 3
	case !r.powershell && r.sees("<<"):
		r.heredoc()
	case c == '>' || c == '<' || r.sees("&>"):
		r.redirection()
	case c == '\n':
		r.endCommand()
		r.at++
		r.endLine()
	case strings.ContainsRune(";|&()`", c), strings.ContainsRune("{}", c) && r.isBlock():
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

// isBlock tells a brace that opens or ends a block from one that is part of a word, as in find's {}.
func (r *reader) isBlock() bool {
	return r.powershell || !r.inWord && (r.at+1 == len(r.text) || strings.ContainsRune(" \t\n;)", r.text[r.at+1]))
}

// skipTo takes everything up to that end as part of the word.
func (r *reader) skipTo(end string) bool {
	if r.missing[end] {
		return false
	}
	for at := r.at; at+len(end) <= len(r.text); at++ {
		if string(r.text[at:at+len(end)]) == end {
			r.word = append(r.word, r.text[r.at:at+len(end)]...)
			r.inWord = true
			r.at = at + len(end)
			return true
		}
	}
	r.missing[end] = true
	return false
}

// redirection leaves out the operator, the number before it and the file after it.
func (r *reader) redirection() {
	if strings.Trim(string(r.word), "0123456789*") == "" {
		r.word, r.inWord = nil, false
	}
	r.endWord()
	for r.at < len(r.text) && strings.ContainsRune("<>&|", r.text[r.at]) {
		r.at++
	}
	r.toFile = r.at < len(r.text) && r.text[r.at] != '('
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
		if !r.toFile {
			r.command = append(r.command, string(r.word))
		}
		r.toFile = false
	}
	r.word, r.inWord = nil, false
}

func (r *reader) endCommand() {
	r.endWord()
	if len(r.command) > 0 {
		r.commands = append(r.commands, r.command)
	}
	r.command, r.toFile = nil, false
}

func (r *reader) quoted(quote rune, escapes bool) {
	r.inWord = true
	for r.at++; r.at < len(r.text); r.at++ {
		c := r.text[r.at]
		switch {
		case c == quote:
			r.at++
			return
		case c == r.escape && escapes && r.at+1 < len(r.text):
			r.at++
			r.add(r.text[r.at])
		case quote == '"' && r.sees("$(") && !r.sees("$(("):
			r.at += 2
			r.substitution()
			r.at--
		case quote == '"' && c == '`' && !r.powershell:
			end := slices.Index(r.text[r.at+1:], '`')
			if end < 0 {
				return
			}
			r.commands = append(r.commands, commandsIn(string(r.text[r.at+1:r.at+1+end]), false)...)
			r.at += end + 1
		default:
			r.add(c)
		}
	}
}

// substitution reads the commands of a $(...) inside a quoted text, then goes back to that text.
func (r *reader) substitution() {
	outer, heredocs := r.current, r.heredocs
	r.current, r.heredocs = current{}, nil
	r.run(true)
	r.current, r.heredocs = outer, heredocs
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

// endLine takes the heredocs the line announced: text, unless a shell of that line reads them.
func (r *reader) endLine() {
	read := slices.ContainsFunc(r.commands[min(r.line, len(r.commands)):], func(command []string) bool {
		return slices.ContainsFunc(command, func(word string) bool { return slices.Contains(shells, program(word)) })
	})
	for _, end := range r.heredocs {
		var body []string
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
			body = append(body, line)
		}
		if read {
			r.commands = append(r.commands, commandsIn(strings.Join(body, "\n"), false)...)
		}
	}
	r.heredocs, r.line = nil, len(r.commands)
}
