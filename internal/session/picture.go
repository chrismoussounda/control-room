package session

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
)

var ErrNoPicture = errors.New("no such picture in this session")

// pictureTypes leaves out SVG, which can hold scripts.
var pictureTypes = []string{"image/png", "image/jpeg", "image/gif", "image/webp"}

type Picture struct {
	Type string
	Data []byte
}

// Picture gives one of the Images of a message, from the transcript it was read in.
func (l Lister) Picture(sessionID, transcriptName, messageID string, index int) (Picture, error) {
	return readTranscript(l, sessionID, func(t transcript) (Picture, error) {
		from, _, _ := strings.Cut(messageID, "-")
		offset, err := strconv.ParseInt(from, 10, 64)
		if err != nil || !t.holds(Position{Transcript: transcriptName, Offset: offset}) {
			return Picture{}, ErrNoPicture
		}
		line, err := t.line(offset)
		if err != nil {
			return Picture{}, err
		}
		messages := lineMessagesWithPictures(line, offset)
		at := slices.IndexFunc(messages, func(m Message) bool { return m.ID == messageID })
		if at < 0 || index < 0 || index >= len(messages[at].pictures) {
			return Picture{}, ErrNoPicture
		}
		return decodePicture(messages[at].pictures[index])
	})
}

func decodePicture(source json.RawMessage) (Picture, error) {
	var held struct {
		Type      string `json:"type"`
		MediaType string `json:"media_type"`
		Data      string `json:"data"`
	}
	if json.Unmarshal(source, &held) != nil || held.Type != "base64" || !slices.Contains(pictureTypes, held.MediaType) {
		return Picture{}, ErrNoPicture
	}
	data, err := base64.StdEncoding.DecodeString(held.Data)
	if err != nil {
		return Picture{}, ErrNoPicture
	}
	return Picture{Type: held.MediaType, Data: data}, nil
}
