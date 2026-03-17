# git-report — Specification

## Overview

`git-report` is a CLI tool written in Go with two subcommands:

- `generate` — reads a YAML configuration file, extracts commit metadata from
  one or more local git repositories, and writes a JSON report.
- `render` — reads a JSON report produced by `generate` and outputs a
  human-readable document in a specified format.

The tool is strictly read-only with respect to repositories; it never modifies
any repository. No external Go dependencies are used beyond the standard library
and a YAML parser. All rendering is done via plain text/string output with no
external libraries.

---

## CLI Interface

### Top-level usage

```
git-report <subcommand> [flags]
```

Running `git-report` with no subcommand prints a usage summary and exits 1.

---

### `generate` subcommand

Extracts commits from configured repositories and writes a JSON report.

```
git-report generate --config <path> [flags]
```

| Flag | Type | Required | Description |
|---|---|---|---|
| `--config` | string | yes | Path to the YAML config file |
| `--author` | []string | no | One or more author emails (repeatable). Replaces emails from config when provided |
| `--since` | string | no | Include commits at or after this date/time (RFC 3339 or `YYYY-MM-DD`) |
| `--until` | string | no | Include commits at or before this date/time (RFC 3339 or `YYYY-MM-DD`) |
| `--output` | string | no | Write JSON report to this file path. Defaults to stdout |

**Notes**

- `--author` can be repeated (`--author a@x.com --author b@x.com`) or
  comma-separated (`--author a@x.com,b@x.com`); both forms are accepted.
- If `--since` / `--until` are omitted, the full commit history is included.
- When `--output` is not set, the JSON report is written to stdout.

---

### `render` subcommand

Reads a JSON report and renders it in the specified format.

```
git-report render --format <format> [--output <path>] <report.json>
```

| Flag / Arg | Type | Required | Description |
|---|---|---|---|
| `<report.json>` | positional | yes | Path to the JSON report file produced by `generate` |
| `--format` | string | yes | Output format. Currently supported: `markdown` |
| `--output` | string | no | Write rendered output to this file path. Defaults to stdout |

**Notes**

- Unknown `--format` values cause exit 1 with an error listing supported formats.
- The JSON report file must be readable and valid; otherwise exit 1 with an error.

---

## Configuration File

Format: YAML. Provided explicitly via `--config`; no automatic discovery.

### Schema

```yaml
authors:
  - email: "alice@example.com"
  - email: "bob@example.com"

repositories:
  - path: "/absolute/path/to/repo"
  - path: "../relative/path/to/repo"
  - path: "relative/to/config/file/repo"
```

### Field definitions

**`authors`** (required, non-empty list)  
Global list of author emails to filter by. Applied to all repositories.
At least one email must be provided either here or via `--author` CLI flag.

**`repositories`** (required, non-empty list)  
Each entry has a single `path` field. Paths may be absolute or relative.
Relative paths are resolved relative to the directory containing the config file,
not the working directory of the process.

### Validation rules

- At least one repository must be listed.
- Each `path` must point to an existing directory containing a valid git repository
  (i.e. a `.git` directory or a bare repo). The tool exits with an error if any
  path fails this check.
- Duplicate repository paths are not allowed. Paths are compared after resolving
  to absolute form. The tool exits with an error identifying the duplicate.

---

## Author Filtering Logic

1. If `--author` CLI flags are provided, use that list as the active email filter
   and ignore any `authors` entries in the config file.
2. Otherwise, use the `authors` list from the config file.
3. If the resulting active list is empty (neither source provided emails), exit 1
   with an error. At least one author email must be specified.
4. Email matching is case-insensitive.

---

## Date Filtering Logic

- `--since` and `--until` are both optional and independent.
- A commit is included if its author date satisfies all active constraints:
  - `commit.date >= since` (when `--since` is set)
  - `commit.date <= until` (when `--until` is set)
- When a date-only value (`YYYY-MM-DD`) is given:
  - `--since` is interpreted as the start of that day (`00:00:00 UTC`)
  - `--until` is interpreted as the end of that day (`23:59:59 UTC`)

---

## Commit Extraction

The tool shells out to the `git` binary to read repository history. No Go git
libraries are used. The `git` binary must be available in `PATH`. The minimum
required Git version is 2.x.

Commit data is extracted via `git log` with a custom `--format` string, parsing
the output directly. No other external Go dependencies are introduced beyond the
standard library and the YAML config parser.

`git log` is invoked with:

- `--format` set to a delimiter-separated string covering all required fields
- `--author` for each active email (git handles case-insensitive matching natively)
- `--after` / `--before` for date range when `--since` / `--until` are set
- Working directory set to the repository path

Per commit, the following fields are extracted:

