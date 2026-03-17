package main

// yamlConfig is a minimal parser for the specific config YAML structure.
// It avoids any external dependency. It supports only the schema used by
// git-report:
//
//	authors:
//	  - email: "..."
//	repositories:
//	  - path: "..."
//
// It does not attempt to be a general-purpose YAML parser.

import (
	"bufio"
	"fmt"
	"strings"
)

type yamlSection int

const (
	sectionNone yamlSection = iota
	sectionAuthors
	sectionRepositories
)

// parseConfig parses the raw YAML bytes into a Config struct.
func parseConfig(data []byte) (*Config, error) {
	cfg := &Config{}
	section := sectionNone

	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		raw := scanner.Text()

		// Strip inline comments (outside of quoted values).
		line := stripComment(raw)

		// Skip blank lines.
		if strings.TrimSpace(line) == "" {
			continue
		}

		indent := countIndent(line)
		trimmed := strings.TrimSpace(line)

		// Top-level keys (indent == 0).
		if indent == 0 {
			switch {
			case trimmed == "authors:" || strings.HasPrefix(trimmed, "authors:"):
				section = sectionAuthors
			case trimmed == "repositories:" || strings.HasPrefix(trimmed, "repositories:"):
				section = sectionRepositories
			default:
				// Unknown top-level key — ignore.
				section = sectionNone
			}
			continue
		}

		// List items (start with "- ").
		if strings.HasPrefix(trimmed, "- ") {
			rest := strings.TrimPrefix(trimmed, "- ")

			switch section {
			case sectionAuthors:
				email, err := extractValue(rest, "email")
				if err != nil {
					return nil, fmt.Errorf("line %d: %w", lineNum, err)
				}
				cfg.Authors = append(cfg.Authors, AuthorEntry{Email: email})

			case sectionRepositories:
				path, err := extractValue(rest, "path")
				if err != nil {
					return nil, fmt.Errorf("line %d: %w", lineNum, err)
				}
				cfg.Repositories = append(cfg.Repositories, RepoEntry{Path: path})
			}
			continue
		}

		// Nested key: value lines under a list item (e.g. multi-line list style).
		// Handle   email: "..." or   path: "..." with deeper indent.
		if indent >= 4 {
			switch section {
			case sectionAuthors:
				if strings.HasPrefix(trimmed, "email:") {
					email := extractInlineValue(trimmed, "email")
					if len(cfg.Authors) == 0 {
						cfg.Authors = append(cfg.Authors, AuthorEntry{Email: email})
					} else {
						cfg.Authors[len(cfg.Authors)-1].Email = email
					}
				}
			case sectionRepositories:
				if strings.HasPrefix(trimmed, "path:") {
					path := extractInlineValue(trimmed, "path")
					if len(cfg.Repositories) == 0 {
						cfg.Repositories = append(cfg.Repositories, RepoEntry{Path: path})
					} else {
						cfg.Repositories[len(cfg.Repositories)-1].Path = path
					}
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading config: %w", err)
	}

	return cfg, nil
}

// extractValue parses "key: value" from a string, returning the unquoted value.
func extractValue(s, key string) (string, error) {
	prefix := key + ":"
	if !strings.HasPrefix(s, prefix) {
		return "", fmt.Errorf("expected %q key, got: %q", key, s)
	}
	return unquote(strings.TrimSpace(strings.TrimPrefix(s, prefix))), nil
}

// extractInlineValue parses "key: value" and returns the unquoted value.
func extractInlineValue(s, key string) string {
	prefix := key + ":"
	return unquote(strings.TrimSpace(strings.TrimPrefix(s, prefix)))
}

// unquote strips surrounding single or double quotes from a string.
func unquote(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') ||
			(s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

// countIndent returns the number of leading spaces.
func countIndent(s string) int {
	count := 0
	for _, c := range s {
		if c == ' ' {
			count++
		} else {
			break
		}
	}
	return count
}

// stripComment removes an inline # comment, but not inside quoted strings.
func stripComment(s string) string {
	inSingle := false
	inDouble := false
	for i, c := range s {
		switch c {
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle {
				inDouble = !inDouble
			}
		case '#':
			if !inSingle && !inDouble {
				return s[:i]
			}
		}
	}
	return s
}
