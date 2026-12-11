//go:build ignore

// Package main runs the skillinit CLI scaffolding a new LLM2 skill folder structure and syncing AGENTS.md.
package main

import (
	"io"
	"os"

	"example.com/llm/skill-creator/scripts/cmd/skillinit"
)

func main() {
	os.Exit(skillinit.Run(pipedStdin(), os.Stdout, os.Stderr, os.Args[1:]))
}

func pipedStdin() io.Reader {
	info, err := os.Stdin.Stat()
	if err != nil || (info.Mode()&os.ModeCharDevice) != 0 {
		return nil
	}
	return os.Stdin
}
