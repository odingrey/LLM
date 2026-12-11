//go:build ignore

// Package main runs the skillinstall command-line installer for LLM2 drop-in rules.
package main

import (
	"io"
	"os"

	"example.com/llm/skill-manager/scripts/cmd/skillinstall"
)

func main() {
	os.Exit(skillinstall.Run(pipedStdin(), os.Stdout, os.Stderr, os.Args[1:]))
}

func pipedStdin() io.Reader {
	info, err := os.Stdin.Stat()
	if err != nil || (info.Mode()&os.ModeCharDevice) != 0 {
		return nil
	}
	return os.Stdin
}
