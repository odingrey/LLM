//go:build ignore

// Package main provides the scaffoldpkg CLI entrypoint for scaffolding separated Go packages.
package main

import (
	"io"
	"os"

	"example.com/llm/code-generator/scripts/cmd/scaffoldpkg"
)

func main() {
	os.Exit(scaffoldpkg.Run(pipedStdin(), os.Stdout, os.Stderr, os.Args[1:]))
}

func pipedStdin() io.Reader {
	info, err := os.Stdin.Stat()
	if err != nil || (info.Mode()&os.ModeCharDevice) != 0 {
		return nil
	}
	return os.Stdin
}
