package main

import (
	"fmt"
	"os"
)

const usage = `git-report — generate and render git commit reports

Usage:
  git-report generate --config <path> [flags]   Extract commits and write a JSON report
  git-report render --format <fmt> [flags] <report.json>   Render a JSON report

Run 'git-report <subcommand> --help' for subcommand flags.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(1)
	}

	subcommand := os.Args[1]
	args := os.Args[2:]

	var err error
	switch subcommand {
	case "generate":
		err = cmdGenerate(args)
	case "render":
		err = cmdRender(args)
	case "--help", "-h", "help":
		fmt.Fprint(os.Stderr, usage)
		os.Exit(0)
	default:
		fmt.Fprintf(os.Stderr, "unknown subcommand %q\n\n%s", subcommand, usage)
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", err)
		os.Exit(1)
	}
}
