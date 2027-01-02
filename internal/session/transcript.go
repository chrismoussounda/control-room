package session

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const (
	pageMessages = 60
	// The hub relays answers of 1 MB at most.
	pageBytes = 600 << 10
	// Most of a transcript is not conversation, so a page is also bounded by what it reads.
	pageScan        = 32 << 20
	backwardChunk   = 256 << 10
	lineSearchChunk = 64 << 10
)

var ErrNoTranscript = errors.New("no transcript for this session")

type Page struct {
	// A session resumed in another folder goes on in another file, where the offsets of the first mean nothing.
	Transcript string    `json:"transcript"`
	From       int64     `json:"from"`
	To         int64     `json:"to"`
	Reset      bool      `json:"reset"`
	Messages   []Message `json:"messages"`
	Turn       *Turn     `json:"turn,omitempty"`
}

type Turn struct {
	StartedAt time.Time `json:"startedAt"`
	Tokens    int       `json:"tokens"`
	Response  string    `json:"response,omitempty"`
}

type Position struct {
	Transcript string
	Offset     int64
}

func (l Lister) LatestMessages(of Conversation) (Page, error) {
	return readTranscript(l, of, func(t transcript) (Page, error) { return t.latest() })
}

func (l Lister) MessagesAfter(of Conversation, at Position) (Page, error) {
	return readTranscript(l, of, func(t transcript) (Page, error) {
		if !t.holds(at) {
			return t.reset()
		}
		return t.forward(at.Offset)
	})
}

func (l Lister) MessagesBefore(of Conversation, at Position) (Page, error) {
	return readTranscript(l, of, func(t transcript) (Page, error) {
		if !t.holds(at) {
			return t.reset()
		}
		return t.backward(at.Offset)
	})
}

func readTranscript[T any](l Lister, of Conversation, read func(transcript) (T, error)) (T, error) {
	var none T
	path, err := l.transcriptPath(of)
	if err != nil {
		return none, err
	}
	file, err := os.Open(path) //nolint:gosec // path is built from folder listings under the profile folders
	if err != nil {
		return none, fmt.Errorf("open the transcript: %w", err)
	}
	defer file.Close() //nolint:errcheck
	end, err := lastLineEnd(file)
	if err != nil {
		return none, fmt.Errorf("read the transcript: %w", err)
	}
	name := fnv.New64a()
	_, _ = name.Write([]byte(path))
	t := transcript{file: file, name: strconv.FormatUint(name.Sum64(), 36), end: end, subagent: of.Subagent != ""}
	answer, err := read(t)
	if err != nil {
		return none, fmt.Errorf("read the transcript: %w", err)
	}
	return answer, nil
}

func (l Lister) transcriptPath(of Conversation) (string, error) {
	if of.Subagent != "" {
		return l.subagentPath(of)
	}
	dirs, err := l.everyProfileDir()
	if err != nil {
		return "", err
	}
	return newestUnder(dirs, of.Session)
}

// Not profileDirs: of the profiles that share a sessions folder it keeps one, and the transcript
// may be under another.
func (l Lister) everyProfileDir() ([]string, error) {
	profiles, err := l.Profiles()
	if err != nil {
		return nil, err
	}
	dirs := make([]string, 0, len(profiles))
	for _, profile := range profiles {
		dirs = append(dirs, filepath.Join(l.Home, "."+profile))
	}
	return dirs, nil
}

func newestUnder(profileDirs []string, sessionID string) (string, error) {
	var newest string
	var newestInfo os.FileInfo
	for _, dir := range profileDirs {
		path := newestTranscript(dir, sessionID)
		if path == "" {
			continue
		}
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		// Profiles can share one projects folder; the same file must keep one path, which names it.
		if newestInfo == nil || !os.SameFile(info, newestInfo) && info.ModTime().After(newestInfo.ModTime()) {
			newest, newestInfo = path, info
		}
	}
	if newest == "" {
		return "", ErrNoTranscript
	}
	return newest, nil
}

type transcript struct {
	file *os.File
	name string
	// Claude Code may be writing the line after the last whole one.
	end      int64
	subagent bool
}

func (t transcript) messages(line []byte, offset int64, most limits) []Message {
	return lineMessagesWithPictures(line, offset, most, t.subagent)
}

func (t transcript) pageMessages(line []byte, offset int64) []Message {
	return withoutPictures(t.messages(line, offset, inPage))
}

func (t transcript) holds(at Position) bool {
	if at.Transcript != t.name || at.Offset < 0 || at.Offset > t.end {
		return false
	}
	if at.Offset == 0 {
		return true
	}
	before := make([]byte, 1)
	_, err := t.file.ReadAt(before, at.Offset-1)
	return err == nil && before[0] == '\n'
}

