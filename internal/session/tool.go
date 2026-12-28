package session

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
)

var terminalCodes = regexp.MustCompile(`\x1b(?:\[[0-?]*[ -/]*[@-~]|\][^\x07\x1b]*(?:\x07|\x1b\\)|[@-_])`)

func terminalText(text string) string {
	text = terminalCodes.ReplaceAllString(text, "")
	return strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
}

type member struct {
	name  string
	value json.RawMessage
}

// members keeps the order the fields were written in, which a map loses.
func members(object json.RawMessage) []member {
	decoder := json.NewDecoder(bytes.NewReader(object))
	if start, err := decoder.Token(); err != nil || start != json.Delim('{') {
		return nil
	}
	var list []member
	for decoder.More() {
		name, err := decoder.Token()
		if err != nil {
			return list
		}
		var value json.RawMessage
		if decoder.Decode(&value) != nil {
			return list
		}
		text, _ := name.(string)
		list = append(list, member{name: text, value: value})
	}
	return list
}

func inputFields(input json.RawMessage, most limits) (fields []Field, cut bool) {
	left := most.input
	for _, m := range members(input) {
		value, shortened := shorten(readable(m.value), min(left, most.tool))
		cut = cut || shortened
		if value == "" && shortened {
			continue
		}
		left -= len(value)
		fields = append(fields, Field{Name: m.name, Value: value})
	}
	return fields, cut
}

// readable writes a JSON value as "name: value" lines and "- item" lists.
func readable(value json.RawMessage) string {
	var text string
	if string(value) == "null" {
		return "null"
	}
	if json.Unmarshal(value, &text) == nil {
		return text
	}
	var lines []string
	var items []json.RawMessage
	if json.Unmarshal(value, &items) == nil {
		for _, item := range items {
			lines = append(lines, "- "+indented(readable(item)))
		}
		return strings.Join(lines, "\n")
	}
	if !bytes.HasPrefix(value, []byte("{")) {
		return string(value)
	}
	for _, m := range members(value) {
		inside := readable(m.value)
		separator := " "
		if strings.Contains(inside, "\n") {
			separator = "\n  "
		}
		lines = append(lines, m.name+":"+separator+indented(inside))
	}
	return strings.Join(lines, "\n")
}

func indented(text string) string { return strings.ReplaceAll(text, "\n", "\n  ") }

// addPatch keeps the lines a file edit changed, as Claude Code worked them out.
func (m *Message) addPatch(result json.RawMessage, most limits) {
	var edited struct {
		StructuredPatch []Hunk `json:"structuredPatch"`
	}
	if json.Unmarshal(result, &edited) != nil {
		return
	}
	left := most.input
	for _, hunk := range edited.StructuredPatch {
		kept := Hunk{OldStart: hunk.OldStart, NewStart: hunk.NewStart}
		for _, line := range hunk.Lines {
			if len(line) > left {
				m.Cut = true
				break
			}
			left -= len(line)
			kept.Lines = append(kept.Lines, line)
		}
		if len(kept.Lines) > 0 {
			m.Patch = append(m.Patch, kept)
		}
		if m.Cut {
			return
		}
	}
}
