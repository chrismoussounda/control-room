package session

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func listerWith(t *testing.T, lines ...string) (Lister, string) {
	t.Helper()
	home := t.TempDir()
	profileDir := filepath.Join(home, ".claude-1")
	if err := os.MkdirAll(filepath.Join(profileDir, "sessions"), 0o750); err != nil {
		t.Fatal(err)
	}
	return Lister{Home: home}, writeTranscript(t, profileDir, "C--work-shop", "abc", lines...)
}

func appendTo(t *testing.T, path, text string) {
	t.Helper()
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close() //nolint:errcheck
	if _, err := file.WriteString(text); err != nil {
		t.Fatal(err)
	}
}

func typed(text string) string {
	return fmt.Sprintf(`{"type":"user","origin":{"kind":"human"},"message":{"content":%q}}`, text)
}

func texts(page Page) string {
	all := make([]string, 0, len(page.Messages))
	for _, m := range page.Messages {
		all = append(all, m.Text)
	}
	return strings.Join(all, ",")
}

func numbered(from, to int) []string {
	var lines []string
	for i := from; i <= to; i++ {
		lines = append(lines, typed(fmt.Sprintf("m%d", i)), `{"type":"mode"}`)
	}
	return lines
}

func must(t *testing.T) func(Page, error) Page {
	return func(page Page, err error) Page {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return page
	}
}

func TestTranscriptIsReadBackwardsPageByPage(t *testing.T) {
	lister, _ := listerWith(t, numbered(1, 150)...)
	page := must(t)(lister.LatestMessages(Conversation{Session: "abc"}))
	if got := page.Messages[len(page.Messages)-1].Text; got != "m150" {
		t.Fatalf("newest message %q, want m150", got)
	}
	seen := page.Messages
	for page.From > 0 {
		to := page.From
		page = must(t)(lister.MessagesBefore(Conversation{Session: "abc"}, Position{page.Transcript, page.From}))
		if page.To != to || page.Reset {
			t.Fatalf("page %+v does not end where the next one begins (%d)", page, to)
		}
		seen = append(page.Messages, seen...)
	}
	ids := map[string]bool{}
	for i, m := range seen {
		if want := fmt.Sprintf("m%d", i+1); m.Text != want {
			t.Fatalf("message %d is %q, want %q", i, m.Text, want)
		}
		ids[m.ID] = true
	}
	if len(seen) != 150 || len(ids) != 150 {
		t.Errorf("%d messages with %d ids, want 150", len(seen), len(ids))
	}
}

func TestOnlyNewMessagesAreReadAfterAPosition(t *testing.T) {
	lister, path := listerWith(t, typed("one"))
	page := must(t)(lister.LatestMessages(Conversation{Session: "abc"}))

	appendTo(t, path, typed("two")+"\n"+typed("half")[:20])
	page = must(t)(lister.MessagesAfter(Conversation{Session: "abc"}, Position{page.Transcript, page.To}))
	if got := texts(page); got != "two" {
		t.Fatalf("got %q, want only the whole new line", got)
	}
	appendTo(t, path, typed("half")[20:]+"\n")
	page = must(t)(lister.MessagesAfter(Conversation{Session: "abc"}, Position{page.Transcript, page.To}))
	if got := texts(page); got != "half" {
		t.Fatalf("got %q, want the line once it is whole", got)
	}
	page = must(t)(lister.MessagesAfter(Conversation{Session: "abc"}, Position{page.Transcript, page.To}))
	if len(page.Messages) != 0 || page.Reset {
		t.Errorf("got %+v, want nothing new", page)
	}
}

func TestManyNewMessagesComeInSeveralPages(t *testing.T) {
	lister, path := listerWith(t, typed("m0"))
	page := must(t)(lister.LatestMessages(Conversation{Session: "abc"}))
	appendTo(t, path, strings.Join(numbered(1, 100), "\n")+"\n")
	count := 0
	for {
		page = must(t)(lister.MessagesAfter(Conversation{Session: "abc"}, Position{page.Transcript, page.To}))
		if len(page.Messages) == 0 {
			break
		}
		count += len(page.Messages)
	}
	if count != 100 {
		t.Errorf("got %d messages, want 100", count)
	}
}

