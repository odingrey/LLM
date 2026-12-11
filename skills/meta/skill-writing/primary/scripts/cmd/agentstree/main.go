//go:build ignore

// Package main runs the agentstree CLI synchronizing hierarchical AGENTS.md files across a directory tree.
package main

import (
	"io"
	"os"

	"example.com/llm/skill-creator/scripts/cmd/agentstree"
)

func main() {
	os.Exit(agentstree.Run(pipedStdin(), os.Stdout, os.Stderr, os.Args[1:]))
}

func pipedStdin() io.Reader {
	info, err := os.Stdin.Stat()
	if err != nil || (info.Mode()&os.ModeCharDevice) != 0 {
		return nil
	}
	return os.Stdin
}
