package projects

import (
	"bufio"
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/chrismoussounda/control-room/internal/git"
)

const (
	changesLimit  = 12 * time.Second
	checkoutsRead = 6
	diffLimit     = 512 << 10
	newFileLimit  = 128 << 10
	// The command line of Windows holds 32,767 characters.
	namesLimit = 24_000
	head       = "HEAD"
)

// Changes counts what a checkout holds that no commit has.
type Changes struct {
	Folder string `json:"folder"`
	Branch string `json:"branch,omitempty"`
	Files  int    `json:"files"`
	// Unread tells a checkout that git could not read in time.
	Unread bool `json:"unread,omitempty"`
}

type ChangesDiff struct {
	Text string `json:"text"`
	Cut  bool   `json:"cut,omitempty"`
	// Hidden counts the files that may hold a secret.
	Hidden int `json:"hidden,omitempty"`
}

// Changes also counts the checkouts of the project, since one without any is not the same as one without changes.
func (f Finder) Changes(ctx context.Context, project string) (places []Changes, checkouts int, err error) {
	ctx, cancel := context.WithTimeout(ctx, changesLimit)
	defer cancel()
	places, err = f.checkouts(ctx, project)
	if err != nil {
		return nil, 0, err
	}
	turns := make(chan struct{}, checkoutsRead)
	var wait sync.WaitGroup
	for i := range places {
		if places[i].Unread {
			continue
		}
		wait.Go(func() {
			turns <- struct{}{}
			defer func() { <-turns }()
			changed, added, err := changedIn(ctx, places[i].Folder)
			if err != nil {
				slog.WarnContext(ctx, "read the changes of a checkout", "folder", places[i].Folder, "error", err)
			}
			places[i].Files, places[i].Unread = len(changed)+len(added), err != nil
		})
	}
	wait.Wait()
	checkouts = len(places)
	return slices.DeleteFunc(places, func(place Changes) bool { return place.Files == 0 && !place.Unread }), checkouts, nil
}

func (f Finder) ChangesDiff(ctx context.Context, project, folder string) (ChangesDiff, error) {
	ctx, cancel := context.WithTimeout(ctx, changesLimit)
	defer cancel()
	places, err := f.checkouts(ctx, project)
	if err != nil {
		return ChangesDiff{}, err
	}
	if !slices.ContainsFunc(places, func(place Changes) bool { return place.Folder == folder }) {
		return ChangesDiff{}, ErrNoFile
	}
	changed, added, err := changedIn(ctx, folder)
	if err != nil {
		return ChangesDiff{}, err
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return ChangesDiff{}, err
	}
	defer root.Close() //nolint:errcheck // only read
	d := differ{folder: folder, root: root}
	if err := d.followed(ctx, changed); err != nil {
		return ChangesDiff{}, err
	}
	for _, name := range added {
		d.add(name, d.newFile(name))
	}
	return ChangesDiff{Text: d.text.String(), Cut: d.cut, Hidden: d.hidden}, nil
}

type differ struct {
	folder string
	root   *os.Root
	text   strings.Builder
	cut    bool
	hidden int
}

const (
	tooLong = "too long to be shown\n"
	putBack = "staged, then put back as in the last commit\n"
)

func (d *differ) add(name, text string) {
	if text == "" {
		return
	}
	text = fmt.Sprintf("diff --git a/%s b/%s\n", name, name) + text
	if d.text.Len()+len(text) > diffLimit {
		d.cut = true
		return
	}
	d.text.WriteString(text)
}

// A few lines of a key do not look like one: each file is checked whole, as it is and as it was.
func (d *differ) followed(ctx context.Context, names []string) error {
	var paths []string
	wanted := map[string]bool{}
	size := 0
	for _, name := range names {
		_, err := readIn(d.root, name)
		switch {
		case errors.Is(err, errKept):
			d.hidden++
			continue
		case errors.Is(err, ErrTooBig):
			d.add(name, tooLong)
			continue
		case err != nil && !errors.Is(err, ErrNoFile):
			return err
		}
		if size += len(name) + 16; size > namesLimit {
			d.cut = true
			break
		}
		wanted[name], paths = true, append(paths, ":(top,literal)"+name)
	}
	if len(paths) == 0 {
		return nil
	}
	before, err := git.CommitOf(ctx, d.folder, head)
	if errors.Is(err, git.ErrNoCommit) {
		// The name of an empty tree depends on the repository.
		before, err = git.Output(ctx, d.folder, "hash-object", "-t", "tree", "--stdin")
	} else if err == nil {
		err = d.dropOldKeys(ctx, before, paths, wanted)
	}
	if err != nil {
		return err
	}
	text, cut, err := git.Diff(ctx, d.folder, diffLimit, append([]string{"--no-renames", "--submodule=short", before, "--"}, paths...)...)
	if err != nil {
		return err
	}
	d.cut = d.cut || cut
	seen := map[string]bool{}
	for _, file := range filesOf(text) {
		title, rest, _ := strings.Cut(file, "\n")
		// A file that became a folder brings along all that the folder holds.
		if name := nameOf(title); wanted[name] && !seen[name] {
			seen[name] = true
			d.add(name, rest)
		}
	}
	for _, name := range names {
		if wanted[name] && !seen[name] && !cut {
			d.add(name, putBack)
		}
	}
	return nil
}

