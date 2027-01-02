package projects

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/chrismoussounda/control-room/internal/git"
)

const (
	gitLimit     = 5 * time.Second
	handoffLimit = 4 << 20
)

var ErrUnknown = errors.New("no such project")

type Repository struct {
	Folder   string `json:"folder,omitempty"`
	Name     string `json:"name,omitempty"`
	Branch   string `json:"branch,omitempty"`
	Unpushed *int   `json:"unpushed,omitempty"`
}

type Project struct {
	Name         string       `json:"name"`
	Folder       string       `json:"folder"`
	Handoff      string       `json:"handoff"`
	HandoffAt    time.Time    `json:"handoffAt"`
	Repositories []Repository `json:"repositories"`
}

type Handoff struct {
	File    string    `json:"file"`
	At      time.Time `json:"at"`
	Current Section   `json:"current"`
	Whole   string    `json:"whole"`
}

type Finder struct {
	Root string
	// Empty shows every project.
	Only []string
}

func Names(list string) []string {
	var names []string
	for name := range strings.SplitSeq(list, ",") {
		if name = strings.TrimSpace(name); name != "" {
			names = append(names, name)
		}
	}
	return names
}

func (f Finder) List(ctx context.Context) ([]Project, error) {
	found, err := f.find()
	if err != nil {
		return nil, err
	}
	var wait sync.WaitGroup
	for i := range found {
		folder := found[i].Folder
		found[i].Repositories = repositoriesOf(folder)
		for j := range found[i].Repositories {
			repository := &found[i].Repositories[j]
			wait.Go(func() { repository.Unpushed = unpushed(ctx, filepath.Join(folder, repository.Folder)) })
		}
	}
	wait.Wait()
	return found, nil
}

func (f Finder) FolderOf(name string) (string, error) {
	found, err := f.find()
	if err != nil {
		return "", err
	}
	for _, project := range found {
		if project.Name == name {
			return project.Folder, nil
		}
	}
	return "", ErrUnknown
}

func (f Finder) Handoff(name string) (Handoff, error) {
	found, err := f.find()
	if err != nil {
		return Handoff{}, err
	}
	at := slices.IndexFunc(found, func(p Project) bool { return p.Name == name })
	if at < 0 {
		return Handoff{}, ErrUnknown
	}
	project := found[at]
	path := filepath.Join(project.Folder, filepath.FromSlash(project.Handoff))
	info, err := os.Stat(path)
	if err != nil {
		return Handoff{}, fmt.Errorf("read the handoff of %s: %w", name, err)
	}
	if info.Size() > handoffLimit {
		return Handoff{}, fmt.Errorf("the handoff of %s is too long", name)
	}
	text, err := os.ReadFile(path) //nolint:gosec // a file that find has listed
	if err != nil {
		return Handoff{}, fmt.Errorf("read the handoff of %s: %w", name, err)
	}
	return Handoff{File: project.Handoff, At: info.ModTime(), Current: currentOf(string(text)), Whole: string(text)}, nil
}

func (f Finder) find() ([]Project, error) {
	found := []Project{}
	if f.Root == "" {
		return found, nil
	}
	folders, err := os.ReadDir(f.Root)
	if err != nil {
		return nil, fmt.Errorf("list the projects: %w", err)
	}
	for _, folder := range folders {
		if !folder.IsDir() || len(f.Only) > 0 && !slices.Contains(f.Only, folder.Name()) {
			continue
		}
		if file, at := lastHandoff(filepath.Join(f.Root, folder.Name())); file != "" {
			found = append(found, Project{Name: folder.Name(), Folder: filepath.Join(f.Root, folder.Name()), Handoff: file, HandoffAt: at})
		}
	}
	slices.SortStableFunc(found, func(a, b Project) int { return b.HandoffAt.Compare(a.HandoffAt) })
	return found, nil
}

func lastHandoff(folder string) (file string, at time.Time) {
	for _, place := range []string{"backups", "."} {
		entries, err := os.ReadDir(filepath.Join(folder, place))
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.Type().IsRegular() || !strings.HasPrefix(entry.Name(), "HANDOFF") || filepath.Ext(entry.Name()) != ".md" {
				continue
			}
			info, err := entry.Info()
			if err != nil {
				continue
			}
			if info.ModTime().After(at) {
				file, at = filepath.ToSlash(filepath.Join(place, entry.Name())), info.ModTime()
			}
		}
	}
	return file, at
}

// Some projects keep their notes beside their repositories.
func repositoriesOf(folder string) []Repository {
	if checkout := git.CheckoutAt(folder); checkout != nil {
		return []Repository{{Name: checkout.Repository, Branch: checkout.Branch}}
	}
	found := []Repository{}
	entries, err := os.ReadDir(folder)
	if err != nil {
		return found
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if checkout := git.CheckoutAt(filepath.Join(folder, entry.Name())); checkout != nil {
			found = append(found, Repository{Folder: entry.Name(), Name: checkout.Repository, Branch: checkout.Branch})
		}
	}
	return found
}

func unpushed(ctx context.Context, folder string) *int {
	ctx, cancel := context.WithTimeout(ctx, gitLimit)
	defer cancel()
	answer, err := git.Output(ctx, folder, "rev-list", "--count", "@{upstream}..HEAD")
	if err != nil {
		return nil
	}
	count, err := strconv.Atoi(answer)
	if err != nil {
		return nil
	}
	return &count
}
