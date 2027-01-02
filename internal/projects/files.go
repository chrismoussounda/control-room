package projects

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	readLimit  = 7 << 20
	entryLimit = 2000
)

var (
	ErrNoFile  = errors.New("no such file")
	ErrTooBig  = errors.New("this file is too big")
	ErrExists  = errors.New("a file with this name is already there")
	ErrBadName = errors.New("a file cannot have this name here")
)

// errKept is a file that is there but not shown; the one who asks is not told.
var errKept error = keptBack{}

type keptBack struct{}

func (keptBack) Error() string { return ErrNoFile.Error() }
func (keptBack) Unwrap() error { return ErrNoFile }

type Entry struct {
	Name   string    `json:"name"`
	Folder bool      `json:"folder,omitempty"`
	Size   int64     `json:"size,omitempty"`
	At     time.Time `json:"at"`
}

var (
	secretName = regexp.MustCompile(`(?i)^(\.env([-_.].*)?|\.?envrc|\.npmrc|\.netrc|\.pgpass|\.git-credentials|\.htpasswd|id_(rsa|dsa|ecdsa|ed25519).*|.*\.(env|pem|key|p8|p12|pfx|jks|keystore|kdbx|ppk|tfvars|tfvars\.json|tfstate|tfstate\..*)|(.*[-_.])?(credentials?|secrets?|service[-_]?account)([-_.].*)?\.(json|ya?ml|toml|txt|ini|env)|\.ssh|\.aws|\.gnupg|\.git|\.docker|\.kube|\.azure)$`)
	example    = regexp.MustCompile(`(?i)\.(example|sample|template)$`)
	// Windows opens .env under the names ENV~1, ".env." and ".env " too.
	otherName = regexp.MustCompile(`^[^.]{1,6}~\d+(\.[^.]{0,3})?$|[. ]$`)
	// Code can name the header of a key; a JSON file writes its line breaks as \n.
	privateKey = regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----(\s|\\[rn])*(Proc-Type:|[A-Za-z0-9+/=]{40})`)
)

func hidden(name string) bool {
	return otherName.MatchString(name) || secretName.MatchString(name) && !example.MatchString(name)
}

// open gives nothing outside the folder of the project, even through a link.
func (f Finder) open(project, at string) (*os.Root, string, error) {
	found, err := f.find()
	if err != nil {
		return nil, "", err
	}
	i := slices.IndexFunc(found, func(p Project) bool { return p.Name == project })
	if i < 0 {
		return nil, "", ErrUnknown
	}
	root, err := os.OpenRoot(found[i].Folder)
	if err != nil {
		return nil, "", err
	}
	if at, err = placeIn(root, at); err != nil {
		return nil, "", errors.Join(err, root.Close())
	}
	return root, at, nil
}

func placeIn(root *os.Root, at string) (string, error) {
	at = path.Clean(cmp.Or(at, "."))
	if !fs.ValidPath(at) || strings.ContainsAny(at, `\:`) || at != "." && slices.ContainsFunc(strings.Split(at, "/"), hidden) {
		return "", errKept
	}
	// A link can give a secret another name.
	for end := range len(at) + 1 {
		if end < len(at) && at[end] != '/' {
			continue
		}
		if info, err := root.Lstat(at[:end]); err == nil && isLink(info) {
			return "", errKept
		}
	}
	return at, nil
}

// Windows calls a junction irregular.
func isLink(info fs.FileInfo) bool { return info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 }

func (f Finder) Files(project, folder string) (entries []Entry, cut bool, err error) {
	root, at, err := f.open(project, folder)
	if err != nil {
		return nil, false, err
	}
	defer root.Close() //nolint:errcheck // only read
	listed, err := fs.ReadDir(root.FS(), at)
	if err != nil {
		return nil, false, missing(err)
	}
	entries = []Entry{}
	for _, one := range listed {
		if hidden(one.Name()) {
			continue
		}
		info, err := root.Lstat(path.Join(at, one.Name()))
		if err != nil || isLink(info) {
			continue
		}
		entry := Entry{Name: one.Name(), Folder: info.IsDir(), At: info.ModTime()}
		if !entry.Folder {
			entry.Size = info.Size()
		}
		entries = append(entries, entry)
	}
	slices.SortStableFunc(entries, func(a, b Entry) int {
		if a.Folder != b.Folder {
			if a.Folder {
				return -1
			}
			return 1
		}
		return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return entries[:min(len(entries), entryLimit)], len(entries) > entryLimit, nil
}

func (f Finder) File(project, file string) ([]byte, error) {
	root, at, err := f.open(project, file)
	if err != nil {
		return nil, err
	}
	defer root.Close() //nolint:errcheck // only read
	return readIn(root, at)
}

func readIn(root *os.Root, file string) ([]byte, error) {
	at, err := placeIn(root, file)
	if err != nil {
		return nil, err
	}
	opened, err := root.Open(at)
	if err != nil {
		return nil, missing(err)
	}
	defer opened.Close() //nolint:errcheck // only read
	info, err := opened.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return nil, ErrNoFile
	}
	content, err := io.ReadAll(io.LimitReader(opened, readLimit+1))
	switch {
	case err != nil:
		return nil, fmt.Errorf("read %s: %w", at, err)
	case len(content) > readLimit:
		return nil, ErrTooBig
	case privateKey.Match(content):
		return nil, errKept
	}
	return content, nil
}

func (f Finder) Save(project, file string, content io.Reader) (err error) {
	root, at, err := f.open(project, file)
	if err != nil {
		return err
	}
	defer root.Close() //nolint:errcheck // the file tells
	// What starts with a dot can run by itself: hooks, settings of Claude Code.
	if slices.ContainsFunc(strings.Split(at, "/"), func(part string) bool { return strings.HasPrefix(part, ".") }) ||
		strings.ContainsAny(at, "<>\"|?*\x00") {
		return ErrBadName
	}
	created, err := root.OpenFile(at, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return ErrExists
	}
	if err != nil {
		return missing(err)
	}
	_, err = io.Copy(created, content)
	if err = errors.Join(err, created.Close()); err != nil {
		return errors.Join(fmt.Errorf("write %s: %w", at, err), root.Remove(at))
	}
	return nil
}

func missing(err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return ErrNoFile
	}
	return err
}
