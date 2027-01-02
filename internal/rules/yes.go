package rules

import (
	"cmp"
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/chrismoussounda/control-room/internal/approvals"
)

const head = "HEAD"

const (
	onItsOwn  = "Run this on its own line: what comes before it can change what the user said yes to."
	oneBranch = "Write the push out in full, as in git push origin feat/name: the user says yes to one branch at one commit."
	bothSides = "The settings of this folder can send a branch to one of another name. Write both: git push origin feat/name:feat/name."
	inFull    = "Write the pull request, its branch and its base out in full, not in a variable or a command."
	deletion  = "No yes in Régie covers the deletion of a branch on the remote: leave it to the user."
)

// These leave every branch where it is; any other command before a push may not.
var (
	readOnly   = []string{"add", "diff", "log", "ls-files", "ls-remote", "rev-parse", "show", "status"}
	plainPush  = []string{"-u", "--set-upstream", "-q", "--quiet", "-v", "--verbose", "--progress", "--no-progress", "--porcelain", "-o", "--push-option", "-f", "--force", "--force-with-lease", "--force-if-includes", "--verify", "--no-verify", "--atomic", "--thin", "--no-thin", "-4", "-6", "--ipv4", "--ipv6"}
	pushValues = []string{"-o", "--push-option", "--receive-pack", "--exec", "--repo"}

	mergeValues  = []string{"-b", "--body", "-F", "--body-file", "-t", "--subject", "-A", "--author-email", "--match-head-commit"}
	createValues = []string{"-a", "--assignee", "-b", "--body", "-F", "--body-file", "-B", "--base", "-H", "--head", "-l", "--label", "-m", "--milestone", "-p", "--project", "-r", "--reviewer", "-t", "--title", "-T", "--template", "--recover"}
)

var pullAddress = regexp.MustCompile(`^https?://github\.com/([^/]+/[^/]+)/pull/\d+`)

func (b *Book) pushWithoutYes(ctx context.Context, folder string, before, args []string) string {
	given := readOptions(args, pushValues)
	if given.has("-n", "--dry-run") {
		return ""
	}
	if given.has("-d", "--delete", "--mirror", "--prune") {
		return deletion
	}
	for name := range given.given {
		if !slices.Contains(plainPush, name) {
			return oneBranch
		}
	}
	// The branch of a push that names none depends on the settings, and -c changes them.
	if len(given.plain) < 2 || given.plain[0] != "origin" || slices.Contains(before, "-c") || slices.ContainsFunc(given.plain, unreadable) {
		return oneBranch
	}
	for _, spec := range given.plain[1:] {
		from, to, renamed := strings.Cut(strings.TrimPrefix(spec, "+"), ":")
		if renamed && from == "" {
			return deletion
		}
		if !renamed {
			byName, err := b.ByName(ctx, folder)
			if err != nil {
				return unchecked(err)
			}
			if !byName {
				return bothSides
			}
		}
		if b.isTag(ctx, folder, from) {
			return "No yes in Régie covers a tag: leave it to the user."
		}
		if why := b.branchWithoutYes(ctx, folder, from, cmp.Or(to, from)); why != "" {
			return why
		}
	}
	return ""
}

func (b *Book) isTag(ctx context.Context, folder, name string) bool {
	if strings.HasPrefix(name, "refs/tags/") {
		return true
	}
	if _, err := b.Commit(ctx, folder, "refs/heads/"+name); err == nil || name == head {
		return false
	}
	_, err := b.Commit(ctx, folder, "refs/tags/"+name)
	return err == nil
}

func unreadable(arg string) bool { return arg == "" || strings.Contains(arg, "$") }

func (b *Book) branchWithoutYes(ctx context.Context, folder, from, to string) string {
	if to == head {
		branch, err := b.Branch(ctx, folder)
		if err != nil {
			return unchecked(err)
		}
		to = branch
	}
	commit, err := b.Commit(ctx, folder, from)
	if err != nil {
		return unchecked(fmt.Errorf("%s: %w", from, err))
	}
	return b.commitWithoutYes(approvals.Push, commit, strings.TrimPrefix(to, "refs/heads/"), "")
}

func (b *Book) pullWithoutYes(ctx context.Context, folder, repository string, args []string) string {
	asked, why := b.proposed(ctx, folder, repository, args)
	if why != "" {
		return why
	}
	return b.commitWithoutYes(approvals.PullRequest, asked.commit, asked.branch, asked.base)
}

type proposal struct{ branch, commit, base string }

// GitHub proposes the branch as origin has it, whatever the folder holds.
func (b *Book) proposed(ctx context.Context, folder, repository string, args []string) (asked proposal, why string) {
	given := readOptions(args, createValues)
	for _, name := range []string{"--head", "-H", "--base", "-B"} {
		if given.has(name) && unreadable(given.given[name]) {
			return asked, inFull
		}
	}
	if !strings.EqualFold(b.Repository(folder), repository) {
		return asked, "Run this in a folder of " + repository + ": its branch cannot be checked from here."
	}
	asked.branch = given.value("--head", "-H")
	if owner, own, ofOwner := strings.Cut(asked.branch, ":"); ofOwner {
		if mine, _, _ := strings.Cut(repository, "/"); !strings.EqualFold(owner, mine) {
			return asked, "The branch of another owner cannot be checked: leave it to the user."
		}
		asked.branch = own
	}
	if asked.branch == "" {
		branch, err := b.Branch(ctx, folder)
		if err != nil {
			return asked, unchecked(err)
		}
		asked.branch = branch
	}
	remote, err := b.Remote(ctx, folder, asked.branch)
	if err != nil {
		return asked, unchecked(err)
	}
	if remote.Commit == "" {
		return asked, "Push " + asked.branch + " first, then open its pull request."
	}
	asked.commit, asked.base = remote.Commit, cmp.Or(given.value("--base", "-B"), remote.Main)
	return asked, ""
}

func (b *Book) mergeWithoutYes(ctx context.Context, folder, repository, pull string, args []string) string {
	if unreadable(pull) {
		return inFull
	}
	if readOptions(args, mergeValues).has("--auto") {
		return "With --auto, GitHub merges commits that come after the yes: merge once the checks have passed."
	}
	found, err := b.PullHead(ctx, folder, repository, pull)
	if err != nil {
		return unchecked(err)
	}
	return b.commitWithoutYes(approvals.Merge, found.Commit, "", found.Base)
}

func (b *Book) commitWithoutYes(action approvals.Action, commit, branch, base string) string {
	said, err := b.HasYes(action, commit, branch, base)
	switch {
	case err != nil:
		return unchecked(err)
	case said:
		return ""
	case action == approvals.Push:
		return fmt.Sprintf("The user has not said yes to this push of %s at %.10s. Ask with: agent ask push", branch, commit)
	}
	return fmt.Sprintf("The user has not said yes to this at %.10s, into %s. Ask with: agent ask %s -base origin/%s", commit, base, action, base)
}

func unchecked(err error) string {
	return fmt.Sprintf("This could not be checked (%v). Write the branch or the pull request out in full.", err)
}
