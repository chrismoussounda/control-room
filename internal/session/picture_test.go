package session

import (
	"errors"
	"testing"
)

func TestPicturesOfAMessage(t *testing.T) {
	const picture = `{"type":"image","source":{"type":"base64","media_type":"image/png","data":"cG5n"}}`
	const drawing = `{"type":"image","source":{"type":"base64","media_type":"image/svg+xml","data":"cG5n"}}`
	lister, _ := listerWith(t,
		typed("before"),
		`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":[`+drawing+`,`+picture+`]},{"type":"text","text":"see"},`+picture+`]}}`,
	)
	page := must(t)(lister.LatestMessages(Conversation{Session: "abc"}))
	result, said := page.Messages[1], page.Messages[2]
	if result.Images != 2 || said.Images != 1 {
		t.Fatalf("images: %d and %d", result.Images, said.Images)
	}

	for _, tt := range []struct {
		name, transcript, message string
		index                     int
		found                     bool
	}{
		{"of a result", page.Transcript, result.ID, 1, true},
		{"typed", page.Transcript, said.ID, 0, true},
		{"a kind that can hold scripts", page.Transcript, result.ID, 0, false},
		{"past the last", page.Transcript, said.ID, 1, false},
		{"before the first", page.Transcript, said.ID, -1, false},
		{"another transcript", "other", said.ID, 0, false},
		{"inside a line", page.Transcript, "3-0", 0, false},
		{"no message", page.Transcript, "x", 0, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := lister.Picture(Conversation{Session: "abc"}, tt.transcript, tt.message, tt.index)
			if tt.found && (err != nil || got.Type != "image/png" || string(got.Data) != "png") {
				t.Fatalf("%+v, %v", got, err)
			}
			if !tt.found && !errors.Is(err, ErrNoPicture) {
				t.Fatalf("%+v, %v", got, err)
			}
		})
	}
}
