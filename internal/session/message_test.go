package session

import (
	"encoding/json"
	"testing"
)

func TestLineMessages(t *testing.T) {
	tests := []struct {
		name, line, want string
	}{
		{"typed text", typed("hello"), `[{"id":"7-0","kind":"user","at":"0001-01-01T00:00:00Z","text":"hello"}]`},
		{"typed with a picture", `{"type":"user","message":{"content":[{"type":"text","text":"see"},{"type":"image"}]}}`,
			`[{"id":"7-0","kind":"user","at":"0001-01-01T00:00:00Z","text":"see","images":1}]`},
		{"typed while Claude works", `{"type":"attachment","attachment":{"type":"queued_command","prompt":"and this","origin":{"kind":"human"}}}`,
			`[{"id":"7-0","kind":"user","at":"0001-01-01T00:00:00Z","text":"and this"}]`},
		{"slash command", `{"type":"user","message":{"content":"<command-name>/model</command-name>\n<command-message>model</command-message>\n<command-args>opus</command-args>"}}`,
			`[{"id":"7-0","kind":"user","at":"0001-01-01T00:00:00Z","text":"/model opus"}]`},
		{"output of a slash command", typed("<local-command-stdout>ok</local-command-stdout>"), `null`},
		{"background task", `{"type":"user","origin":{"kind":"task-notification"},"message":{"content":"<task-notification><summary>Tests done</summary></task-notification>"}}`,
			`[{"id":"7-0","kind":"task","at":"0001-01-01T00:00:00Z","text":"Tests done"}]`},
		{"sent by another agent", `{"type":"attachment","attachment":{"type":"queued_command","isMeta":true,"prompt":"<agent-message from=\"a1\">\nAll done\n</agent-message>","origin":{"kind":"peer"}}}`,
			`[{"id":"7-0","kind":"peer","at":"0001-01-01T00:00:00Z","text":"All done"}]`},
		{"answer", `{"type":"assistant","timestamp":"2026-12-26T04:39:58Z","message":{"content":[{"type":"thinking"},{"type":"text","text":"done"}]}}`,
			`[{"id":"7-0","kind":"assistant","at":"2026-12-26T04:39:58Z","text":"done"}]`},
		{"tool call", `{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"go  test","timeout":5}}]}}`,
			`[{"id":"7-0","kind":"tool","at":"0001-01-01T00:00:00Z","text":"{\n  \"command\": \"go  test\",\n  \"timeout\": 5\n}","toolId":"t1","tool":"Bash","summary":"go test"}]`},
		{"question", `{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1","name":"AskUserQuestion","input":{"questions":[{"question":"Which?","options":[{"label":"A"},{"label":"B"}]}]}}]}}`,
			`[{"id":"7-0","kind":"tool","at":"0001-01-01T00:00:00Z","toolId":"t1","tool":"AskUserQuestion","questions":[{"question":"Which?","options":["A","B"]}]}]`},
		{"tool result", `{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","is_error":true,"content":"exit 1"}]}}`,
			`[{"id":"7-0","kind":"result","at":"0001-01-01T00:00:00Z","text":"exit 1","toolId":"t1","error":true}]`},
		{"tool result with a picture", `{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":[{"type":"text","text":"shot"},{"type":"image"}]}]}}`,
			`[{"id":"7-0","kind":"result","at":"0001-01-01T00:00:00Z","text":"shot","images":1,"toolId":"t1"}]`},
		{"compaction", compaction(5), `[{"id":"7-0","kind":"compaction","at":"0001-01-01T00:00:00Z"}]`},
		{"summary of a compaction", `{"type":"user","isCompactSummary":true,"message":{"content":"so far"}}`, `null`},
		{"added by Claude Code", `{"type":"user","isMeta":true,"message":{"content":"reminder"}}`, `null`},
		{"subagent", `{"type":"assistant","isSidechain":true,"message":{"content":[{"type":"text","text":"sub"}]}}`, `null`},
		{"half a line", `{"type":"user","mess`, `null`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(lineMessages([]byte(tt.line), 7))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("\n got %s\nwant %s", got, tt.want)
			}
		})
	}
}

func TestShortenKeepsWholeCharacters(t *testing.T) {
	if got, cut := shorten("aéé", 4); got != "aé" || !cut {
		t.Errorf("got %q, %t", got, cut)
	}
}
