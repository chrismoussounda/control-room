package projects

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/chrismoussounda/control-room/internal/git"
)

const (
	searchLimit  = 12 * time.Second
	searchLength = 200
	matchesShown = 200
	matchesEach  = 20
	lineShown    = 240
)

var ErrBadSearch = errors.New("this cannot be searched")

type Match struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Text string `json:"text"`
}

// Search reads the files that git knows or could add, without those that may hold a secret.
// The list is cut when a line may be missing from it, whatever the reason.
func (f Finder) Search(ctx context.Context, project, text string) (matches []Match, cut bool, err error) {
	if strings.TrimSpace(text) == "" || len(text) > searchLength || strings.ContainsAny(text, "\x00\r\n") || !utf8.ValidString(text) {
		return nil, false, ErrBadSearch
	}
	ctx, cancel := context.WithTimeout(ctx, searchLimit)
	defer cancel()
	folder, err := f.FolderOf(project)
	if err != nil {
		return nil, false, err
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil, false, err
	}
	defer root.Close() //nolint:errcheck // only read
	s := searcher{root: root, text: text, matches: []Match{}, files: map[string]*searched{}}
	for _, repository := range repositoriesOf(folder) {
		// With --untracked, git leaves out a file it follows when a rule ignores it.
		for pass, more := range [][]string{nil, {"--untracked"}} {
			args := append([]string{"grep", "--full-name", "--no-recurse-submodules", "--no-color", "--no-column", "-I", "-n", "-z", "-F", "-i"}, more...)
			words, err := git.Lines(ctx, filepath.Join(folder, repository.Folder), func(line string) bool {
				return s.take(repository.Folder, line, pass)
			}, append(args, "-e", text)...)
			if failed := (git.Failure{}); errors.As(err, &failed) && failed.Code == 1 {
				err = nil
			}
			if err != nil || words != "" {
				slog.WarnContext(ctx, "search a repository", "folder", repository.Folder, "error", err, "words", words)
				s.cut = true
			}
		}
	}
	return s.matches, s.cut, nil
}

type searched struct {
	pass, count int
	shown       bool
}

type searcher struct {
	root    *os.Root
	text    string
	matches []Match
	files   map[string]*searched
	cut     bool
}

func (s *searcher) take(folder, line string, pass int) bool {
	name, rest, _ := strings.Cut(line, "\x00")
	number, content, _ := strings.Cut(rest, "\x00")
	at, err := strconv.Atoi(number)
	if err != nil {
		return true
	}
	name = path.Join(filepath.ToSlash(folder), name)
	file := s.files[name]
	if file == nil {
		// The line of a match can be one of a key that only its whole file gives away.
		_, err := readIn(s.root, name)
		file = &searched{pass: pass, shown: err == nil}
		s.files[name] = file
		s.cut = s.cut || err != nil && !errors.Is(err, errKept)
	}
	if !file.shown || file.pass != pass {
		return true
	}
	if file.count++; file.count > matchesEach {
		s.cut = true
		return true
	}
	if len(s.matches) == matchesShown {
		s.cut = true
		return false
	}
	s.matches = append(s.matches, Match{File: name, Line: at, Text: around(strings.TrimRight(content, "\r"), s.text)})
	return true
}

// around keeps the part of a long line that holds the text.
func around(line, text string) string {
	line = strings.TrimSpace(line)
	runes := []rune(line)
	if len(runes) <= lineShown {
		return line
	}
	at := 0
	if lower, wanted := strings.ToLower(line), strings.ToLower(text); len(lower) == len(line) {
		at = utf8.RuneCountInString(lower[:max(0, strings.Index(lower, wanted))])
	}
	from := max(0, min(at-lineShown/4, len(runes)-lineShown))
	part := string(runes[from : from+lineShown])
	if from > 0 {
		part = "…" + part
	}
	if from+lineShown < len(runes) {
		part += "…"
	}
	return part
}
