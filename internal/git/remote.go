package git

import (
	"context"
	"errors"
	"strings"
)

// Remote is what origin has now: the last fetch can be old.
type Remote struct {
	Main   string
	Commit string
}

// RemoteOf gives the main branch of origin and the last commit of a branch there, empty when origin lacks it.
func RemoteOf(ctx context.Context, folder, branch string) (Remote, error) {
	ref := "refs/heads/" + branch
	found, err := Output(ctx, folder, "ls-remote", "--symref", "origin", "HEAD", ref)
	if err != nil {
		return Remote{}, err
	}
	var remote Remote
	for line := range strings.Lines(found) {
		value, name, _ := strings.Cut(strings.TrimSpace(line), "\t")
		if main, isMain := strings.CutPrefix(value, "ref: refs/heads/"); isMain && name == "HEAD" {
			remote.Main = main
		} else if name == ref {
			remote.Commit = value
		}
	}
	if remote.Main == "" {
		return Remote{}, errors.New("origin does not tell its main branch")
	}
	return remote, nil
}

// PushesByName is false when the settings of the folder send a branch to one of another name.
func PushesByName(ctx context.Context, folder string) (bool, error) {
	settings, err := Output(ctx, folder, "config", "--get-regexp", `^(push\.default|remote\.origin\.push)$`)
	var failed Failure
	if errors.As(err, &failed) && failed.Code == 1 {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	for line := range strings.Lines(settings) {
		name, value, _ := strings.Cut(strings.TrimSpace(line), " ")
		if name == "remote.origin.push" || value == "upstream" || value == "tracking" {
			return false, nil
		}
	}
	return true, nil
}
