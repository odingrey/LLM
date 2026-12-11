// Package impl implements the command-line runner for extractapi.
package impl

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"example.com/llm/doc-generator/scripts/extractapi"
)

// Run parses CLI arguments, reads Go source from -file or stdin, and writes a two-column API table.
func Run(r io.Reader, out io.Writer, errOut io.Writer, args []string) int {
	fs := flag.NewFlagSet("extractapi", flag.ContinueOnError)
	fs.SetOutput(errOut)
	file := fs.String("file", "", "Optional path to Go API file (reads from stdin if empty)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	src, name, err := openInput(*file, r)
	if err != nil {
		_, _ = fmt.Fprintln(errOut, err)
		return 1
	}
	if _, err := extractapi.Extract(name, src, out); err != nil {
		_, _ = fmt.Fprintln(errOut, err)
		return 1
	}
	return 0
}

func openInput(path string, fallback io.Reader) (io.Reader, string, error) {
	if path == "" {
		if fallback == nil {
			return nil, "", errors.New("no input provided: pass -file or pipe Go source to stdin")
		}
		return fallback, "stdin.go", nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	return bytes.NewReader(data), path, nil
}
