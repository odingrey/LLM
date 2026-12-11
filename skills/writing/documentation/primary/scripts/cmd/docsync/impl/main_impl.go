// Package impl implements the command-line runner for docsync.
package impl

import (
	"flag"
	"fmt"
	"io"

	"example.com/llm/doc-generator/scripts/docsync"
)

// Run parses CLI arguments, runs docsync.Sync, and returns an exit code.
func Run(r io.Reader, out io.Writer, errOut io.Writer, args []string) int {
	cfg, err := parseFlags(errOut, args)
	if err != nil {
		return 2
	}
	rep, err := docsync.Sync(r, out, cfg)
	if err != nil {
		_, _ = fmt.Fprintln(errOut, err)
		return 1
	}
	if !rep.Valid {
		return 1
	}
	return 0
}

func parseFlags(errOut io.Writer, args []string) (docsync.Config, error) {
	fs := flag.NewFlagSet("docsync", flag.ContinueOnError)
	fs.SetOutput(errOut)
	root := fs.String("root", ".", "Framework root directory to mirror into <root>/docs/")
	checkOnly := fs.Bool("check", false, "Audit existing docs without writing")
	if err := fs.Parse(args); err != nil {
		return docsync.Config{}, err
	}
	return docsync.Config{
		RootDir:   *root,
		CheckOnly: *checkOnly,
	}, nil
}
