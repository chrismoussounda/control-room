package approvals

import (
	"errors"
	"strings"
	"unicode"
)

// CommandLimit keeps a command short enough to be read whole on a phone.
const CommandLimit = 4000

var (
	ErrNoCommand     = errors.New("this request needs a command")
	ErrLongCommand   = errors.New("the command is too long to be read before it is run")
	ErrHiddenCommand = errors.New("the command holds characters that do not show")
	ErrHiddenText    = errors.New("the title or the folder holds characters that do not show")
)

// CheckCommand refuses what the user could copy without having seen it.
func CheckCommand(command string) error {
	if strings.TrimSpace(command) == "" {
		return ErrNoCommand
	}
	if len(command) > CommandLimit {
		return ErrLongCommand
	}
	if hides(strings.ReplaceAll(command, "\n", "")) {
		return ErrHiddenCommand
	}
	return nil
}

// CheckShown is for the title and the folder, which the user reads beside the command.
func CheckShown(text string) error {
	if hides(text) {
		return ErrHiddenText
	}
	return nil
}

// The braille blank counts as a printed symbol, and draws nothing.
const brailleBlank = '\u2800'

func hides(text string) bool {
	return strings.ContainsFunc(text, func(char rune) bool {
		return !unicode.IsPrint(char) || char == unicode.ReplacementChar || char == brailleBlank ||
			unicode.In(char, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
	})
}
