package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// loadConfig reads and parses the YAML config file.
// Returns the config, the resolved absolute path to the config file, and any error.
func loadConfig(cfgPath string) (*Config, string, error) {
	absPath, err := filepath.Abs(cfgPath)
	if err != nil {
		return nil, "", fmt.Errorf("cannot resolve config path %q: %w", cfgPath, err)
	}

	data, err := os.ReadFile(absPath)
	if err != nil {
		return nil, "", fmt.Errorf("cannot read config file %q: %w", absPath, err)
	}

	cfg, err := parseConfig(data)
	if err != nil {
		return nil, "", fmt.Errorf("cannot parse config file %q: %w", absPath, err)
	}

	return cfg, absPath, nil
}

// resolveRepoPaths resolves all repository paths relative to the config file's
// directory, validates they exist and are git repos, and checks for duplicates.
// Returns a slice of resolved absolute paths in config order.
func resolveRepoPaths(cfg *Config, configAbsPath string) ([]string, error) {
	if len(cfg.Repositories) == 0 {
		return nil, fmt.Errorf("no repositories defined in config")
	}

	configDir := filepath.Dir(configAbsPath)
	seen := make(map[string]bool)
	resolved := make([]string, 0, len(cfg.Repositories))

	for _, repo := range cfg.Repositories {
		if repo.Path == "" {
			return nil, fmt.Errorf("repository entry has empty path")
		}

		var absRepoPath string
		if filepath.IsAbs(repo.Path) {
			absRepoPath = filepath.Clean(repo.Path)
		} else {
			absRepoPath = filepath.Clean(filepath.Join(configDir, repo.Path))
		}

		if seen[absRepoPath] {
			return nil, fmt.Errorf("duplicate repository path: %q", absRepoPath)
		}
		seen[absRepoPath] = true

		if err := validateGitRepo(absRepoPath); err != nil {
			return nil, err
		}

		resolved = append(resolved, absRepoPath)
	}

	return resolved, nil
}

// validateGitRepo checks that a path exists and contains a git repository.
func validateGitRepo(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("repository path does not exist: %q", path)
		}
		return fmt.Errorf("cannot access repository path %q: %w", path, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("repository path is not a directory: %q", path)
	}

	// Check for .git directory (standard repo) or HEAD file (bare repo).
	gitDir := filepath.Join(path, ".git")
	headFile := filepath.Join(path, "HEAD")

	_, errGit := os.Stat(gitDir)
	_, errHead := os.Stat(headFile)

	if errGit != nil && errHead != nil {
		return fmt.Errorf("not a git repository: %q", path)
	}

	return nil
}

// resolveAuthors returns the active author email list applying CLI-override logic.
// CLI emails replace config emails when provided.
func resolveAuthors(cfgAuthors []AuthorEntry, cliAuthors []string) ([]string, error) {
	var emails []string

	if len(cliAuthors) > 0 {
		emails = cliAuthors
	} else {
		for _, a := range cfgAuthors {
			if strings.TrimSpace(a.Email) != "" {
				emails = append(emails, a.Email)
			}
		}
	}

	if len(emails) == 0 {
		return nil, fmt.Errorf("at least one author email must be specified (use --author or set authors in config)")
	}

	// Normalise to lowercase.
	for i, e := range emails {
		emails[i] = strings.ToLower(strings.TrimSpace(e))
	}

	return emails, nil
}
