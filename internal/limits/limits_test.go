package limits

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var now = time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)

func window(used float64, ahead time.Duration) *Window {
	return &Window{Used: used, ResetsAt: now.Add(ahead)}
}

func signIn(t *testing.T, dir, account string) {
	t.Helper()
	content := `{"oauthAccount":{"accountUuid":"` + account + `"}}`
	if account == "" {
		content = "{}"
	}
	if err := os.WriteFile(filepath.Join(dir, ".claude.json"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func profileOf(t *testing.T, account string) string {
	t.Helper()
	dir := t.TempDir()
	signIn(t, dir, account)
	return dir
}

func TestStatusOfClaudeCode(t *testing.T) {
	status, err := ReadStatus(strings.NewReader(`{"model":{"display_name":"Opus"},"context_window":{"used_percentage":14},
		"rate_limits":{"five_hour":{"used_percentage":12,"resets_at":1798415400}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if status.Model != "Opus" || status.Context != 14 || status.Limits.SevenDay != nil {
		t.Errorf("got %+v", status)
	}
	if w := status.Limits.FiveHour; w == nil || w.Used != 12 || !w.ResetsAt.Equal(time.Unix(1798415400, 0)) {
		t.Errorf("got %+v", w)
	}
	if _, err := ReadStatus(strings.NewReader("no")); err == nil {
		t.Error("no error for an input that is not JSON")
	}
}

func TestLine(t *testing.T) {
	tests := []struct {
		status Status
		want   string
	}{
		{Status{Model: "Opus", Context: 14.4, Limits: Limits{FiveHour: window(12, time.Hour), SevenDay: window(0, time.Hour)}}, "Opus · context 14% · 5h 12% · week 0%"},
		{Status{Model: "Opus"}, "Opus"},
		{Status{}, ""},
	}
	for _, tt := range tests {
		if got := tt.status.line(); got != tt.want {
			t.Errorf("got %q, want %q", got, tt.want)
		}
	}
}

func TestStatusLineShowsWhatTheOtherSessionsLearnt(t *testing.T) {
	dir := profileOf(t, "one")
	if err := Keep(dir, Limits{FiveHour: window(30, time.Hour)}); err != nil {
		t.Fatal(err)
	}
	const input = `{"model":{"display_name":"Opus"},"context_window":{"used_percentage":null}}`
	if got, err := StatusLine(dir, strings.NewReader(input), 0, now); err != nil || got != "Opus · 5h 30%" {
		t.Errorf("got %q, %v", got, err)
	}
	if got, err := StatusLine(filepath.Join(dir, "gone"), strings.NewReader(input), 0, now); err != nil || got != "Opus" {
		t.Errorf("got %q, %v for a folder that cannot be written", got, err)
	}
}

func TestKeepHoldsTheLatestOfEveryWindow(t *testing.T) {
	dir := profileOf(t, "one")
	keep := func(l Limits) {
		t.Helper()
		if err := Keep(dir, l); err != nil {
			t.Fatal(err)
		}
	}
	keep(Limits{FiveHour: window(30, time.Hour), SevenDay: window(40, 48*time.Hour)})
	keep(Limits{FiveHour: window(20, time.Hour)})
	keep(Limits{})
	got, err := Read(dir, now)
	if err != nil {
		t.Fatal(err)
	}
	if got.FiveHour.Used != 30 || got.SevenDay.Used != 40 {
		t.Errorf("an idle session took the figures back: %+v %+v", got.FiveHour, got.SevenDay)
	}
	keep(Limits{FiveHour: window(5, 6*time.Hour)})
	if got, _ = Read(dir, now); got.FiveHour.Used != 5 {
		t.Errorf("got %+v after a new window", got.FiveHour)
	}
	if got, _ = Read(dir, now.Add(7*time.Hour)); got.FiveHour.Used != 0 || got.SevenDay.Used != 40 {
		t.Errorf("got %+v %+v once the five hours are over", got.FiveHour, got.SevenDay)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 2 {
		t.Errorf("left %v, %v", files, err)
	}
}

func TestLimitsBelongToTheAccount(t *testing.T) {
	dir := profileOf(t, "one")
	if err := Keep(dir, Limits{SevenDay: window(95, 6*24*time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if in, err := SignedIn(dir); err != nil || !in {
		t.Errorf("signed in: %v, %v", in, err)
	}
	signIn(t, dir, "")
	if in, err := SignedIn(dir); err != nil || in {
		t.Errorf("signed in: %v, %v once signed out", in, err)
	}
	if got, err := Read(dir, now); err != nil || got != (Limits{}) {
		t.Errorf("got %+v, %v once signed out", got, err)
	}
	signIn(t, dir, "two")
	if got, err := Read(dir, now); err != nil || got != (Limits{}) {
		t.Errorf("got %+v, %v under another account", got, err)
	}
	if err := Keep(dir, Limits{SevenDay: window(5, 2*24*time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if got, err := Read(dir, now); err != nil || got.SevenDay == nil || got.SevenDay.Used != 5 {
		t.Errorf("got %+v, %v after the first figures of the new account", got, err)
	}
}

func TestAProfileWithoutAnAccountCanHaveAnotherWayIn(t *testing.T) {
	for settings, want := range map[string]bool{
		`{"model":"opus","env":{"DEBUG":"1"}}`:    false,
		`{"apiKeyHelper":"get-key"}`:              true,
		`{"env":{"ANTHROPIC_API_KEY":"made-up"}}`: true,
	} {
		dir := profileOf(t, "")
		if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(settings), 0o600); err != nil {
			t.Fatal(err)
		}
		if in, err := SignedIn(dir); err != nil || in != want {
			t.Errorf("%s: signed in %v, %v, want %v", settings, in, err, want)
		}
	}
}

func TestAnOpenSessionDoesNotBringTheFormerAccountBack(t *testing.T) {
	dir := profileOf(t, "one")
	keep := func(l Limits) {
		t.Helper()
		if err := Keep(dir, l); err != nil {
			t.Fatal(err)
		}
	}
	former := window(95, 6*24*time.Hour)
	keep(Limits{SevenDay: former})
	signIn(t, dir, "two")
	keep(Limits{SevenDay: former})
	if got, err := Read(dir, now); err != nil || got != (Limits{}) {
		t.Errorf("got %+v, %v from a session of the former account", got.SevenDay, err)
	}
	keep(Limits{SevenDay: window(5, 2*24*time.Hour)})
	keep(Limits{SevenDay: window(90, 6*24*time.Hour)})
	if got, err := Read(dir, now); err != nil || got.SevenDay == nil || got.SevenDay.Used != 5 {
		t.Errorf("got %+v, %v", got.SevenDay, err)
	}
}

func TestAnotherPlanGoesOnWithTheSameWindows(t *testing.T) {
	dir := t.TempDir()
	plan := func(name string) {
		t.Helper()
		content := `{"oauthAccount":{"accountUuid":"one","organizationType":"` + name + `"}}`
		if err := os.WriteFile(filepath.Join(dir, ".claude.json"), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	plan("claude_pro")
	for _, step := range []struct {
		plan       string
		told, want float64
	}{{"claude_pro", 95, 95}, {"claude_max", 19, 19}, {"claude_max", 95, 19}} {
		plan(step.plan)
		if err := Keep(dir, Limits{SevenDay: window(step.told, 24*time.Hour)}); err != nil {
			t.Fatal(err)
		}
		if got, err := Read(dir, now); err != nil || got.SevenDay == nil || got.SevenDay.Used != step.want {
			t.Errorf("%+v: got %+v, %v", step, got.SevenDay, err)
		}
	}
}

func TestTheDefaultProfileKeepsItsAccountNextToItsFolder(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".claude")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	signIn(t, dir, "")
	if err := os.WriteFile(dir+".json", []byte(`{"oauthAccount":{"accountUuid":"one"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Keep(dir, Limits{FiveHour: window(30, time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if got, err := Read(dir, now); err != nil || got.FiveHour == nil {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestAProfileNeverSeenOrBrokenHasNoLimits(t *testing.T) {
	dir := profileOf(t, "one")
	if got, err := Read(dir, now); err != nil || got != (Limits{}) {
		t.Errorf("got %+v, %v", got, err)
	}
	if err := os.WriteFile(filepath.Join(dir, fileName), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := Read(dir, now); err != nil || got != (Limits{}) {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestBest(t *testing.T) {
	const day = 24 * time.Hour
	profile := func(name string, five, seven float64, ahead time.Duration, working int) Candidate {
		return Candidate{Profile: name, Limits: Limits{FiveHour: window(five, time.Hour), SevenDay: window(seven, ahead)}, Working: working}
	}
	tests := []struct {
		name       string
		candidates []Candidate
		want       string
	}{
		{"most room", []Candidate{profile("a", 60, 10, 6*day, 0), profile("b", 20, 10, 6*day, 0)}, "b"},
		{"the week counts too", []Candidate{profile("a", 0, 90, 6*day, 0), profile("b", 50, 20, 6*day, 0)}, "b"},
		{"a week that ends soon is there to be spent", []Candidate{profile("a", 10, 60, day, 0), profile("b", 10, 40, 6*day, 0)}, "a"},
		{"sessions at work will spend", []Candidate{profile("a", 10, 10, 6*day, 3), profile("b", 25, 10, 6*day, 0)}, "b"},
		{"the least busy of equals", []Candidate{profile("a", 0, 50, 7*day, 2), profile("b", 0, 50, 7*day, 0)}, "b"},
		{"unknown is not chosen", []Candidate{{Profile: "a"}, profile("b", 80, 10, 6*day, 0)}, "b"},
		{"all nearly spent", []Candidate{profile("a", 95, 10, 6*day, 0), profile("b", 10, 99, 6*day, 0)}, ""},
		{"a week nearly spent stays so on its last hours", []Candidate{profile("a", 0, 95, time.Hour, 0), profile("b", 50, 10, 6*day, 0)}, "b"},
		{"many sessions at work still leave a choice", []Candidate{profile("a", 45, 10, 6*day, 6), profile("b", 45, 10, 6*day, 5)}, "b"},
		{"nothing known", []Candidate{{Profile: "a"}}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Best(tt.candidates, now); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
