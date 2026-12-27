// Package background keeps what a program without a console says.
package background

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
	"time"
)

const logLimit = 1 << 20

// LogBeside sends the program's output to a log file next to the file it works on, for example
// agent.json.log for agent.json. A log that has grown long is kept once as agent.json.log.old.
func LogBeside(path string) error {
	name := path + ".log"
	if err := os.MkdirAll(filepath.Dir(name), 0o700); err != nil { //nolint:gosec // the path is the operator's own choice
		return fmt.Errorf("create the log folder: %w", err)
	}
	var kept error
	if info, err := os.Stat(name); err == nil && info.Size() > logLimit { //nolint:gosec // the path is the operator's own choice
		// Another program may hold the file: a log that grows on is better than a program that does not start.
		kept = os.Rename(name, name+".old") //nolint:gosec // the path is the operator's own choice
	}
	file, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600) //nolint:gosec // the path is the operator's own choice
	if err != nil {
		return fmt.Errorf("open the log: %w", err)
	}
	os.Stdout, os.Stderr = file, file
	log.SetOutput(file)
	fmt.Printf("--- started %s\n", time.Now().Format(time.RFC3339))
	if kept != nil {
		fmt.Printf("the old log could not be put aside: %v\n", kept)
	}
	// The runtime writes a crash to the system's own error output, which nobody sees here.
	if err := debug.SetCrashOutput(file, debug.CrashOptions{}); err != nil {
		return fmt.Errorf("send crashes to the log: %w", err)
	}
	return nil
}
