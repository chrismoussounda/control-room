package session

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

type MessageKind string

const (
	MessageUser        MessageKind = "user"
	MessageAssistant   MessageKind = "assistant"
	MessageTool        MessageKind = "tool"
	MessageResult      MessageKind = "result"
	MessageTask        MessageKind = "task"
	MessagePeer        MessageKind = "peer"
	MessageCompaction  MessageKind = "compaction"
	MessageThinking    MessageKind = "thinking"
	MessageOutput      MessageKind = "output"
	MessageTurnEnd     MessageKind = "turnEnd"
	MessageInterrupted MessageKind = "interrupted"
	MessagePrompt      MessageKind = "prompt"
)

const (
	textLimit    = 16 << 10
	toolLimit    = 4 << 10
	inputLimit   = 8 << 10
	wholeLimit   = 512 << 10
	summaryLimit = 300
)

type limits struct{ text, tool, input int }

var (
	inPage = limits{text: textLimit, tool: toolLimit, input: inputLimit}
	whole  = limits{text: wholeLimit, tool: wholeLimit, input: wholeLimit}
)

type Message struct {
	ID        string      `json:"id"`
	Kind      MessageKind `json:"kind"`
	At        time.Time   `json:"at"`
	Text      string      `json:"text,omitempty"`
	Cut       bool        `json:"cut,omitempty"`
	Whole     bool        `json:"whole,omitempty"`
	Images    int         `json:"images,omitempty"`
	ToolID    string      `json:"toolId,omitempty"`
	Tool      string      `json:"tool,omitempty"`
	Summary   string      `json:"summary,omitempty"`
	Questions []Question  `json:"questions,omitempty"`
	// By the text of its question.
	Answers   map[string]string `json:"answers,omitempty"`
	Error     bool              `json:"error,omitempty"`
	Input     []Field           `json:"input,omitempty"`
	Todos     []Todo            `json:"todos,omitempty"`
	Patch     []Hunk            `json:"patch,omitempty"`
	OpensTurn bool              `json:"opensTurn,omitempty"`
	// Shared by the messages of one answer of the model, which all repeat its Tokens.
	Response   string `json:"response,omitempty"`
	Tokens     int    `json:"tokens,omitempty"`
	DurationMs int64  `json:"durationMs,omitempty"`
	pictures   []json.RawMessage
}

type Field struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type Todo struct {
	Content string `json:"content"`
	Status  string `json:"status"`
}

// Each line is led by "+", "-" or a space.
type Hunk struct {
	OldStart int      `json:"oldStart"`
	NewStart int      `json:"newStart"`
	Lines    []string `json:"lines"`
}

type Question struct {
	Question    string   `json:"question"`
	Options     []string `json:"options"`
	MultiSelect bool     `json:"multiSelect,omitempty"`
}

