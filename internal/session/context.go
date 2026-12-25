package session

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
)

var transcriptTailSizes = []int64{4 << 20, 32 << 20}

type transcriptLine struct {
	Type            string `json:"type"`
	Subtype         string `json:"subtype"`
	IsSidechain     bool   `json:"isSidechain"`
	CompactMetadata struct {
		PostTokens int `json:"postTokens"`
	} `json:"compactMetadata"`
	Message struct {
		Usage struct {
			Input         int `json:"input_tokens"`
			CacheCreation int `json:"cache_creation_input_tokens"`
			CacheRead     int `json:"cache_read_input_tokens"`
		} `json:"usage"`
	} `json:"message"`
}

func ContextTokens(profileDir, sessionID string) int {
	path := newestTranscript(profileDir, sessionID)
	if path == "" {
		return 0
	}
	for _, size := range transcriptTailSizes {
		tail, err := readTail(path, size)
		if err != nil {
			return 0
		}
		if tokens, found := lastContextSize(tail); found {
			return tokens
		}
		if int64(len(tail)) < size {
			break
		}
	}
	return 0
}

// A session resumed from another folder leaves a transcript under each project folder.
func newestTranscript(profileDir, sessionID string) string {
	if sessionID == "" || filepath.Base(sessionID) != sessionID {
		return ""
	}
	projectsDir := filepath.Join(profileDir, "projects")
	projects, err := os.ReadDir(projectsDir)
	if err != nil {
		return ""
	}
	var newest string
	var newestInfo os.FileInfo
	for _, project := range projects {
		path := filepath.Join(projectsDir, project.Name(), sessionID+".jsonl")
		info, err := os.Stat(path)
		if err != nil || info.IsDir() {
			continue
		}
		if newestInfo == nil || info.ModTime().After(newestInfo.ModTime()) {
			newest, newestInfo = path, info
		}
	}
	return newest
}

// A compaction replaces the context, so the answers before its marker no longer say how large it is.
func lastContextSize(transcript []byte) (tokens int, found bool) {
	lines := bytes.Split(transcript, []byte("\n"))
	for i := len(lines) - 1; i >= 0; i-- {
		var line transcriptLine
		if json.Unmarshal(lines[i], &line) != nil || line.IsSidechain {
			continue
		}
		if line.Type == "system" && line.Subtype == "compact_boundary" {
			return line.CompactMetadata.PostTokens, true
		}
		if line.Type != "assistant" {
			continue
		}
		usage := line.Message.Usage
		if total := usage.Input + usage.CacheCreation + usage.CacheRead; total > 0 {
			return total, true
		}
	}
	return 0, false
}

func readTail(path string, limit int64) ([]byte, error) {
	file, err := os.Open(path) //nolint:gosec // path is built from folder listings under the profile folder
	if err != nil {
		return nil, err
	}
	defer file.Close() //nolint:errcheck

	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if info.Size() > limit {
		if _, err := file.Seek(-limit, io.SeekEnd); err != nil {
			return nil, err
		}
	}
	return io.ReadAll(io.LimitReader(file, limit))
}