| Field | Source |
|---|---|
| `hash` | Full 40-character SHA-1 commit hash |
| `short_hash` | First 7 characters of the hash |
| `date` | Author date, stored as RFC 3339 UTC |
| `author_name` | Author name from commit metadata |
| `author_email` | Author email from commit metadata |
| `subject` | First line of the commit message |

Commits are processed in reverse chronological order (newest first) within each
repository.

No diff stats, file lists, or commit bodies are extracted.

---

## JSON Report Format

```jsonc
{
  "meta": {
    "generated_at": "2024-11-01T12:00:00Z",   // RFC 3339 UTC timestamp
    "config_file": "/path/to/config.yaml",      // resolved absolute path
    "filters": {
      "authors": ["alice@example.com"],          // active email filter; always non-empty
      "since": "2024-01-01T00:00:00Z",           // null if not set
      "until": "2024-11-01T23:59:59Z"            // null if not set
    }
  },
  "repositories": [
    {
      "name": "my-repo",                         // directory name of the repo
      "path": "/resolved/absolute/path",         // resolved absolute path
      "commit_count": 3,                         // number of commits after filtering
      "commits": [
        {
          "hash": "a1b2c3d4e5f6...",
          "short_hash": "a1b2c3d",
          "date": "2024-10-15T09:23:00Z",
          "author_name": "Alice",
          "author_email": "alice@example.com",
          "subject": "fix: correct off-by-one in parser"
        }
      ]
    }
  ]
}
```

### Notes

- `repositories` preserves the order in which repos appear in the config file.
- If a repository has no commits matching the filters, it is still included in
  the output with `commit_count: 0` and an empty `commits` array.
- `meta.filters.authors` reflects the active filter list (post-CLI-override
  resolution), not necessarily what is in the config file. It is always non-empty.
- All timestamps in the report are UTC.

---

## Markdown Rendering (`render --format markdown`)

The markdown renderer reads a JSON report and produces a plain-text Markdown
document. No external libraries are used; output is constructed via string
formatting in Go.

### Document structure

```
# Git Report

**Generated:** <generated_at, formatted as YYYY-MM-DD HH:MM:SS UTC>
**Authors:** <comma-separated list of filtered emails>
**Since:** <date, or "—" if not set>
**Until:** <date, or "—" if not set>

---

## <repo name>

`<repo path>`

_No commits found._   <- when commit_count is 0

OR

| Date | Hash | Author | Subject |
|---|---|---|---|
| 2024-10-15 | a1b2c3d | Alice | fix: correct off-by-one in parser |

---

## <next repo name>
...
```

### Formatting rules

- `generated_at` is rendered as `YYYY-MM-DD HH:MM:SS UTC` (not RFC 3339).
- `since` / `until` in the header are rendered as `YYYY-MM-DD` when set, `—`
  when null.
- Each repository gets a level-2 heading using its `name`.
- The repo `path` is rendered as inline code beneath the heading.
- Commits are rendered as a Markdown table, one row per commit, columns:
  `Date`, `Hash`, `Author`, `Subject`.
- `Date` column shows `YYYY-MM-DD` (date part of the commit timestamp only).
- `Hash` column shows `short_hash`.
- `Author` column shows `author_name`.
- `Subject` column shows the full subject line. Pipe characters (`|`) within
  the subject are escaped as `\|` to avoid breaking the table.
- Repositories are separated by a horizontal rule (`---`).
- A trailing horizontal rule is added after the last repository.

---

## Error Handling

| Condition | Behaviour |
|---|---|
| No subcommand provided | Exit 1 with usage summary |
| Unknown subcommand | Exit 1 with error message |
| `generate --config` not provided | Exit 1 with usage message |
| Config file not found or unreadable | Exit 1 with error message |
| Config file fails YAML parsing | Exit 1 with error message |
| No repositories defined in config | Exit 1 with error message |
| No author emails provided (config or CLI) | Exit 1 with error message |
| Duplicate repository path detected (after resolving to absolute) | Exit 1 with error message identifying the path |
| A repository path does not exist or is not a git repo | Exit 1 with error message identifying the path |
| `--since` / `--until` value cannot be parsed | Exit 1 with error message |
| `git` binary not found in PATH | Exit 1 with error message |
| `git log` fails for a repo | Exit 1 with error message identifying the repo |
| `render` report file not provided | Exit 1 with usage message |
| `render` report file not found or unreadable | Exit 1 with error message |
| `render` report file fails JSON parsing | Exit 1 with error message |
| `render --format` not provided or unknown | Exit 1 with error message listing supported formats |
| Output file path cannot be written (`generate` or `render`) | Exit 1 with error message |

All error messages are written to stderr. Normal output is written to stdout or
to the file specified by `--output`.

---

## Out of Scope

The following are explicitly not part of this tool:

- Cloning, fetching, or any write operation on repositories.
- Diff stats or file-level change information.
- Authentication or remote repository access.
- Automatic config file discovery (e.g. walking up the directory tree).
