package approvals

import (
	"errors"
	"strings"
	"unicode"
)

// CommandLimit keeps a command short enough to be read whole on a phone.
const CommandLimit = 4000

var (
	ErrNoCommand     = errors.New("an admin request needs a command")
	ErrLongCommand   = errors.New("the command is too long to be read before it is run")
	ErrHiddenCommand = errors.New("the command holds characters that do not show")
)

// CheckCommand refuses what the user could copy without having seen it.
func CheckCommand(command string) error {
	if strings.TrimSpace(command) == "" {
		return ErrNoCommand
	}
	if len(command) > CommandLimit {
		return ErrLongCommand
	}
	for _, char := range command {
		if char != '\n' && (!unicode.IsPrint(char) || char == unicode.ReplacementChar) {
			return ErrHiddenCommand
		}
	}
	return nil
}
