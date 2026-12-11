//go:build ignore

// Package main runs the skillaudit CLI auditing an LLM2 directory tree against skill-creator rules.
package main

import (
	"io"
	"os"

	"example.com/llm/skill-creator/scripts/cmd/skillaudit"
)

func main() {
	os.Exit(skillaudit.Run(pipedStdin(), os.Stdout, os.Stderr, os.Args[1:]))
}

func pipedStdin() io.Reader {
	info, err := os.Stdin.Stat()
	if err != nil || (info.Mode()&os.ModeCharDevice) != 0 {
		return nil
	}
	return os.Stdin
}
