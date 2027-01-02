package session

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	mostPast = 20
	mostName = 120
)

// A turn that was cut can leave a lot of output after the last title.
var pastTails = []int64{1 << 20, 32 << 20}

var ErrStillOpen = errors.New("this session is still open")

// Past is a conversation that no process holds any more.
type Past struct {
	ID       string    `json:"id"`
	Title    string    `json:"title"`
	At       time.Time `json:"at"`
	Tokens   int       `json:"tokens"`
	Profiles []string  `json:"profiles"`
	Dir      string    `json:"-"`
}

type pastFile struct {
	id, path string
	at       time.Time
	profiles []string
}

func (l Lister) Past(ctx context.Context, folder string) ([]Past, error) {
	open, err := l.openIDs(ctx)
	if err != nil {
		return nil, err
	}
	return l.past(ctx, folder, mostPast, func(id string) bool { return !open[id] })
}

func (l Lister) PastOne(ctx context.Context, folder, sessionID string) (Past, error) {
	open, err := l.openIDs(ctx)
	if err != nil {
		return Past{}, err
	}
	if open[sessionID] {
		return Past{}, ErrStillOpen
	}
	found, err := l.past(ctx, folder, 1, func(id string) bool { return id == sessionID })
	if err != nil {
		return Past{}, err
	}
	if len(found) == 0 {
		return Past{}, ErrNoTranscript
	}
	return found[0], nil
}

func (l Lister) openIDs(ctx context.Context) (map[string]bool, error) {
	open, err := l.open(ctx)
	if err != nil {
		return nil, err
	}
	ids := make(map[string]bool, len(open))
	for _, r := range open {
		ids[r.SessionID] = true
	}
	return ids, nil
}

func (l Lister) past(ctx context.Context, folder string, most int, wanted func(id string) bool) ([]Past, error) {
	files, copies, err := l.pastFiles(folder, wanted)
	if err != nil {
		return nil, err
	}
	found := []Past{}
	seen := map[string]bool{}
	for _, file := range files {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if len(found) == most {
			break
		}
		if seen[file.id] {
			continue
		}
		// Not resumeDir: two folders such as my-shop and my.shop have the same project name.
		dir, err := startDir(file.path)
		if err != nil || !inside(folder, dir) {
			continue
		}
		end := endOf(file.path)
		if end.title == "" || wentOnElsewhere(file, copies[file.id]) {
			continue
		}
		seen[file.id] = true
		found = append(found, Past{ID: file.id, Title: end.title, At: file.at, Tokens: end.tokens, Profiles: file.profiles, Dir: dir})
	}
	return found, nil
}

type transcriptEnd struct {
	title  string
	tokens int
	talks  bool

	size int64
	at   time.Time
}

// The page asks again every minute, and an end can be long to read.
var ends sync.Map

func endOf(path string) transcriptEnd {
	info, err := os.Stat(path)
	if err != nil {
		return transcriptEnd{}
	}
	if kept, ok := ends.Load(path); ok {
		if end := kept.(transcriptEnd); end.size == info.Size() && end.at.Equal(info.ModTime()) {
			return end
		}
	}
	end, err := readEnd(path)
	if err != nil {
		return transcriptEnd{}
	}
	end.size, end.at = info.Size(), info.ModTime()
	ends.Store(path, end)
	return end
}

func readEnd(path string) (transcriptEnd, error) {
	var end transcriptEnd
	said := ""
	for _, size := range pastTails {
		tail, err := readTail(path, size)
		if err != nil {
			return end, err
		}
		end.tokens, _ = lastContextSize(tail)
		end.talks = talks(tail)
		if end.title = titleIn(tail); end.title != "" {
			return end, nil
		}
		said = firstSaid(tail)
		if int64(len(tail)) < size {
			break
		}
	}
	end.title = oneLine(said)
	return end, nil
}

func talks(tail []byte) bool {
	for line := range bytes.Lines(tail) {
		for _, message := range lineMessages(line, 0, false) {
			switch message.Kind {
			case MessageAssistant, MessageTool, MessageResult:
				return true
			case MessageUser:
				if message.OpensTurn {
					return true
				}
			default:
			}
		}
	}
	return false
}

