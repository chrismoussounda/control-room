package session

import (
	"encoding/json"
	"strings"
	"testing"
)

const fromUser = `<cross-session-message from="regie:user/M1" from-name="Régie">` + "\ngo\non" + RegieNote + "\n</cross-session-message>"

func quoted(text string) string {
	data, _ := json.Marshal(text)
	return string(data)
}

func TestLineMessages(t *testing.T) {
	tests := []struct {
		name, line, want string
	}{
		{"typed text", typed("hello"), `[{"id":"7-0","kind":"user","at":"0001-01-01T00:00:00Z","text":"hello","opensTurn":true}]`},
		{"typed with a picture", `{"type":"user","message":{"content":[{"type":"text","text":"see"},{"type":"image"}]}}`,
			`[{"id":"7-0","kind":"user","at":"0001-01-01T00:00:00Z","text":"see","images":1,"opensTurn":true}]`},
		{"typed while Claude works", `{"type":"attachment","attachment":{"type":"queued_command","prompt":"and this","origin":{"kind":"human"}}}`,
			`[{"id":"7-0","kind":"user","at":"0001-01-01T00:00:00Z","text":"and this"}]`},
		{"slash command", `{"type":"user","message":{"content":"<command-name>/model</command-name>\n<command-message>model</command-message>\n<command-args>opus</command-args>"}}`,
			`[{"id":"7-0","kind":"user","at":"0001-01-01T00:00:00Z","text":"/model opus"}]`},
		{"slash command that starts work", `{"type":"user","turnPosition":{"index":1},"message":{"content":"<command-message>review</command-message>\n<command-name>/review</command-name>"}}`,
			`[{"id":"7-0","kind":"user","at":"0001-01-01T00:00:00Z","text":"/review","opensTurn":true}]`},
		{"hidden prompt that starts work", `{"type":"user","isMeta":true,"turnPosition":{"index":1},"message":{"content":"go on"}}`,
			`[{"id":"7-0","kind":"prompt","at":"0001-01-01T00:00:00Z","opensTurn":true}]`},
		{"message of another session that starts work", `{"type":"user","isMeta":true,"turnPosition":{"index":1},"origin":{"kind":"peer"},"message":{"content":"hello"}}`,
			`[{"id":"7-0","kind":"peer","at":"0001-01-01T00:00:00Z","text":"hello","opensTurn":true}]`},
		{"output of a slash command", typed("<local-command-stdout>ok</local-command-stdout>"), `null`},
		{"background task", `{"type":"user","origin":{"kind":"task-notification"},"message":{"content":"<task-notification><summary>Tests done</summary></task-notification>"}}`,
			`[{"id":"7-0","kind":"task","at":"0001-01-01T00:00:00Z","text":"Tests done","opensTurn":true}]`},
		{"sent by another agent", `{"type":"attachment","attachment":{"type":"queued_command","isMeta":true,"prompt":"<agent-message from=\"a1\">\nAll done\n</agent-message>","origin":{"kind":"peer"}}}`,
			`[{"id":"7-0","kind":"peer","at":"0001-01-01T00:00:00Z","text":"All done"}]`},
		{"written in Régie", `{"type":"user","isMeta":true,"turnPosition":{"index":1},"origin":{"kind":"peer"},"message":{"content":` +
			quoted("Another Claude session sent a message:\n"+fromUser+"\n\nThis came from another Claude session, not typed by your user.") + `}}`,
			`[{"id":"7-0","kind":"user","at":"0001-01-01T00:00:00Z","text":"go\non","opensTurn":true}]`},
		{"written in Régie while Claude works", `{"type":"attachment","attachment":{"type":"queued_command","isMeta":true,"prompt":` + quoted(fromUser) + `,"origin":{"kind":"peer"}}}`,
			`[{"id":"7-0","kind":"user","at":"0001-01-01T00:00:00Z","text":"go\non"}]`},
		{"answer", `{"type":"assistant","timestamp":"2026-12-26T04:39:58Z","message":{"id":"r1","content":[{"type":"thinking"},{"type":"text","text":"done"}],"usage":{"output_tokens":9}}}`,
			`[{"id":"7-0","kind":"thinking","at":"2026-12-26T04:39:58Z","response":"r1","tokens":9},{"id":"7-1","kind":"assistant","at":"2026-12-26T04:39:58Z","text":"done","response":"r1","tokens":9}]`},
		{"tool call", `{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"go  test","timeout":5}}]}}`,
			`[{"id":"7-0","kind":"tool","at":"0001-01-01T00:00:00Z","toolId":"t1","tool":"Bash","summary":"go test","input":[{"name":"command","value":"go  test"},{"name":"timeout","value":"5"}]}]`},
		{"tool call with nested fields", `{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1","name":"X","input":{"b":[{"n":1,"o":{"k":"v","l":null}},"two\nlines"],"a":true}}]}}`,
			`[{"id":"7-0","kind":"tool","at":"0001-01-01T00:00:00Z","toolId":"t1","tool":"X","input":[{"name":"b","value":"- n: 1\n  o:\n    k: v\n    l: null\n- two\n  lines"},{"name":"a","value":"true"}]}]`},
		{"checklist", `{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1","name":"TodoWrite","input":{"todos":[{"content":"Test","status":"pending","activeForm":"Testing"}]}}]}}`,
			`[{"id":"7-0","kind":"tool","at":"0001-01-01T00:00:00Z","toolId":"t1","tool":"TodoWrite","todos":[{"content":"Test","status":"pending"}]}]`},
		{"file edit", `{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"ok"}]},"toolUseResult":{"originalFile":"a","structuredPatch":[{"oldStart":3,"oldLines":1,"newStart":3,"newLines":1,"lines":["-a","+b"]}]}}`,
			`[{"id":"7-0","kind":"result","at":"0001-01-01T00:00:00Z","text":"ok","toolId":"t1","patch":[{"oldStart":3,"newStart":3,"lines":["-a","+b"]}]}]`},
		{"colours of a terminal", `{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"\u001b[32mok\u001b[0m\r\n\u001b]0;title\u0007end"}]},"toolUseResult":"text"}`,
			`[{"id":"7-0","kind":"result","at":"0001-01-01T00:00:00Z","text":"ok\nend","toolId":"t1"}]`},
		{"end of a turn", `{"type":"system","subtype":"turn_duration","durationMs":571000}`,
			`[{"id":"7-0","kind":"turnEnd","at":"0001-01-01T00:00:00Z","durationMs":571000}]`},
		{"interrupted", `{"type":"user","message":{"content":[{"type":"text","text":"[Request interrupted by user for tool use]"}]}}`,
			`[{"id":"7-0","kind":"interrupted","at":"0001-01-01T00:00:00Z"}]`},
		{"long paste", typed("Read:\n<pasted_content id=\"43a4\">\none\ntwo\n</pasted_content id=\"43a4\">\nthanks"),
			`[{"id":"7-0","kind":"user","at":"0001-01-01T00:00:00Z","text":"Read:\none\ntwo\nthanks","opensTurn":true}]`},
		{"command typed after !", typed("<bash-input> git status</bash-input>"), `[{"id":"7-0","kind":"user","at":"0001-01-01T00:00:00Z","text":"! git status"}]`},
		{"output of a command typed after !", typed("<bash-stdout>clean</bash-stdout><bash-stderr>warned</bash-stderr>"), `[{"id":"7-0","kind":"output","at":"0001-01-01T00:00:00Z","text":"clean\nwarned"}]`},
		{"question", `{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1","name":"AskUserQuestion","input":{"questions":[{"question":"Which?","options":[{"label":"A"},{"label":"B"}]}]}}]}}`,
			`[{"id":"7-0","kind":"tool","at":"0001-01-01T00:00:00Z","toolId":"t1","tool":"AskUserQuestion","questions":[{"question":"Which?","options":["A","B"]}]}]`},
		{"question with several choices", `{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1","name":"AskUserQuestion","input":{"questions":[{"question":"Which?","multiSelect":true,"options":[{"label":"A"}]}]}}]}}`,
			`[{"id":"7-0","kind":"tool","at":"0001-01-01T00:00:00Z","toolId":"t1","tool":"AskUserQuestion","questions":[{"question":"Which?","options":["A"],"multiSelect":true}]}]`},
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
			got, err := json.Marshal(lineMessages([]byte(tt.line), 7, false))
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

func TestLongInputsAreCut(t *testing.T) {
	long := strings.Repeat("x", toolLimit+1)
	input, err := json.Marshal(map[string]string{"a": long, "b": long, "c": long})
	if err != nil {
		t.Fatal(err)
	}
	fields, cut := inputFields(input, inPage)
	if !cut || len(fields) != 2 || len(fields[0].Value) != toolLimit {
		t.Errorf("got %d fields, cut %t", len(fields), cut)
	}

	var result Message
	patch, err := json.Marshal(map[string][]Hunk{"structuredPatch": {{Lines: []string{"+" + long, "+" + long, "+short"}}}})
	if err != nil {
		t.Fatal(err)
	}
	result.addPatch(patch, inPage)
	if !result.Cut || len(result.Patch) != 1 || len(result.Patch[0].Lines) != 1 {
		t.Errorf("got %d hunks, cut %t", len(result.Patch), result.Cut)
	}
}

func TestAnswersIn(t *testing.T) {
	for result, want := range map[string]string{
		`{"questions":[{"question":"Which?"}],"answers":{"Which?":"Blue"}}`: "Blue",
		`{"questions":[],"answers":{"Which?":"Blue"}}`:                      "",
		`{"answers":["Blue"]}`: "",
		`"text"`:               "",
	} {
		if got := answersIn(json.RawMessage(result))["Which?"]; got != want {
			t.Errorf("%s: %q", result, got)
		}
	}
}
