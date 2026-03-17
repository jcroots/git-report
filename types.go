package main

import "time"

// Config is the structure of the YAML configuration file.
type Config struct {
	Authors      []AuthorEntry
	Repositories []RepoEntry
}

type AuthorEntry struct {
	Email string
}

type RepoEntry struct {
	Path string
}

// Report is the top-level JSON output structure.
type Report struct {
	Meta         ReportMeta   `json:"meta"`
	Repositories []RepoReport `json:"repositories"`
}

type ReportMeta struct {
	GeneratedAt time.Time     `json:"generated_at"`
	ConfigFile  string        `json:"config_file"`
	Filters     ReportFilters `json:"filters"`
}

type ReportFilters struct {
	Authors []string   `json:"authors"`
	Since   *time.Time `json:"since"`
	Until   *time.Time `json:"until"`
}

type RepoReport struct {
	Name        string   `json:"name"`
	Path        string   `json:"path"`
	CommitCount int      `json:"commit_count"`
	Commits     []Commit `json:"commits"`
}

type Commit struct {
	Hash        string    `json:"hash"`
	ShortHash   string    `json:"short_hash"`
	Date        time.Time `json:"date"`
	AuthorName  string    `json:"author_name"`
	AuthorEmail string    `json:"author_email"`
	Subject     string    `json:"subject"`
}
