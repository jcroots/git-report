package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

func cmdGenerate(args []string) error {
	fs := flag.NewFlagSet("generate", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	var (
		configPath string
		outputPath string
		sinceStr   string
		untilStr   string
		authorFlag multiString
	)

	fs.StringVar(&configPath, "config", "", "Path to YAML config file (required)")
	fs.StringVar(&outputPath, "output", "", "Output file path (default: stdout)")
	fs.StringVar(&sinceStr, "since", "", "Include commits at or after this date (RFC 3339 or YYYY-MM-DD)")
	fs.StringVar(&untilStr, "until", "", "Include commits at or before this date (RFC 3339 or YYYY-MM-DD)")
	fs.Var(&authorFlag, "author", "Author email filter (repeatable or comma-separated)")

	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("invalid flags: %w", err)
	}

	if configPath == "" {
		fs.Usage()
		return fmt.Errorf("--config is required")
	}

	// Parse date filters.
	var since, until *time.Time

	if sinceStr != "" {
		t, err := parseDate(sinceStr, true)
		if err != nil {
			return err
		}
		since = &t
	}
	if untilStr != "" {
		t, err := parseDate(untilStr, false)
		if err != nil {
			return err
		}
		until = &t
	}

	// Load and validate config.
	cfg, absConfigPath, err := loadConfig(configPath)
	if err != nil {
		return err
	}

	// Resolve author list.
	authors, err := resolveAuthors(cfg.Authors, authorFlag.values())
	if err != nil {
		return err
	}

	// Resolve and validate repo paths.
	repoPaths, err := resolveRepoPaths(cfg, absConfigPath)
	if err != nil {
		return err
	}

	// Check git is available.
	if err := checkGitAvailable(); err != nil {
		return err
	}

	// Build the report.
	report := Report{
		Meta: ReportMeta{
			GeneratedAt: time.Now().UTC(),
			ConfigFile:  absConfigPath,
			Filters: ReportFilters{
				Authors: authors,
				Since:   since,
				Until:   until,
			},
		},
		Repositories: make([]RepoReport, 0, len(repoPaths)),
	}

	for _, repoPath := range repoPaths {
		commits, err := extractCommits(repoPath, authors, since, until)
		if err != nil {
			return err
		}

		if commits == nil {
			commits = []Commit{}
		}

		report.Repositories = append(report.Repositories, RepoReport{
			Name:        repoName(repoPath),
			Path:        repoPath,
			CommitCount: len(commits),
			Commits:     commits,
		})
	}

	// Serialise.
	out, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to serialise report: %w", err)
	}
	out = append(out, '\n')

	// Write output.
	return writeOutput(outputPath, out)
}

// writeOutput writes data to a file or stdout.
func writeOutput(path string, data []byte) error {
	var w io.Writer

	if path == "" {
		w = os.Stdout
	} else {
		f, err := os.Create(path)
		if err != nil {
			return fmt.Errorf("cannot write output file %q: %w", path, err)
		}
		defer f.Close()
		w = f
	}

	_, err := w.Write(data)
	return err
}

// multiString is a flag.Value that collects repeated --author flags
// and also handles comma-separated values.
type multiString struct {
	vals []string
}

func (m *multiString) String() string {
	return strings.Join(m.vals, ",")
}

func (m *multiString) Set(s string) error {
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			m.vals = append(m.vals, part)
		}
	}
	return nil
}

func (m *multiString) values() []string {
	return m.vals
}
