package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

var supportedFormats = []string{"markdown"}

func cmdRender(args []string) error {
	fs := flag.NewFlagSet("render", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	var (
		format     string
		outputPath string
	)

	fs.StringVar(&format, "format", "", fmt.Sprintf("Output format (required). Supported: %s", strings.Join(supportedFormats, ", ")))
	fs.StringVar(&outputPath, "output", "", "Output file path (default: stdout)")

	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("invalid flags: %w", err)
	}

	if format == "" {
		fs.Usage()
		return fmt.Errorf("--format is required. Supported formats: %s", strings.Join(supportedFormats, ", "))
	}

	remaining := fs.Args()
	if len(remaining) == 0 {
		fs.Usage()
		return fmt.Errorf("report file argument is required")
	}
	reportPath := remaining[0]

	// Validate format.
	switch format {
	case "markdown":
		// ok
	default:
		return fmt.Errorf("unknown format %q. Supported formats: %s", format, strings.Join(supportedFormats, ", "))
	}

	// Load report.
	report, err := loadReport(reportPath)
	if err != nil {
		return err
	}

	// Render.
	var rendered string
	switch format {
	case "markdown":
		rendered = renderMarkdown(report)
	}

	return writeOutput(outputPath, []byte(rendered))
}

func loadReport(path string) (*Report, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read report file %q: %w", path, err)
	}

	var report Report
	if err := json.Unmarshal(data, &report); err != nil {
		return nil, fmt.Errorf("cannot parse report file %q: %w", path, err)
	}

	return &report, nil
}

func renderMarkdown(r *Report) string {
	var sb strings.Builder

	sb.WriteString("# Git Report\n\n")

	// Header metadata.
	sb.WriteString(fmt.Sprintf("**Generated:** %s\n", r.Meta.GeneratedAt.UTC().Format("2006-01-02 15:04:05 UTC")))
	sb.WriteString(fmt.Sprintf("**Authors:** %s\n", strings.Join(r.Meta.Filters.Authors, ", ")))
	sb.WriteString(fmt.Sprintf("**Since:** %s\n", formatOptionalDate(r.Meta.Filters.Since)))
	sb.WriteString(fmt.Sprintf("**Until:** %s\n", formatOptionalDate(r.Meta.Filters.Until)))

	for _, repo := range r.Repositories {
		sb.WriteString("\n---\n\n")
		sb.WriteString(fmt.Sprintf("## %s\n\n", repo.Name))
		sb.WriteString(fmt.Sprintf("`%s`\n\n", repo.Path))

		if repo.CommitCount == 0 {
			sb.WriteString("_No commits found._\n")
			continue
		}

		sb.WriteString("| Date | Hash | Author | Subject |\n")
		sb.WriteString("|---|---|---|---|\n")

		for _, c := range repo.Commits {
			date := c.Date.UTC().Format("2006-01-02")
			subject := strings.ReplaceAll(c.Subject, "|", `\|`)
			sb.WriteString(fmt.Sprintf("| %s | %s | %s | %s |\n",
				date, c.ShortHash, c.AuthorName, subject))
		}
	}

	sb.WriteString("\n---\n")

	return sb.String()
}

func formatOptionalDate(t *time.Time) string {
	if t == nil {
		return "—"
	}
	return t.UTC().Format("2006-01-02")
}