// A session resumed from another folder goes on in a second transcript, under that folder.
// One closed before anything was said there holds nothing to go on with.
func wentOnElsewhere(file pastFile, copies []string) bool {
	own, err := os.Stat(file.path)
	if err != nil {
		return false
	}
	return slices.ContainsFunc(copies, func(path string) bool {
		if path == file.path {
			return false
		}
		info, err := os.Stat(path)
		if err != nil || !info.ModTime().After(own.ModTime()) {
			return false
		}
		dir, err := startDir(path)
		if err != nil {
			return false
		}
		// A worktree, for one, is often deleted after its work.
		_, err = os.Stat(dir)
		return err == nil && endOf(path).talks
	})
}

// The copies of each conversation are those of every folder.
func (l Lister) pastFiles(folder string, wanted func(id string) bool) (files []pastFile, copies map[string][]string, err error) {
	places, err := l.transcriptPlaces()
	if err != nil {
		return nil, nil, err
	}
	copies = map[string][]string{}
	for _, place := range places {
		projects, err := os.ReadDir(place.dir)
		if err != nil {
			continue
		}
		for _, project := range projects {
			holds := mayHold(project.Name(), folder)
			entries, err := os.ReadDir(filepath.Join(place.dir, project.Name()))
			if err != nil {
				continue
			}
			for _, entry := range entries {
				id, isTranscript := strings.CutSuffix(entry.Name(), ".jsonl")
				if !isTranscript || !entry.Type().IsRegular() || !wanted(id) {
					continue
				}
				path := filepath.Join(place.dir, project.Name(), entry.Name())
				copies[id] = append(copies[id], path)
				if !holds {
					continue
				}
				info, err := entry.Info()
				if err != nil {
					continue
				}
				files = append(files, pastFile{
					id: id, path: path, at: info.ModTime().UTC(), profiles: place.profiles,
				})
			}
		}
	}
	slices.SortStableFunc(files, func(a, b pastFile) int { return b.at.Compare(a.at) })
	return files, copies, nil
}

type transcriptPlace struct {
	dir      string
	profiles []string
}

// Profiles can link their projects folder to another profile's: each of them can then resume what it holds.
func (l Lister) transcriptPlaces() ([]transcriptPlace, error) {
	profiles, err := l.Profiles()
	if err != nil {
		return nil, fmt.Errorf("list the profiles: %w", err)
	}
	var places []transcriptPlace
	var infos []os.FileInfo
	for _, profile := range profiles {
		dir := filepath.Join(l.Home, "."+profile, "projects")
		info, err := os.Stat(dir)
		if err != nil {
			continue
		}
		if i := slices.IndexFunc(infos, func(other os.FileInfo) bool { return os.SameFile(info, other) }); i >= 0 {
			places[i].profiles = append(places[i].profiles, profile)
			continue
		}
		infos = append(infos, info)
		places = append(places, transcriptPlace{dir: dir, profiles: []string{profile}})
	}
	return places, nil
}

// The name of a folder under it begins the same way, and so does the one of a neighbour such as shop-two.
func mayHold(project, folder string) bool {
	name := projectName(folder)
	return isProjectOf(project, folder) ||
		len(project) > len(name) && strings.EqualFold(project[:len(name)+1], name+"-")
}

func inside(folder, dir string) bool {
	plain := func(path string) string {
		return strings.ToLower(strings.TrimRight(strings.ReplaceAll(path, `\`, "/"), "/")) + "/"
	}
	return strings.HasPrefix(plain(dir), plain(folder))
}

// Claude Code writes these again at each turn.
func titleIn(tail []byte) string {
	var given, made, prompt string
	for line := range bytes.Lines(tail) {
		if !bytes.Contains(line, []byte(`-title"`)) && !bytes.Contains(line, []byte(`"last-prompt"`)) {
			continue
		}
		var entry struct {
			Type   string `json:"type"`
			Given  string `json:"customTitle"`
			Made   string `json:"aiTitle"`
			Prompt string `json:"lastPrompt"`
		}
		if json.Unmarshal(line, &entry) != nil {
			continue
		}
		switch entry.Type {
		case "custom-title":
			given = entry.Given
		case "ai-title":
			made = entry.Made
		case "last-prompt":
			prompt = entry.Prompt
		}
	}
	return oneLine(cmp.Or(given, made, prompt))
}

func oneLine(text string) string {
	title := []rune(strings.Join(strings.Fields(text), " "))
	if len(title) > mostName {
		return string(title[:mostName]) + "…"
	}
	return string(title)
}

// Claude Code gives no title to a conversation that only took messages through its inbox.
func firstSaid(tail []byte) string {
	for line := range bytes.Lines(tail) {
		for _, message := range lineMessages(line, 0, false) {
			if message.Kind == MessageUser && message.Text != "" {
				return message.Text
			}
		}
	}
	return ""
}
