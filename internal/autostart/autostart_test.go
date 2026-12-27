package autostart

import (
	"flag"
	"path/filepath"
	"slices"
	"testing"
)

func TestForBackground(t *testing.T) {
	tests := []struct {
		args []string
		ok   bool
	}{
		{nil, true},
		{[]string{"-background=false"}, true},
		{[]string{"serve", "-url", "https://hub.example"}, false},
	}
	for _, tt := range tests {
		flags := flag.NewFlagSet("serve", flag.ContinueOnError)
		quiet := flags.Bool("background", false, "")
		flags.String("url", "", "")
		if err := flags.Parse(tt.args); err != nil {
			t.Fatal(err)
		}
		if err := ForBackground(flags); (err == nil) != tt.ok || tt.ok && !*quiet {
			t.Errorf("%q: %v, background %t", tt.args, err, *quiet)
		}
	}
}

func TestGivenFlagsKeepsWhatWasSetWithWholePaths(t *testing.T) {
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	flags.String("db", "default.db", "")
	flags.String("addr", "127.0.0.1:7420", "")
	flags.String("url", "", "")
	flags.Bool("background", false, "")
	if err := flags.Parse([]string{"-db", "hub.db", "-url", "https://hub.example", "-background"}); err != nil {
		t.Fatal(err)
	}
	whole, err := filepath.Abs("hub.db")
	if err != nil {
		t.Fatal(err)
	}
	got, err := GivenFlags(flags, "db")
	if want := []string{"-background=true", "-db=" + whole, "-url=https://hub.example"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("got %q, %v, want %q", got, err, want)
	}
}
