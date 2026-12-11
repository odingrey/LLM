//go:build ignore

// Package main runs the docsync command-line tool for synchronizing and auditing root docs/.
package main

import (
	"io"
	"os"

	"example.com/llm/doc-generator/scripts/cmd/docsync"
)

func main() {
	os.Exit(docsync.Run(pipedStdin(), os.Stdout, os.Stderr, os.Args[1:]))
}

func pipedStdin() io.Reader {
	info, err := os.Stdin.Stat()
	if err != nil || (info.Mode()&os.ModeCharDevice) != 0 {
		return nil
	}
	return os.Stdin
}
