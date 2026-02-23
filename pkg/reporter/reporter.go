package reporter

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"text/tabwriter"

	"github.com/sirupsen/logrus"
	"github.com/yourusername/leakedMonk/pkg/config"
	"github.com/yourusername/leakedMonk/pkg/scanner"
)

// Reporter renders findings as a table or JSON.
type Reporter struct {
	cfg *config.Config
	log *logrus.Logger
}

// New creates a new Reporter.
func New(cfg *config.Config, log *logrus.Logger) *Reporter {
	return &Reporter{cfg: cfg, log: log}
}

// Report writes the findings to the configured output destination.
func (r *Reporter) Report(findings []scanner.Finding) error {
	var out io.Writer = os.Stdout

	if r.cfg.OutputFile != "" {
		f, err := os.Create(r.cfg.OutputFile)
		if err != nil {
			return fmt.Errorf("failed to open output file %s: %w", r.cfg.OutputFile, err)
		}
		defer f.Close()
		out = f
	}

	if r.cfg.JSONOutput {
		return r.writeJSON(out, findings)
	}
	return r.writeTable(out, findings)
}

func (r *Reporter) writeJSON(w io.Writer, findings []scanner.Finding) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(findings)
}

func (r *Reporter) writeTable(w io.Writer, findings []scanner.Finding) error {
	if len(findings) == 0 {
		fmt.Fprintln(w, "✅  No secrets found in AI coding tool configuration files.")
		return nil
	}

	fmt.Fprintf(w, "\n🐒 leakedMonk found %d secret(s)\n\n", len(findings))

	tw := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)
	fmt.Fprintln(tw, "REPOSITORY\tFILE\tDETECTOR\tVERIFIED\tSECRET (REDACTED)")
	fmt.Fprintln(tw, "----------\t----\t--------\t--------\t-----------------")

	for _, f := range findings {
		verified := "no"
		if f.Verified {
			verified = "✓ YES"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n",
			f.RepoURL,
			f.FilePath,
			f.DetectorName,
			verified,
			f.RawSecret,
		)
	}

	return tw.Flush()
}