type conversationLine struct {
	Type             string    `json:"type"`
	Subtype          string    `json:"subtype"`
	Timestamp        time.Time `json:"timestamp"`
	IsMeta           bool      `json:"isMeta"`
	IsSidechain      bool      `json:"isSidechain"`
	IsCompactSummary bool      `json:"isCompactSummary"`
	Origin           origin    `json:"origin"`
	DurationMs       int64     `json:"durationMs"`
	Message          struct {
		ID      string          `json:"id"`
		Content json.RawMessage `json:"content"`
		Usage   struct {
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	} `json:"message"`
	ToolUseResult json.RawMessage `json:"toolUseResult"`
	// TurnPosition is only on the lines Claude starts to work on: neither on "/model" nor on a reminder.
	TurnPosition json.RawMessage `json:"turnPosition"`
	// What the user types while Claude works is kept as an attachment.
	Attachment struct {
		Type   string          `json:"type"`
		Prompt json.RawMessage `json:"prompt"`
		Origin origin          `json:"origin"`
		// On what the user told the session, which its subagents get a copy of.
		ForwardedIntent json.RawMessage `json:"forwardedIntent"`
	} `json:"attachment"`
}

type origin struct {
	Kind string `json:"kind"`
}

// A subagent's first prompt is written by the session that started it, and has no origin.
func (l conversationLine) fromHuman() bool {
	return l.Origin.Kind == "human" || l.Attachment.Origin.Kind == "human"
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
	Source    json.RawMessage `json:"source"`
}

func lineMessages(raw []byte, offset int64, ofSubagent bool) []Message {
	return withoutPictures(lineMessagesWithPictures(raw, offset, inPage, ofSubagent))
}

func withoutPictures(messages []Message) []Message {
	for i := range messages {
		messages[i].pictures = nil
	}
	return messages
}

func lineMessagesWithPictures(raw []byte, offset int64, most limits, ofSubagent bool) []Message {
	var line conversationLine
	if json.Unmarshal(raw, &line) != nil || line.IsSidechain && !ofSubagent || line.IsCompactSummary {
		return nil
	}
	startsWork := len(line.TurnPosition) > 0
	if ofSubagent && len(line.Attachment.ForwardedIntent) > 0 {
		return nil
	}
	passedOn := ofSubagent && (line.Origin.Kind == "coordinator" || line.Origin.Kind == "human")
	if line.IsMeta && !passedOn && (line.Type != "user" || !startsWork) {
		return nil
	}
	var messages []Message
	switch {
	case line.Type == "user":
		if line.IsMeta && !passedOn && line.Origin.Kind != "peer" {
			messages = []Message{{Kind: MessagePrompt, OpensTurn: true}}
			break
		}
		messages = userMessages(line.Message.Content, line.Origin, most)
		for i := range messages {
			switch messages[i].Kind {
			case MessageResult:
				messages[i].addPatch(line.ToolUseResult, most)
				messages[i].Answers = answersIn(line.ToolUseResult)
			case MessageUser:
				messages[i].OpensTurn = startsWork || !isCommand(line.Message.Content)
			case MessageTask, MessagePeer:
				messages[i].OpensTurn = true
			}
		}
	case line.Type == "assistant":
		messages = assistantMessages(line.Message.Content, most)
		for i := range messages {
			messages[i].Response = line.Message.ID
			messages[i].Tokens = line.Message.Usage.OutputTokens
		}
	case line.Type == "attachment" && line.Attachment.Type == "queued_command":
		messages = userMessages(line.Attachment.Prompt, line.Attachment.Origin, most)
	case line.Type == "system" && line.Subtype == "compact_boundary":
		messages = []Message{{Kind: MessageCompaction}}
	case line.Type == "system" && line.Subtype == "turn_duration":
		messages = []Message{{Kind: MessageTurnEnd, DurationMs: line.DurationMs}}
	}
	for i := range messages {
		if ofSubagent && messages[i].Kind == MessageUser && !line.fromHuman() {
			messages[i].Kind = MessagePeer
		}
		messages[i].ID = fmt.Sprintf("%d-%d", offset, i)
		messages[i].At = line.Timestamp
	}
	return messages
}

// Claude Code wraps a long paste for its model; its own screen shows the text alone.
var pasteTag = regexp.MustCompile(`\n?</pasted_content id="[0-9a-f]+">|<pasted_content id="[0-9a-f]+">\n?`)

const (
	RegieAddress = "regie:"
	UserInRegie  = "user"
	RegieNote    = "\n\n(Written in Régie. Answer in this conversation: it is read there.)"
)

// A message that waited for its turn comes without the sentences Claude Code puts around it.
var fromRegie = regexp.MustCompile(`(?s)^(?:Another Claude session sent a message:\s*)?<cross-session-message from="` +
	RegieAddress + UserInRegie + `/[^"]*"[^>]*>\n(.*?)\n</cross-session-message>`)

// Claude Code puts these around what a subagent is told while it works.
const (
	coordinatorSays = "The coordinator sent a message while you were working:"
	coordinatorAsks = "Address this before completing your current task."
	userSays        = "The user sent a new message while you were working:"
	userAsks        = "\n\nThis is how Claude Code surfaces messages the user sends mid-turn"
)

func userMessages(content json.RawMessage, from origin, most limits) []Message {
	var messages []Message
	for _, block := range blocks(content) {
		if block.Type != "tool_result" {
			continue
		}
		text, pictures := plainText(blocks(block.Content))
		result := Message{Kind: MessageResult, ToolID: block.ToolUseID, Images: len(pictures), pictures: pictures, Error: block.IsError}
		result.Text, result.Cut = shorten(terminalText(text), most.tool)
		messages = append(messages, result)
	}
	text, pictures := plainText(blocks(content))
	if from.Kind == "task-notification" || strings.HasPrefix(text, "<task-notification>") {
		summary, _ := shorten(tagged(text, "summary"), summaryLimit)
		return append(messages, Message{Kind: MessageTask, Text: summary})
	}
	if said, wrapped := strings.CutPrefix(text, userSays); wrapped && from.Kind == "human" {
		if end := strings.LastIndex(said, userAsks); end >= 0 {
			said = said[:end]
		}
		text = strings.TrimSpace(said)
	}
	if from.Kind == "coordinator" {
		text = strings.TrimSuffix(strings.TrimPrefix(text, coordinatorSays), coordinatorAsks)
		text = strings.TrimSpace(text)
		sent := Message{Kind: MessagePeer}
		sent.Text, sent.Cut = shorten(text, most.tool)
		return append(messages, sent)
	}
	if from.Kind == "peer" || strings.HasPrefix(text, "<agent-message") {
		if said := fromRegie.FindStringSubmatch(text); said != nil {
			written := Message{Kind: MessageUser}
			written.Text, written.Cut = shorten(strings.TrimSuffix(said[1], RegieNote), most.text)
			return append(messages, written)
		}
		if _, inside, opened := strings.Cut(text, ">"); opened && strings.HasPrefix(text, "<agent-message") {
			text = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(inside), "</agent-message>"))
		}
		received := Message{Kind: MessagePeer}
		received.Text, received.Cut = shorten(text, most.tool)
		return append(messages, received)
	}
	if strings.HasPrefix(text, "[Request interrupted by user") {
		return append(messages, Message{Kind: MessageInterrupted})
	}
	if strings.HasPrefix(text, "<bash-stdout>") {
		printed := Message{Kind: MessageOutput}
		all := strings.TrimSpace(tagged(text, "bash-stdout") + "\n" + tagged(text, "bash-stderr"))
		printed.Text, printed.Cut = shorten(terminalText(all), most.tool)
		if printed.Text == "" {
			return messages
		}
		return append(messages, printed)
	}
	if strings.HasPrefix(text, "<bash-input>") {
		text = "! " + tagged(text, "bash-input")
	}
	if command := tagged(text, "command-name"); command != "" {
		text = strings.TrimSpace(command + " " + tagged(text, "command-args"))
	}
	if strings.HasPrefix(text, "<local-command-") || (text == "" && len(pictures) == 0) {
		return messages
	}
	text = strings.TrimSpace(pasteTag.ReplaceAllString(text, ""))
	typed := Message{Kind: MessageUser, Images: len(pictures), pictures: pictures}
	typed.Text, typed.Cut = shorten(text, most.text)
	return append(messages, typed)
}

