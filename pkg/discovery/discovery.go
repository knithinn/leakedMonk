package discovery

import (
	"context"
	"fmt"

	"github.com/google/go-github/v60/github"
	"github.com/sirupsen/logrus"
	"github.com/yourusername/leakedMonk/pkg/config"
	"golang.org/x/oauth2"
)

// Discoverer finds GitHub repositories that contain AI coding tool config files.
type Discoverer struct {
	cfg    *config.Config
	log    *logrus.Logger
	client *github.Client
}

// New creates a new Discoverer.
func New(cfg *config.Config, log *logrus.Logger) *Discoverer {
	ctx := context.Background()
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: cfg.GitHubToken})
	tc := oauth2.NewClient(ctx, ts)
	client := github.NewClient(tc)

	return &Discoverer{cfg: cfg, log: log, client: client}
}

// FindRepos searches GitHub Code Search for repos containing AI coding tool
// config files and returns a deduplicated list of clone URLs.
func (d *Discoverer) FindRepos() ([]string, error) {
	ctx := context.Background()
	seen := make(map[string]bool)
	var repos []string

	for _, query := range d.cfg.GitHubSearchQueries() {
		if len(repos) >= d.cfg.MaxRepos {
			break
		}

		d.log.Debugf("GitHub code search query: %q", query)

		opts := &github.SearchOptions{
			ListOptions: github.ListOptions{PerPage: 100},
		}

		for {
			result, resp, err := d.client.Search.Code(ctx, query, opts)
			if err != nil {
				d.log.Warnf("Search query %q failed: %v", query, err)
				break
			}

			for _, item := range result.CodeResults {
				if item.Repository == nil || item.Repository.CloneURL == nil {
					continue
				}
				cloneURL := item.Repository.GetCloneURL()
				if !seen[cloneURL] {
					seen[cloneURL] = true
					repos = append(repos, cloneURL)
					d.log.Debugf("Discovered repo: %s", cloneURL)
				}
				if len(repos) >= d.cfg.MaxRepos {
					return repos, nil
				}
			}

			if resp.NextPage == 0 {
				break
			}
			opts.Page = resp.NextPage
		}
	}

	if len(repos) == 0 {
		return nil, fmt.Errorf("no repositories found matching AI config file patterns")
	}

	return repos, nil
}
