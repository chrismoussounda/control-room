package session

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

type MessageKind string

const (
	MessageUser      MessageKind = "user"
	MessageAssistant MessageKind = "assistant"
	MessageTool      MessageKind = "tool"
	MessageResult    MessageKind = "result"
	MessageTask      MessageKind = "task"
	// MessagePeer is what another agent sent to the session.
	MessagePeer       MessageKind = "peer"
	MessageCompaction MessageKind = "compaction"
)

const (
	textLimit    = 16 << 10
	toolLimit    = 4 << 10
	summaryLimit = 300
)

type Message struct {
	ID   string      `json:"id"`
	Kind MessageKind `json:"kind"`
	At   time.Time   `json:"at"`
	Text string      `json:"text,omitempty"`
	// Cut tells that Text or the tool's input was longer.
	Cut    bool `json:"cut,omitempty"`
	Images int  `json:"images,omitempty"`
	// ToolID ties a tool call to its result.
	ToolID    string     `json:"toolId,omitempty"`
	Tool      string     `json:"tool,omitempty"`
	Summary   string     `json:"summary,omitempty"`
	Questions []Question `json:"questions,omitempty"`
	Error     bool       `json:"error,omitempty"`
}

type Question struct {
	Question string   `json:"question"`
	Options  []string `json:"options"`
}

type conversationLine struct {
	Type             string    `json:"type"`
	Subtype          string    `json:"subtype"`
	Timestamp        time.Time `json:"timestamp"`
	IsMeta           bool      `json:"isMeta"`
	IsSidechain      bool      `json:"isSidechain"`
	IsCompactSummary bool      `json:"isCompactSummary"`
	Origin           origin    `json:"origin"`
	Message          struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
	// What the user types while Claude works is kept as an attachment.
	Attachment struct {
		Type   string          `json:"type"`
		Prompt json.RawMessage `json:"prompt"`
		Origin origin          `json:"origin"`
	} `json:"attachment"`
}

type origin struct {
	Kind string `json:"kind"`
}

