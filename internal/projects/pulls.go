package projects

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/chrismoussounda/control-room/internal/git"
)

const (
	pullsKept = 2 * time.Minute
	// Shorter than the patience of the hub.
	pullsLimit = 12 * time.Second
	pullsQuery = `{search(query:"is:pr is:open author:@me archived:false",type:ISSUE,first:100){nodes{... on PullRequest{` +
		`number title url isDraft repository{nameWithOwner} commits(last:1){nodes{commit{statusCheckRollup{state}}}}}}}}`
)

type Pull struct {
	Repository string `json:"repository"`
	Number     int    `json:"number"`
	Title      string `json:"title"`
	URL        string `json:"url"`
	Draft      bool   `json:"draft,omitempty"`
	Checks     string `json:"checks,omitempty"`
}

type Book struct {
	Finder
	ask func(ctx context.Context) ([]byte, error)

	mu    sync.Mutex
	pulls []Pull
	read  time.Time
}

func NewBook(finder Finder) *Book { return &Book{Finder: finder, ask: askGitHub} }

func (b *Book) Pulls(ctx context.Context) ([]Pull, error) {
	shown, err := b.find()
	if err != nil {
		return nil, err
	}
	names := map[string]bool{}
	for _, project := range shown {
		for _, repository := range repositoriesOf(project.Folder) {
			names[repository.Name] = true
		}
	}
	if len(names) == 0 {
		return []Pull{}, nil
	}
	all, err := b.all(ctx)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(slices.Clone(all), func(p Pull) bool { return !names[p.Repository] }), nil
}

func (b *Book) all(ctx context.Context) ([]Pull, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.read.IsZero() && time.Since(b.read) < pullsKept {
		return b.pulls, nil
	}
	ctx, cancel := context.WithTimeout(ctx, pullsLimit)
	defer cancel()
	answer, err := b.ask(ctx)
	if err != nil {
		return nil, fmt.Errorf("ask GitHub for the pull requests: %w", err)
	}
	pulls, err := parsePulls(answer)
	if err != nil {
		return nil, err
	}
	b.pulls, b.read = pulls, time.Now()
	return pulls, nil
}

func askGitHub(ctx context.Context) ([]byte, error) {
	command := exec.CommandContext(ctx, "gh", "api", "graphql", "-f", "query="+pullsQuery)
	git.WithoutWindow(command)
	answer, err := command.Output()
	var ended *exec.ExitError
	if errors.As(err, &ended) {
		return nil, fmt.Errorf("gh: %s", strings.TrimSpace(string(ended.Stderr)))
	}
	return answer, err
}

func parsePulls(answer []byte) ([]Pull, error) {
	var read struct {
		Data struct {
			Search struct {
				Nodes []struct {
					Number     int
					Title, URL string
					IsDraft    bool
					Repository struct{ NameWithOwner string }
					Commits    struct {
						Nodes []struct {
							Commit struct {
								StatusCheckRollup *struct{ State string }
							}
						}
					}
				}
			}
		}
	}
	if err := json.Unmarshal(answer, &read); err != nil {
		return nil, fmt.Errorf("read the pull requests: %w", err)
	}
	pulls := []Pull{}
	for _, node := range read.Data.Search.Nodes {
		pull := Pull{Repository: strings.ToLower(node.Repository.NameWithOwner), Number: node.Number, Title: node.Title, URL: node.URL, Draft: node.IsDraft}
		if commits := node.Commits.Nodes; len(commits) > 0 && commits[0].Commit.StatusCheckRollup != nil {
			pull.Checks = checksOf(commits[0].Commit.StatusCheckRollup.State)
		}
		pulls = append(pulls, pull)
	}
	return pulls, nil
}

func checksOf(state string) string {
	switch state {
	case "SUCCESS":
		return "passed"
	case "FAILURE", "ERROR":
		return "failed"
	}
	return "running"
}
