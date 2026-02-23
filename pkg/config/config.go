package config

import "fmt"

// Config holds all leakedMonk runtime configuration.
type Config struct {
	GitHubToken  string
	MaxRepos     int
	Workers      int
	JSONOutput   bool
	OutputFile   string
	VerifiedOnly bool
	Org          string
	User         string
	Verbose      bool
}

// Validate checks that the config is sensible before we start work.
func (c *Config) Validate() error {
	if c.GitHubToken == "" {
		return fmt.Errorf("GitHub token is required (--token or GITHUB_TOKEN env var)")
	}
	if c.MaxRepos <= 0 {
		return fmt.Errorf("--max-repos must be greater than 0")
	}
	if c.Workers <= 0 {
		return fmt.Errorf("--workers must be greater than 0")
	}
	if c.Org != "" && c.User != "" {
		return fmt.Errorf("--org and --user are mutually exclusive")
	}
	return nil
}

// AIConfigPaths is the list of paths / filenames leakedMonk targets.
// These are the config files emitted by popular AI coding tools.
var AIConfigPaths = []string{
	".claude/",
	".cursor/",
	".continue/",
	".codex/",
	"CLAUDE.md",
	"AGENTS.md",
	".cursorrules",
	".cursorignore",
}

// GitHubSearchQueries returns the list of GitHub code-search queries
// that discover repos likely to contain AI coding tool config files.
func (c *Config) GitHubSearchQueries() []string {
	queries := []string{
		`filename:CLAUDE.md`,
		`filename:AGENTS.md`,
		`path:.claude`,
		`path:.cursor`,
		`path:.continue`,
		`path:.codex`,
		`filename:.cursorrules`,
	}

	if c.Org != "" {
		for i, q := range queries {
			queries[i] = q + ` org:` + c.Org
		}
	} else if c.User != "" {
		for i, q := range queries {
			queries[i] = q + ` user:` + c.User
		}
	}

	return queries
}
