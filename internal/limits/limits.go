package limits

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	fileName   = "regie-limits.json"
	inputLimit = 1 << 20
)

// waysIn are the variables that let Claude Code work without an account: https://code.claude.com/docs/en/authentication
var waysIn = []string{
	"ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "CLAUDE_CODE_OAUTH_TOKEN",
	"CLAUDE_CODE_USE_BEDROCK", "CLAUDE_CODE_USE_VERTEX", "CLAUDE_CODE_USE_FOUNDRY",
}

// Used is a percentage, back to zero at ResetsAt.
type Window struct {
	Used     float64   `json:"used"`
	ResetsAt time.Time `json:"resetsAt"`
}

type Limits struct {
	FiveHour *Window `json:"fiveHour,omitempty"`
	SevenDay *Window `json:"sevenDay,omitempty"`
}

// Limits belong to an account, and a profile can be signed in to another.
type kept struct {
	Account string `json:"account"`
	Limits
	// A session opened under the account before goes on telling its figures.
	Left *kept `json:"left,omitempty"`
}

func (k kept) of(account string) kept {
	if k.Account == account {
		return k
	}
	next := kept{Account: account}
	if k.Account != "" {
		k.Left = nil
		next.Left = &k
	}
	return next
}

func (k kept) fresh(learnt, left *Window) *Window {
	if learnt == nil || left == nil || !learnt.ResetsAt.Equal(left.ResetsAt) {
		return learnt
	}
	// The same account under another plan goes on with the same windows, at other percentages.
	if sameUser(k.Account, k.Left.Account) && learnt.Used != left.Used {
		return learnt
	}
	return nil
}

func sameUser(a, b string) bool {
	a, _, _ = strings.Cut(a, "/")
	b, _, _ = strings.Cut(b, "/")
	return a == b
}

type Status struct {
	Model   string
	Context float64
	Limits  Limits
	Session string
	Use     SessionUse
}

// ReadStatus reads the input of a status line: https://code.claude.com/docs/en/statusline
func ReadStatus(input io.Reader) (Status, error) {
	type window struct {
		Used     float64 `json:"used_percentage"`
		ResetsAt int64   `json:"resets_at"`
	}
	var given struct {
		Session string `json:"session_id"`
		Model   struct {
			Name string `json:"display_name"`
		} `json:"model"`
		Context struct {
			Used   float64 `json:"used_percentage"`
			Tokens int     `json:"total_input_tokens"`
			Window int     `json:"context_window_size"`
		} `json:"context_window"`
		Effort struct {
			Level string `json:"level"`
		} `json:"effort"`
		Cache struct {
			ExpiresAt int64 `json:"expires_at"`
		} `json:"prompt_cache"`
		Limits struct {
			FiveHour *window `json:"five_hour"`
			SevenDay *window `json:"seven_day"`
		} `json:"rate_limits"`
	}
	if err := json.NewDecoder(io.LimitReader(input, inputLimit)).Decode(&given); err != nil {
		return Status{}, fmt.Errorf("read the status: %w", err)
	}
	read := func(w *window) *Window {
		if w == nil || w.ResetsAt == 0 {
			return nil
		}
		return &Window{Used: w.Used, ResetsAt: time.Unix(w.ResetsAt, 0).UTC()}
	}
	use := SessionUse{Model: given.Model.Name, Effort: given.Effort.Level, Tokens: given.Context.Tokens, Window: given.Context.Window}
	if given.Cache.ExpiresAt > 0 {
		until := time.Unix(given.Cache.ExpiresAt, 0).UTC()
		use.CacheUntil = &until
	}
	return Status{
		Model:   given.Model.Name,
		Context: given.Context.Used,
		Limits:  Limits{FiveHour: read(given.Limits.FiveHour), SevenDay: read(given.Limits.SevenDay)},
		Session: given.Session,
		Use:     use,
	}, nil
}

// Claude Code blanks the line of a command that fails, so limits that cannot be kept are not a failure.
func StatusLine(profileDir string, input io.Reader, handoffAt int, now time.Time) (string, error) {
	status, err := ReadStatus(input)
	if err != nil {
		return "", err
	}
	_ = Keep(profileDir, status.Limits)
	status.Use.HandoffAt = handoffAt
	_ = KeepUse(profileDir, status.Session, status.Use, now)
	if held, err := Read(profileDir, now); err == nil && held != (Limits{}) {
		status.Limits = held
	}
	return status.line(), nil
}

func (s Status) line() string {
	var parts []string
	if s.Model != "" {
		parts = append(parts, s.Model)
	}
	for _, share := range []struct {
		name string
		used float64
		seen bool
	}{
		{"context", s.Context, s.Context > 0},
		{"5h", used(s.Limits.FiveHour), s.Limits.FiveHour != nil},
		{"week", used(s.Limits.SevenDay), s.Limits.SevenDay != nil},
	} {
		if share.seen {
			parts = append(parts, fmt.Sprintf("%s %.0f%%", share.name, share.used))
		}
	}
	return strings.Join(parts, " · ")
}

