//go:build ignore

// Package main runs the extractapi command-line tool for extracting Go API tables.
package main

import (
	"io"
	"os"

	"example.com/llm/doc-generator/scripts/cmd/extractapi"
)

func main() {
	os.Exit(extractapi.Run(pipedStdin(), os.Stdout, os.Stderr, os.Args[1:]))
}

func pipedStdin() io.Reader {
	info, err := os.Stdin.Stat()
	if err != nil || (info.Mode()&os.ModeCharDevice) != 0 {
		return nil
	}
	return os.Stdin
}