func isCommand(content json.RawMessage) bool {
	text, _ := plainText(blocks(content))
	return strings.HasPrefix(text, "<command-") || strings.HasPrefix(text, "<bash-input>")
}

func assistantMessages(content json.RawMessage, most limits) []Message {
	var messages []Message
	for _, block := range blocks(content) {
		switch block.Type {
		case "text":
			if strings.TrimSpace(block.Text) == "" {
				continue
			}
			said := Message{Kind: MessageAssistant}
			said.Text, said.Cut = shorten(block.Text, most.text)
			messages = append(messages, said)
		case "tool_use":
			messages = append(messages, toolCall(block, most))
		case "thinking", "redacted_thinking":
			messages = append(messages, Message{Kind: MessageThinking})
		}
	}
	return messages
}

func toolCall(block contentBlock, most limits) Message {
	call := Message{Kind: MessageTool, ToolID: block.ID, Tool: block.Name}
	var asked struct {
		Questions []struct {
			Question    string `json:"question"`
			MultiSelect bool   `json:"multiSelect"`
			Options     []struct {
				Label string `json:"label"`
			} `json:"options"`
		} `json:"questions"`
	}
	if block.Name == "AskUserQuestion" && json.Unmarshal(block.Input, &asked) == nil {
		for _, q := range asked.Questions {
			question := Question{Options: []string{}, MultiSelect: q.MultiSelect}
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
	var list struct {
		Todos []Todo `json:"todos"`
	}
	if block.Name == "TodoWrite" && json.Unmarshal(block.Input, &list) == nil && len(list.Todos) > 0 {
		for _, todo := range list.Todos {
			todo.Content, _ = shorten(todo.Content, summaryLimit)
			call.Todos = append(call.Todos, todo)
		}
		return call
	}
	call.Input, call.Cut = inputFields(block.Input, most)
	return call
}

func toolSummary(input json.RawMessage) string {
	var fields map[string]json.RawMessage
	if json.Unmarshal(input, &fields) != nil {
		return ""
	}
	for _, name := range []string{"description", "command", "file_path", "pattern", "subject", "prompt", "skill", "query", "url"} {
		var value string
		if json.Unmarshal(fields[name], &value) == nil && strings.TrimSpace(value) != "" {
			summary, _ := shorten(strings.Join(strings.Fields(value), " "), summaryLimit)
			return summary
		}
	}
	return ""
}

// A content is either a list of blocks or a bare text.
func blocks(content json.RawMessage) []contentBlock {
	var text string
	if json.Unmarshal(content, &text) == nil {
		return []contentBlock{{Type: "text", Text: text}}
	}
	var list []contentBlock
	_ = json.Unmarshal(content, &list)
	return list
}

func plainText(list []contentBlock) (text string, pictures []json.RawMessage) {
	var parts []string
	for _, block := range list {
		switch block.Type {
		case "text":
			parts = append(parts, block.Text)
		case "image":
			pictures = append(pictures, block.Source)
		}
	}
	return strings.TrimSpace(strings.Join(parts, "\n")), pictures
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

func answersIn(result json.RawMessage) map[string]string {
	var answered struct {
		Questions []json.RawMessage `json:"questions"`
		Answers   map[string]string `json:"answers"`
	}
	if json.Unmarshal(result, &answered) != nil || len(answered.Questions) == 0 || len(answered.Answers) == 0 {
		return nil
	}
	answers := make(map[string]string, len(answered.Answers))
	for question, answer := range answered.Answers {
		question, _ = shorten(question, toolLimit)
		answers[question], _ = shorten(answer, toolLimit)
	}
	return answers
}