type contentBlock struct {
	Type      string          `json:"type"`
	Text      string          `json:"text"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Input     json.RawMessage `json:"input"`
	ToolUseID string          `json:"tool_use_id"`
	Content   json.RawMessage `json:"content"`
	IsError   bool            `json:"is_error"`
}

// lineMessages reads the conversation out of one transcript line; most lines hold none.
func lineMessages(raw []byte, offset int64) []Message {
	var line conversationLine
	if json.Unmarshal(raw, &line) != nil || line.IsMeta || line.IsSidechain || line.IsCompactSummary {
		return nil
	}
	var messages []Message
	switch {
	case line.Type == "user":
		messages = userMessages(line.Message.Content, line.Origin)
	case line.Type == "assistant":
		messages = assistantMessages(line.Message.Content)
	case line.Type == "attachment" && line.Attachment.Type == "queued_command":
		messages = userMessages(line.Attachment.Prompt, line.Attachment.Origin)
	case line.Type == "system" && line.Subtype == "compact_boundary":
		messages = []Message{{Kind: MessageCompaction}}
	}
	for i := range messages {
		messages[i].ID = fmt.Sprintf("%d-%d", offset, i)
		messages[i].At = line.Timestamp
	}
	return messages
}

func userMessages(content json.RawMessage, from origin) []Message {
	var messages []Message
	for _, block := range blocks(content) {
		if block.Type != "tool_result" {
			continue
		}
		text, images := plainText(blocks(block.Content))
		result := Message{Kind: MessageResult, ToolID: block.ToolUseID, Images: images, Error: block.IsError}
		result.Text, result.Cut = shorten(text, toolLimit)
		messages = append(messages, result)
	}
	text, images := plainText(blocks(content))
	if from.Kind == "task-notification" || strings.HasPrefix(text, "<task-notification>") {
		summary, _ := shorten(tagged(text, "summary"), summaryLimit)
		return append(messages, Message{Kind: MessageTask, Text: summary})
	}
	if from.Kind == "peer" || strings.HasPrefix(text, "<agent-message") {
		if _, inside, opened := strings.Cut(text, ">"); opened && strings.HasPrefix(text, "<agent-message") {
			text = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(inside), "</agent-message>"))
		}
		received := Message{Kind: MessagePeer}
		received.Text, received.Cut = shorten(text, toolLimit)
		return append(messages, received)
	}
	if command := tagged(text, "command-name"); command != "" {
		text = strings.TrimSpace(command + " " + tagged(text, "command-args"))
	}
	if strings.HasPrefix(text, "<local-command-") || (text == "" && images == 0) {
		return messages
	}
	typed := Message{Kind: MessageUser, Images: images}
	typed.Text, typed.Cut = shorten(text, textLimit)
	return append(messages, typed)
}

func assistantMessages(content json.RawMessage) []Message {
	var messages []Message
	for _, block := range blocks(content) {
		switch block.Type {
		case "text":
			if strings.TrimSpace(block.Text) == "" {
				continue
			}
			said := Message{Kind: MessageAssistant}
			said.Text, said.Cut = shorten(block.Text, textLimit)
			messages = append(messages, said)
		case "tool_use":
			messages = append(messages, toolCall(block))
		}
	}
	return messages
}

func toolCall(block contentBlock) Message {
	call := Message{Kind: MessageTool, ToolID: block.ID, Tool: block.Name}
	var asked struct {
		Questions []struct {
			Question string `json:"question"`
			Options  []struct {
				Label string `json:"label"`
			} `json:"options"`
		} `json:"questions"`
	}
	if block.Name == "AskUserQuestion" && json.Unmarshal(block.Input, &asked) == nil {
		for _, q := range asked.Questions {
			question := Question{Options: []string{}}
			question.Question, _ = shorten(q.Question, toolLimit)
			for _, option := range q.Options {
				label, _ := shorten(option.Label, summaryLimit)
				question.Options = append(question.Options, label)
			}
			call.Questions = append(call.Questions, question)
		}
		if len(call.Questions) > 0 {
			return call
		}
	}
	call.Summary = toolSummary(block.Input)
	var readable bytes.Buffer
	if json.Indent(&readable, block.Input, "", "  ") == nil {
		call.Text, call.Cut = shorten(readable.String(), toolLimit)
	}
	return call
}

func toolSummary(input json.RawMessage) string {
	var fields map[string]json.RawMessage
	if json.Unmarshal(input, &fields) != nil {
		return ""
	}
	for _, name := range []string{"description", "command", "file_path", "pattern", "prompt", "skill", "query", "url"} {
		var value string
		if json.Unmarshal(fields[name], &value) == nil && strings.TrimSpace(value) != "" {
			summary, _ := shorten(strings.Join(strings.Fields(value), " "), summaryLimit)
			return summary
		}
	}
	return ""
}

// blocks reads a content, which is either a list of blocks or a bare text.
func blocks(content json.RawMessage) []contentBlock {
	var text string
	if json.Unmarshal(content, &text) == nil {
		return []contentBlock{{Type: "text", Text: text}}
	}
	var list []contentBlock
	_ = json.Unmarshal(content, &list)
	return list
}

func plainText(list []contentBlock) (text string, images int) {
	var parts []string
	for _, block := range list {
		switch block.Type {
		case "text":
			parts = append(parts, block.Text)
		case "image":
			images++
		}
	}
	return strings.TrimSpace(strings.Join(parts, "\n")), images
}

func tagged(text, tag string) string {
	_, after, opened := strings.Cut(text, "<"+tag+">")
	inside, _, closed := strings.Cut(after, "</"+tag+">")
	if !opened || !closed {
		return ""
	}
	return strings.TrimSpace(inside)
}

func shorten(text string, limit int) (short string, cut bool) {
	if len(text) <= limit {
		return text, false
	}
	for limit > 0 && !utf8.RuneStart(text[limit]) {
		limit--
	}
	return text[:limit], true
}