func TestAPositionThatIsGoneGivesTheNewestPage(t *testing.T) {
	lister, _ := listerWith(t, typed("one"), typed("two"))
	page := must(t)(lister.LatestMessages(Conversation{Session: "abc"}))
	for name, at := range map[string]Position{
		"another file":     {"other", page.To},
		"past the end":     {page.Transcript, page.To + 10},
		"in the middle":    {page.Transcript, page.To - 5},
		"before the start": {page.Transcript, -1},
	} {
		for _, read := range []func(Conversation, Position) (Page, error){lister.MessagesAfter, lister.MessagesBefore} {
			got := must(t)(read(Conversation{Session: "abc"}, at))
			if !got.Reset || texts(got) != "one,two" {
				t.Errorf("%s: got %+v, want the newest page", name, got)
			}
		}
	}
}

func TestAPageStaysUnderTheRelayLimit(t *testing.T) {
	var lines []string
	for range 80 {
		lines = append(lines, typed(strings.Repeat("<", 40<<10)))
	}
	lister, _ := listerWith(t, lines...)
	page := must(t)(lister.LatestMessages(Conversation{Session: "abc"}))
	if size := jsonSize(page.Messages); size > 900<<10 || page.From == 0 {
		t.Errorf("a page of %d bytes from %d", size, page.From)
	}
	if !page.Messages[0].Cut {
		t.Error("a long text is not marked as cut")
	}
}

func TestLinesLongerThanAChunk(t *testing.T) {
	lister, _ := listerWith(t, typed("one"), megabyteLine(), typed("two"), megabyteLine())
	if got := texts(must(t)(lister.LatestMessages(Conversation{Session: "abc"}))); got != "one,two" {
		t.Errorf("got %q", got)
	}
}

func TestTranscriptOfTheProfileThatWroteLast(t *testing.T) {
	lister, path := listerWith(t, typed("old"))
	past := time.Now().Add(-time.Hour)
	if err := os.Chtimes(path, past, past); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(lister.Home, ".claude-2")
	if err := os.MkdirAll(filepath.Join(other, "sessions"), 0o750); err != nil {
		t.Fatal(err)
	}
	writeTranscript(t, other, "C--work-shop", "abc", typed("new"))
	if got := texts(must(t)(lister.LatestMessages(Conversation{Session: "abc"}))); got != "new" {
		t.Errorf("got %q, want new", got)
	}
}

func TestEmptyAndMissingTranscripts(t *testing.T) {
	lister, path := listerWith(t)
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if page := must(t)(lister.LatestMessages(Conversation{Session: "abc"})); len(page.Messages) != 0 || page.To != 0 {
		t.Errorf("got %+v, want an empty page", page)
	}
	for _, id := range []string{"missing", "", "../abc", `..\abc`} {
		if _, err := lister.LatestMessages(Conversation{Session: id}); !errors.Is(err, ErrNoTranscript) {
			t.Errorf("id %q: %v, want ErrNoTranscript", id, err)
		}
	}
}

func TestAPageTellsTheTurnItCuts(t *testing.T) {
	said := func(second int, response string, tokens int) string {
		return fmt.Sprintf(`{"type":"assistant","timestamp":"2026-12-26T10:00:%02dZ","message":{"id":%q,"content":[{"type":"text","text":"x"}],"usage":{"output_tokens":%d}}}`, second, response, tokens)
	}
	lines := []string{
		said(1, "before", 1000),
		`{"type":"system","subtype":"turn_duration","durationMs":1}`,
		`{"type":"user","timestamp":"2026-12-26T10:00:05Z","message":{"content":"go"}}`,
		said(6, "r1", 10), said(7, "r1", 10), said(8, "r2", 5),
	}
	for i := range pageMessages {
		lines = append(lines, said(9, fmt.Sprintf("page%d", i), 1))
	}
	lister, _ := listerWith(t, lines...)
	page := must(t)(lister.LatestMessages(Conversation{Session: "abc"}))
	if page.Turn == nil {
		t.Fatal("no turn")
	}
	want := Turn{StartedAt: time.Date(2026, 12, 26, 10, 0, 5, 0, time.UTC), Tokens: 15, Response: "r2"}
	if *page.Turn != want {
		t.Errorf("got %+v, want %+v", *page.Turn, want)
	}

	lister, _ = listerWith(t, lines[2:4]...)
	if page := must(t)(lister.LatestMessages(Conversation{Session: "abc"})); page.Turn != nil {
		t.Errorf("got %+v for a page that starts with the file", *page.Turn)
	}
}
