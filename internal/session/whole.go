package session

import (
	"errors"
	"slices"
	"strconv"
	"strings"
)

var ErrNoMessage = errors.New("no such message in this session")

// WholeMessage gives a message that a page holds Cut, with all of its text.
func (l Lister) WholeMessage(sessionID, transcriptName, messageID string) (Message, error) {
	return readTranscript(l, sessionID, func(t transcript) (Message, error) {
		message, err := t.message(transcriptName, messageID, whole)
		if err != nil {
			return Message{}, err
		}
		message.pictures = nil
		message.Whole = true
		return message, nil
	})
}

func (t transcript) message(transcriptName, messageID string, most limits) (Message, error) {
	from, _, _ := strings.Cut(messageID, "-")
	offset, err := strconv.ParseInt(from, 10, 64)
	if err != nil || !t.holds(Position{Transcript: transcriptName, Offset: offset}) {
		return Message{}, ErrNoMessage
	}
	line, err := t.line(offset)
	if err != nil {
		return Message{}, err
	}
	messages := lineMessagesWithPictures(line, offset, most)
	at := slices.IndexFunc(messages, func(m Message) bool { return m.ID == messageID })
	if at < 0 {
		return Message{}, ErrNoMessage
	}
	return messages[at], nil
}