func (t transcript) line(from int64) ([]byte, error) {
	line, err := bufio.NewReaderSize(io.NewSectionReader(t.file, from, min(t.end-from, pageScan)), lineSearchChunk).ReadBytes('\n')
	if errors.Is(err, io.EOF) {
		err = nil
	}
	return line, err
}

func (t transcript) latest() (Page, error) { return t.backward(t.end) }

func (t transcript) reset() (Page, error) {
	page, err := t.latest()
	page.Reset = true
	return page, err
}

func (t transcript) forward(from int64) (Page, error) {
	page := Page{Transcript: t.name, From: from, To: from, Messages: []Message{}}
	content, err := io.ReadAll(io.NewSectionReader(t.file, from, min(t.end-from, pageScan)))
	if err != nil {
		return Page{}, err
	}
	size := 0
	for len(content) > 0 && len(page.Messages) < pageMessages && size < pageBytes {
		stop := bytes.IndexByte(content, '\n')
		if stop < 0 {
			break
		}
		messages := t.pageMessages(content[:stop], page.To)
		size += jsonSize(messages)
		page.Messages = append(page.Messages, messages...)
		page.To += int64(stop) + 1
		content = content[stop+1:]
	}
	return page, nil
}

func (t transcript) backward(to int64) (Page, error) {
	page := Page{Transcript: t.name, From: to, To: to, Messages: []Message{}}
	lines := backwardLines{file: t.file, start: max(to-1, 0)}
	var newestFirst [][]Message
	count, size := 0, 0
	for page.From > 0 && count < pageMessages && size < pageBytes && to-page.From < pageScan {
		line, offset, err := lines.next()
		if err != nil {
			return Page{}, err
		}
		messages := t.pageMessages(line, offset)
		count += len(messages)
		size += jsonSize(messages)
		newestFirst = append(newestFirst, messages)
		page.From = offset
	}
	for i := len(newestFirst) - 1; i >= 0; i-- {
		page.Messages = append(page.Messages, newestFirst[i]...)
	}
	var err error
	page.Turn, err = t.turnUnderWay(&lines, page.From)
	return page, err
}

func (t transcript) turnUnderWay(lines *backwardLines, from int64) (*Turn, error) {
	var turn *Turn
	counted := map[string]bool{}
	for at := from; at > 0 && from-at < pageScan; {
		line, offset, err := lines.next()
		if err != nil {
			return nil, err
		}
		at = offset
		messages := t.pageMessages(line, offset)
		for i := len(messages) - 1; i >= 0; i-- {
			message := messages[i]
			if message.Kind == MessageTurnEnd || message.Kind == MessageInterrupted {
				return turn, nil
			}
			if turn == nil {
				turn = &Turn{Response: message.Response}
			}
			if turn.Response == "" {
				turn.Response = message.Response
			}
			turn.StartedAt = message.At
			if !counted[message.Response] {
				counted[message.Response] = true
				turn.Tokens += message.Tokens
			}
			if message.OpensTurn {
				return turn, nil
			}
		}
	}
	return turn, nil
}

type backwardLines struct {
	file  *os.File
	start int64
	held  []byte
}

func (b *backwardLines) next() (line []byte, offset int64, err error) {
	for {
		if i := bytes.LastIndexByte(b.held, '\n'); i >= 0 {
			line, offset = b.held[i+1:], b.start+int64(i)+1
			b.held = b.held[:i]
			return line, offset, nil
		}
		if b.start == 0 {
			line, b.held = b.held, nil
			return line, 0, nil
		}
		size := min(b.start, backwardChunk)
		grown := make([]byte, size, size+int64(len(b.held)))
		if _, err := b.file.ReadAt(grown, b.start-size); err != nil {
			return nil, 0, err
		}
		b.held = append(grown, b.held...)
		b.start -= size
	}
}

func lastLineEnd(file *os.File) (int64, error) {
	info, err := file.Stat()
	if err != nil {
		return 0, err
	}
	for end := info.Size(); end > 0; {
		chunk := make([]byte, min(end, lineSearchChunk))
		start := end - int64(len(chunk))
		if _, err := file.ReadAt(chunk, start); err != nil {
			return 0, err
		}
		if i := bytes.LastIndexByte(chunk, '\n'); i >= 0 {
			return start + int64(i) + 1, nil
		}
		end = start
	}
	return 0, nil
}

func jsonSize(messages []Message) int {
	if len(messages) == 0 {
		return 0
	}
	encoded, _ := json.Marshal(messages)
	return len(encoded)
}
