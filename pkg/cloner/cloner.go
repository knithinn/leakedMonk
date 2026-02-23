package cloner

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/sirupsen/logrus"
	"github.com/yourusername/leakedMonk/pkg/config"
)

// Cloner handles cloning and cleanup of git repositories.
type Cloner struct {
	cfg *config.Config
	log *logrus.Logger
}

// New creates a new Cloner.
func New(cfg *config.Config, log *logrus.Logger) *Cloner {
	return &Cloner{cfg: cfg, log: log}
}

// Clone clones a git repository to a temporary directory and returns the path.
func (c *Cloner) Clone(repoURL string) (string, error) {
	tmpDir, err := os.MkdirTemp("", "leakedMonk-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp dir: %w", err)
	}

	// Use a shallow clone to keep things fast — we only care about current state,
	// not full history.
	args := []string{
		"clone",
		"--depth=1",
		"--single-branch",
		"--no-tags",
		repoURL,
		tmpDir,
	}

	cmd := exec.Command("git", args...)
	cmd.Env = append(os.Environ(),
		// Prevent interactive auth prompts from blocking the scanner.
		"GIT_TERMINAL_PROMPT=0",
		"GIT_SSH_COMMAND=ssh -o BatchMode=yes -o StrictHostKeyChecking=no",
	)

	out, err := cmd.CombinedOutput()
	if err != nil {
		_ = os.RemoveAll(tmpDir)
		return "", fmt.Errorf("git clone failed for %s: %w\n%s", repoURL, err, string(out))
	}

	c.log.Debugf("Cloned %s to %s", repoURL, tmpDir)
	return tmpDir, nil
}

// Cleanup removes the cloned repository directory.
func (c *Cloner) Cleanup(dir string) {
	if dir == "" {
		return
	}
	if err := os.RemoveAll(dir); err != nil {
		c.log.Warnf("Failed to remove temp dir %s: %v", dir, err)
	}
}