func used(w *Window) float64 {
	if w == nil {
		return 0
	}
	return w.Used
}

func Keep(profileDir string, learnt Limits) error {
	account, err := accountOf(profileDir)
	if err != nil || account == "" {
		return err
	}
	found, err := load(profileDir)
	if err != nil {
		return err
	}
	held := found.of(account)
	if held.Left != nil {
		learnt.FiveHour = held.fresh(learnt.FiveHour, held.Left.FiveHour)
		learnt.SevenDay = held.fresh(learnt.SevenDay, held.Left.SevenDay)
	}
	merged := Limits{FiveHour: newer(held.FiveHour, learnt.FiveHour), SevenDay: newer(held.SevenDay, learnt.SevenDay)}
	if same(merged.FiveHour, held.FiveHour) && same(merged.SevenDay, held.SevenDay) {
		return nil
	}
	content, err := json.Marshal(kept{Account: account, Limits: merged, Left: held.Left})
	if err != nil {
		return fmt.Errorf("write the limits: %w", err)
	}
	if err := replace(filepath.Join(profileDir, fileName), content); err != nil {
		return fmt.Errorf("write the limits: %w", err)
	}
	return nil
}

// Several sessions write at once, and the agent reads meanwhile: the file is replaced whole.
func replace(path string, content []byte) error {
	file, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name()) //nolint:errcheck
	_, err = file.Write(content)
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

func Read(profileDir string, now time.Time) (Limits, error) {
	account, err := accountOf(profileDir)
	if err != nil || account == "" {
		return Limits{}, err
	}
	found, err := load(profileDir)
	if err != nil {
		return Limits{}, err
	}
	held := found.of(account).Limits
	for _, window := range []*Window{held.FiveHour, held.SevenDay} {
		if window != nil && !window.ResetsAt.After(now) {
			window.Used = 0
		}
	}
	return held, nil
}

// SignedIn also holds for a profile without an account that has another way in, such as an API key.
func SignedIn(profileDir string) (bool, error) {
	account, err := accountOf(profileDir)
	if err != nil || account != "" {
		return account != "", err
	}
	content, err := os.ReadFile(filepath.Join(profileDir, "settings.json")) //nolint:gosec // a fixed name under a profile's own folder
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read the settings: %w", err)
	}
	var settings struct {
		KeyHelper string            `json:"apiKeyHelper"`
		Env       map[string]string `json:"env"`
	}
	if err := json.Unmarshal(content, &settings); err != nil {
		return false, fmt.Errorf("read the settings: %w", err)
	}
	return settings.KeyHelper != "" || slices.ContainsFunc(waysIn, func(name string) bool { return settings.Env[name] != "" }), nil
}

func accountOf(profileDir string) (string, error) {
	inside, beside := filepath.Join(profileDir, ".claude.json"), profileDir+".json"
	paths := []string{inside}
	if filepath.Base(profileDir) == ".claude" {
		// The default profile keeps this file next to its folder, unless it is named in CLAUDE_CONFIG_DIR.
		paths = []string{beside, inside}
	}
	var content []byte
	err := os.ErrNotExist
	for _, path := range paths {
		if content, err = os.ReadFile(path); !errors.Is(err, os.ErrNotExist) { //nolint:gosec // fixed names by a profile's own folder
			break
		}
	}
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read the account: %w", err)
	}
	var settings struct {
		Account *struct {
			ID           string `json:"accountUuid"`
			Organization string `json:"organizationUuid"`
			Plan         string `json:"organizationType"`
			Tier         string `json:"organizationRateLimitTier"`
			OwnTier      string `json:"userRateLimitTier"`
		} `json:"oauthAccount"`
	}
	if err := json.Unmarshal(content, &settings); err != nil {
		return "", fmt.Errorf("read the account: %w", err)
	}
	a := settings.Account
	if a == nil || a.ID == "" {
		return "", nil
	}
	return strings.Join([]string{a.ID, a.Organization, a.Plan, a.Tier, a.OwnTier}, "/"), nil
}

func load(profileDir string) (kept, error) {
	content, err := os.ReadFile(filepath.Join(profileDir, fileName)) //nolint:gosec // a fixed name under a profile's own folder
	if errors.Is(err, os.ErrNotExist) {
		return kept{}, nil
	}
	if err != nil {
		return kept{}, fmt.Errorf("read the limits: %w", err)
	}
	var held kept
	if json.Unmarshal(content, &held) != nil {
		return kept{}, nil
	}
	return held, nil
}

// An idle session goes on telling what it saw last, so within one window the highest use is the latest.
func newer(held, learnt *Window) *Window {
	switch {
	case learnt == nil:
		return held
	case held == nil || learnt.ResetsAt.After(held.ResetsAt):
		return learnt
	case learnt.ResetsAt.Equal(held.ResetsAt) && learnt.Used > held.Used:
		return learnt
	}
	return held
}

func same(a, b *Window) bool {
	return a == b || a != nil && b != nil && a.Used == b.Used && a.ResetsAt.Equal(b.ResetsAt)
}
