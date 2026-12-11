//go:build ignore

// Package main provides the codelint CLI entrypoint auditing Go scripts against the 8 enterprise code-generator rules.
package main

import (
	"io"
	"os"

	"example.com/llm/code-generator/scripts/cmd/codelint"
)

func main() {
	os.Exit(codelint.Run(pipedStdin(), os.Stdout, os.Stderr, os.Args[1:]))
}

func pipedStdin() io.Reader {
	info, err := os.Stdin.Stat()
	if err != nil || (info.Mode()&os.ModeCharDevice) != 0 {
		return nil
	}
	return os.Stdin
}
