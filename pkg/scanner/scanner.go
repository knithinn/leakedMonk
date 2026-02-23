package scanner

import (
	"context"
	"path/filepath"
	"strings"

	"github.com/sirupsen/logrus"
	"github.com/trufflesecurity/trufflehog/v3/pkg/detectors"
	"github.com/trufflesecurity/trufflehog/v3/pkg/engine"
	"github.com/trufflesecurity/trufflehog/v3/pkg/pb/detectorspb"
	"github.com/trufflesecurity/trufflehog/v3/pkg/sources"
	"github.com/yourusername/leakedMonk/pkg/config"
)

// Finding represents a single detected secret.
type Finding struct {
	// RepoURL is the URL of the repository where the secret was found.
	RepoURL string `json:"repo_url"`
	// FilePath is the relative path inside the repo.
	FilePath string `json:"file_path"`
	// DetectorName is the TruffleHog detector that triggered.
	DetectorName string `json:"detector_name"`
	// DetectorType is the numeric type of the detector.
	DetectorType detectorspb.DetectorType `json:"detector_type"`
	// Verified indicates whether TruffleHog verified the secret is active.
	Verified bool `json:"verified"`
	// RawSecret contains the matched secret value (partially redacted for display).
	RawSecret string `json:"raw_secret"`
	// DecoderName is the name of the decoder used (e.g. BASE64, PLAIN).
	DecoderName string `json:"decoder_name"`
}

// Scanner runs TruffleHog against cloned repos and filters results to AI config paths.
type Scanner struct {
	cfg *config.Config
	log *logrus.Logger
}

// New creates a new Scanner.
func New(cfg *config.Config, log *logrus.Logger) *Scanner {
	return &Scanner{cfg: cfg, log: log}
}

// isAIConfigPath returns true if the given file path is within one of the
// AI coding tool config paths that leakedMonk cares about.
func isAIConfigPath(path string) bool {
	normalised := filepath.ToSlash(strings.ToLower(path))

	for _, aiPath := range config.AIConfigPaths {
		aiPath = strings.ToLower(aiPath)

		if strings.HasSuffix(aiPath, "/") {
			// Directory prefix match
			if strings.HasPrefix(normalised, aiPath) || strings.Contains(normalised, "/"+aiPath) {
				return true
			}
		} else {
			// Exact filename match anywhere in the tree
			base := filepath.Base(normalised)
			if base == aiPath || strings.HasSuffix(normalised, "/"+aiPath) {
				return true
			}
		}
	}
	return false
}

// Scan runs TruffleHog against the given directory and returns findings that
// are in AI coding tool configuration files.
func (s *Scanner) Scan(dir, repoURL string) ([]Finding, error) {
	ctx := context.Background()

	eng, err := engine.Start(ctx,
		engine.WithConcurrency(1),
		engine.WithDecoders(detectors.DefaultDecoders()...),
		engine.WithDetectors(true, engine.DefaultDetectors()...),
	)
	if err != nil {
		return nil, err
	}

	// Point TruffleHog at the local directory via a filesystem source.
	go func() {
		defer close(eng.ChunksChan())

		fsConf := sources.FilesystemConfig{Paths: []string{dir}}
		if err := eng.ScanFileSystem(ctx, fsConf); err != nil {
			s.log.Warnf("TruffleHog scan error for %s: %v", repoURL, err)
		}
	}()

	var findings []Finding

	for result := range eng.ResultsChan() {
		if s.cfg.VerifiedOnly && !result.Verified {
			continue
		}

		// Filter to AI config paths only.
		relPath := strings.TrimPrefix(result.SourceMetadata.GetFilesystem().GetFile(), dir)
		relPath = strings.TrimPrefix(relPath, "/")

		if !isAIConfigPath(relPath) {
			s.log.Debugf("Skipping non-AI-config finding in %s", relPath)
			continue
		}

		findings = append(findings, Finding{
			RepoURL:      repoURL,
			FilePath:     relPath,
			DetectorName: result.DetectorName,
			DetectorType: result.DetectorType,
			Verified:     result.Verified,
			RawSecret:    redact(string(result.Raw)),
			DecoderName:  result.DecoderName,
		})

		s.log.Debugf("Found secret in %s (%s) detector=%s verified=%v",
			repoURL, relPath, result.DetectorName, result.Verified)
	}

	return findings, nil
}

// redact keeps the first 6 and last 4 characters of a secret and replaces
// the middle with asterisks to reduce exposure in logs / reports.
func redact(secret string) string {
	if len(secret) <= 12 {
		return strings.Repeat("*", len(secret))
	}
	return secret[:6] + strings.Repeat("*", len(secret)-10) + secret[len(secret)-4:]
}