func (d *differ) dropOldKeys(ctx context.Context, commit string, paths []string, wanted map[string]bool) error {
	found, err := git.Output(ctx, d.folder, append([]string{"grep", "-l", "-z", "-a", "-F", "-e", "PRIVATE KEY-----", commit, "--"}, paths...)...)
	if failed := (git.Failure{}); errors.As(err, &failed) && failed.Code == 1 {
		return nil
	}
	if err != nil {
		return err
	}
	for _, place := range strings.Split(strings.TrimSuffix(found, "\x00"), "\x00") {
		name := strings.TrimPrefix(place, commit+":")
		if !wanted[name] {
			continue
		}
		content, err := git.Output(ctx, d.folder, "cat-file", "blob", place)
		if err != nil {
			return err
		}
		if privateKey.MatchString(content) {
			delete(wanted, name)
			d.hidden++
		}
	}
	return nil
}

var fileStart = regexp.MustCompile(`(?m)^diff --git `)

func filesOf(text string) []string {
	starts := fileStart.FindAllStringIndex(text, -1)
	files := make([]string, len(starts))
	for i, start := range starts {
		end := len(text)
		if i+1 < len(starts) {
			end = starts[i+1][0]
		}
		files[i] = text[start[0]:end]
	}
	return files
}

// Without renames, the title holds the same name twice: "diff --git a/name b/name".
func nameOf(title string) string {
	both := strings.TrimPrefix(title, "diff --git ")
	half := len(both) / 2
	if len(both)%2 == 0 || half < 2 || both[2:half] != both[half+3:] {
		return ""
	}
	return both[2:half]
}

// Git has no diff of a file it does not follow yet, unless its index is changed.
func (d *differ) newFile(name string) string {
	const title = "new file\n"
	content, err := readIn(d.root, name)
	switch {
	case errors.Is(err, errKept):
		d.hidden++
		return ""
	case errors.Is(err, ErrTooBig) || len(content) > newFileLimit:
		return title + tooLong
	case err != nil:
		return title + "not a file that can be read\n"
	case slices.Contains(content, 0):
		return title + "Binary file\n"
	case len(content) == 0:
		return title
	}
	lines := strings.Split(strings.ToValidUTF8(strings.TrimSuffix(string(content), "\n"), "\uFFFD"), "\n")
	return title + fmt.Sprintf("@@ -0,0 +1,%d @@\n+", len(lines)) + strings.Join(lines, "\n+") + "\n"
}

// The names come from the top of the checkout, with slashes.
func changedIn(ctx context.Context, folder string) (changed, added []string, err error) {
	status, err := git.Output(ctx, folder, "--no-optional-locks", "status", "--porcelain=v1", "-z", "--untracked-files=all", "--no-renames")
	if err != nil {
		return nil, nil, err
	}
	for _, line := range strings.Split(status, "\x00") {
		// git.Output trims the first space.
		state, name, found := strings.Cut(strings.TrimLeft(line, " "), " ")
		name = strings.TrimLeft(name, " ")
		switch {
		case !found, strings.HasSuffix(name, "/"):
			// A folder is a repository of its own.
		case state == "??":
			added = append(added, name)
		default:
			changed = append(changed, name)
		}
	}
	return changed, added, nil
}

// checkouts lists the repositories of a project and the worktrees cut from them, wherever they are.
func (f Finder) checkouts(ctx context.Context, project string) ([]Changes, error) {
	folder, err := f.FolderOf(project)
	if err != nil {
		return nil, err
	}
	places := []Changes{}
	for _, repository := range repositoriesOf(folder) {
		at := filepath.Join(folder, repository.Folder)
		listed, err := git.Output(ctx, at, "worktree", "list", "--porcelain")
		if err != nil {
			slog.WarnContext(ctx, "list the worktrees of a project", "folder", at, "error", err)
			places = append(places, Changes{Folder: at, Branch: repository.Branch, Unread: true})
			continue
		}
		trees := worktreesIn(listed)
		if len(trees) == 0 || !sameFolder(trees[0].Folder, at) {
			// The others belong to the project this one was cut from.
			trees = []Changes{{Folder: at, Branch: repository.Branch}}
		}
		for _, tree := range trees {
			// A worktree beside its repository is found twice.
			if !slices.ContainsFunc(places, func(place Changes) bool { return sameFolder(place.Folder, tree.Folder) }) {
				places = append(places, tree)
			}
		}
	}
	return places, nil
}

func worktreesIn(listed string) []Changes {
	var trees []Changes
	for _, block := range strings.Split(strings.ReplaceAll(listed, "\r\n", "\n"), "\n\n") {
		var tree Changes
		gone := false
		for lines := bufio.NewScanner(strings.NewReader(block)); lines.Scan(); {
			name, value, _ := strings.Cut(lines.Text(), " ")
			switch name {
			case "worktree":
				tree.Folder = filepath.FromSlash(value)
			case "branch":
				tree.Branch = strings.TrimPrefix(value, "refs/heads/")
			case "bare", "prunable":
				gone = true
			}
		}
		if info, err := os.Stat(cmp.Or(tree.Folder, "-")); !gone && err == nil && info.IsDir() {
			trees = append(trees, tree)
		}
	}
	return trees
}

func sameFolder(a, b string) bool {
	one, err := os.Stat(a)
	if err != nil {
		return false
	}
	other, err := os.Stat(b)
	return err == nil && os.SameFile(one, other)
}
