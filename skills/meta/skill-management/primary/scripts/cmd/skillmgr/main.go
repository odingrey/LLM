//go:build ignore

// Package main runs the skillmgr command-line utility for managing LLM2 skills.
package main

import (
	"io"
	"os"

	"example.com/llm/skill-manager/scripts/cmd/skillmgr"
)

func main() {
	os.Exit(skillmgr.Run(pipedStdin(), os.Stdout, os.Stderr, os.Args[1:]))
}

func pipedStdin() io.Reader {
	info, err := os.Stdin.Stat()
	if err != nil || (info.Mode()&os.ModeCharDevice) != 0 {
		return nil
	}
	return os.Stdin
}
