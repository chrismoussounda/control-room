package session

import (
	"errors"
	"strings"
	"testing"
)

func TestWholeMessage(t *testing.T) {
	long := strings.Repeat("x", textLimit+1)
	endless := strings.Repeat("y", wholeLimit+1)
	lister, _ := listerWith(t,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1","name":"Write","input":{"content":"`+long+`"}}]}}`,
		`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"`+long+`"}]},"toolUseResult":{"structuredPatch":[{"oldStart":1,"newStart":1,"lines":["+`+long+`","+end"]}]}}`,
		typed(long),
		typed(endless),
	)
	page := must(t)(lister.LatestMessages(Conversation{Session: "abc"}))
	if len(page.Messages) != 4 {
		t.Fatalf("%d messages", len(page.Messages))
	}
	var got []Message
	for _, short := range page.Messages {
		if !short.Cut || short.Whole {
			t.Fatalf("%s in its page: cut %t, whole %t", short.ID, short.Cut, short.Whole)
		}
		message, err := lister.WholeMessage(Conversation{Session: "abc"}, page.Transcript, short.ID)
		if err != nil {
			t.Fatal(err)
		}
		if message.ID != short.ID || !message.Whole {
			t.Fatalf("asked for %s, got %s, whole %t", short.ID, message.ID, message.Whole)
		}
		got = append(got, message)
	}
	call, result, said, tooLong := got[0], got[1], got[2], got[3]
	if call.Cut || call.Input[0].Value != long {
		t.Error("the call is not whole")
	}
	if result.Cut || result.Text != long || len(result.Patch[0].Lines) != 2 {
		t.Error("the result is not whole")
	}
	if said.Cut || said.Text != long {
		t.Error("the typed text is not whole")
	}
	if !tooLong.Cut || len(tooLong.Text) != wholeLimit {
		t.Errorf("endless text: cut %t, %d bytes", tooLong.Cut, len(tooLong.Text))
	}

	for _, at := range [][2]string{{"other", said.ID}, {page.Transcript, "3-0"}, {page.Transcript, "x"}, {page.Transcript, "0-9"}} {
		if _, err := lister.WholeMessage(Conversation{Session: "abc"}, at[0], at[1]); !errors.Is(err, ErrNoMessage) {
			t.Errorf("%v: %v", at, err)
		}
	}
}
