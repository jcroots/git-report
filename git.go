package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	// logSeparator delimits fields within a single commit record.
	// ASCII 0x1F (unit separator) is safe to pass through exec.Command args
	// and will not appear in hashes, emails, names, or typical subjects.
	logSeparator = "\x1f"

	// logFormat produces one line per commit:
	// hash<SEP>author_name<SEP>author_email<SEP>author_date_iso_strict<SEP>subject
	logFormat = "%H\x1f%aN\x1f%aE\x1f%aI\x1f%s"
)

// checkGitAvailable verifies the git binary is present in PATH.
func checkGitAvailable() error {
	_, err := exec.LookPath("git")
	if err != nil {
		return fmt.Errorf("git binary not found in PATH")
	}
	return nil
}

// extractCommits runs git log for the given repo and returns matching commits.
func extractCommits(repoPath string, authors []string, since, until *time.Time) ([]Commit, error) {
	args := buildGitArgs(authors, since, until)

	cmd := exec.Command("git", args...)
	cmd.Dir = repoPath

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git log failed for %q: %w\n%s", repoPath, err, stderr.String())
	}

	return parseGitOutput(&stdout)
}

// buildGitArgs constructs the git log argument list.
func buildGitArgs(authors []string, since, until *time.Time) []string {
	args := []string{
		"log",
		"--format=" + logFormat,
		"--date=iso-strict",
	}

	for _, email := range authors {
		args = append(args, "--author="+email)
	}

	if since != nil {
		args = append(args, "--after="+since.UTC().Format(time.RFC3339))
	}
	if until != nil {
		args = append(args, "--before="+until.UTC().Format(time.RFC3339))
	}

	return args
}

// parseGitOutput parses the stdout of git log into a slice of Commits.
func parseGitOutput(buf *bytes.Buffer) ([]Commit, error) {
	var commits []Commit

	scanner := bufio.NewScanner(buf)
	// Increase buffer size to handle long subject lines.
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}

		parts := strings.SplitN(line, logSeparator, 5)
		if len(parts) != 5 {
			return nil, fmt.Errorf("unexpected git log output line: %q", line)
		}

		hash := strings.TrimSpace(parts[0])
		authorName := strings.TrimSpace(parts[1])
		authorEmail := strings.TrimSpace(parts[2])
		dateStr := strings.TrimSpace(parts[3])
		subject := strings.TrimSpace(parts[4])

		if len(hash) < 7 {
			return nil, fmt.Errorf("unexpected hash length in git output: %q", hash)
		}

		date, err := time.Parse(time.RFC3339, dateStr)
		if err != nil {
			// git iso-strict can include offset variants; try explicit format.
			date, err = time.Parse("2006-01-02T15:04:05-07:00", dateStr)
			if err != nil {
				return nil, fmt.Errorf("cannot parse commit date %q: %w", dateStr, err)
			}
		}

		commits = append(commits, Commit{
			Hash:        hash,
			ShortHash:   hash[:7],
			Date:        date.UTC(),
			AuthorName:  authorName,
			AuthorEmail: authorEmail,
			Subject:     subject,
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading git output: %w", err)
	}

	return commits, nil
}

// repoName returns the directory name of a resolved repo path.
func repoName(absPath string) string {
	return filepath.Base(absPath)
}
