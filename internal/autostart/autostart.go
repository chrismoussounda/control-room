// Package autostart starts a program each time its user signs in.
package autostart

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

var (
	ErrUnsupported = errors.New("starting at sign-in is only available on Windows and Linux")
	ErrTooLong     = errors.New("the start command is too long for Windows, use shorter paths")
)

// Program is a program and the way it is started.
type Program struct {
	// Name is the entry under which the system keeps it.
	Name string
	Exe  string
	Args []string
}

// Current is the running program, started again with these arguments.
func Current(name string, args ...string) (Program, error) {
	exe, err := os.Executable()
	if err != nil {
		return Program{}, fmt.Errorf("find this program: %w", err)
	}
	return Program{Name: name, Exe: exe, Args: args}, nil
}

// ForBackground checks that every word was read as a flag and turns the background one on: without a
// console, what the program says would be lost.
func ForBackground(flags *flag.FlagSet) error {
	if flags.NArg() > 0 {
		return fmt.Errorf("%q is not a flag of %s", flags.Arg(0), flags.Name())
	}
	return flags.Set("background", "true")
}

// GivenFlags writes back the flags that were set, the files among them as absolute paths: at sign-in
// the program starts in another folder.
func GivenFlags(flags *flag.FlagSet, files ...string) ([]string, error) {
	isFile := map[string]bool{}
	for _, name := range files {
		isFile[name] = true
	}
	var args []string
	var failure error
	flags.Visit(func(f *flag.Flag) {
		value := f.Value.String()
		if isFile[f.Name] {
			absolute, err := filepath.Abs(value)
			failure = errors.Join(failure, err)
			value = absolute
		}
		args = append(args, "-"+f.Name+"="+value)
	})
	return args, failure
}
