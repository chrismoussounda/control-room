package checks

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chrismoussounda/control-room/internal/agent"
	"github.com/chrismoussounda/control-room/internal/sharedlist"
	"github.com/chrismoussounda/control-room/internal/turns"
)

const logShown = 64 << 10

type State string

const (
	Running State = "running"
	Passed  State = "passed"
	Failed  State = "failed"
	// Cut is for a check that ended without a verdict: it was stopped, or the files changed under it.
	Cut State = "cut"
)

type Result struct {
	Check     string        `json:"check"`
	Run       string        `json:"run"`
	State     State         `json:"state"`
	StartedAt time.Time     `json:"startedAt"`
	Took      time.Duration `json:"took"`
	Log       string        `json:"log"`
	Process   turns.Process `json:"process"`
}

// Results keeps each result in a file named after the content that was checked and the check itself, so that
// a commit that only changes its name keeps its results, and a check that changes loses them.
type Results struct {
	folder string
	Alive  func(pid int, procStart string) bool
}

// Beside names its folder after the config, as the jobs are.
func Beside(config string) *Results { return &Results{folder: config + ".checks"} }

func key(tree string, check Check) string {
	// How much memory a check asks for and when it is wanted say nothing of what it finds.
	check.Memory, check.Paths = 0, nil
	content, _ := json.Marshal(check)
	return hash(tree + "\n" + string(content))
}

func hash(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:16])
}

func (r *Results) Of(tree string, check Check) (Result, bool, error) {
	return r.Get(key(tree, check))
}

// Get gives false when the check has not run on that content.
func (r *Results) Get(key string) (Result, bool, error) {
	content, err := sharedlist.ReadFile(filepath.Join(r.folder, key+".json"))
	if errors.Is(err, fs.ErrNotExist) {
		return Result{}, false, nil
	}
	if err != nil {
		return Result{}, false, fmt.Errorf("read the result of a check: %w", err)
	}
	var result Result
	if err := json.Unmarshal(content, &result); err != nil {
		// Without a result the check runs again, which writes a whole one.
		return Result{}, false, nil //nolint:nilerr
	}
	if result.State == Running && !r.Alive(result.Process.PID, result.Process.Start) {
		result.State = Cut
	}
	return result, true, nil
}

// Log gives the end of what a check wrote, where a failure is told.
func (r *Results) Log(key string) (text string, cut bool, err error) {
	file, err := os.Open(filepath.Join(r.folder, key+".log")) //nolint:gosec // named by this package
	if err != nil {
		return "", false, fmt.Errorf("read the log of a check: %w", err)
	}
	defer file.Close() //nolint:errcheck
	size, err := file.Seek(0, io.SeekEnd)
	if err == nil {
		cut = size > logShown
		_, err = file.Seek(max(0, size-logShown), io.SeekStart)
	}
	if err != nil {
		return "", false, fmt.Errorf("read the log of a check: %w", err)
	}
	// It may still be growing.
	content, err := io.ReadAll(io.LimitReader(file, logShown))
	if err != nil {
		return "", false, fmt.Errorf("read the log of a check: %w", err)
	}
	if cut {
		content = content[bytes.IndexByte(content, '\n')+1:]
	}
	return strings.ToValidUTF8(string(content), "\uFFFD"), cut, nil
}

func (r *Results) keep(tree string, check Check, result Result) error {
	content, err := json.Marshal(result)
	if err == nil {
		err = agent.ReplaceFile(r.path(tree, check, ".json"), content)
	}
	if err != nil {
		return fmt.Errorf("keep the result of %s: %w", check.Name, err)
	}
	return nil
}

func (r *Results) path(tree string, check Check, extension string) string {
	return filepath.Join(r.folder, key(tree, check)+extension)
}
