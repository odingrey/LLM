// Package impl implements the command-line runner for agentstree.
package impl

import (
	"flag"
	"fmt"
	"io"

	"example.com/llm/skill-creator/scripts/agentstree"
)

// Run parses CLI arguments, executes agentstree.Sync, and returns an exit code.
func Run(r io.Reader, out io.Writer, errOut io.Writer, args []string) int {
	fs := flag.NewFlagSet("agentstree", flag.ContinueOnError)
	fs.SetOutput(errOut)
	root := fs.String("root", ".", "Root framework directory to synchronize")
	dryRun := fs.Bool("dry-run", false, "Inspect folders without writing AGENTS.md files")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	_, err := agentstree.Sync(r, out, agentstree.Config{
		RootDir: *root,
		DryRun:  *dryRun,
	})
	if err != nil {
		_, _ = fmt.Fprintln(errOut, err)
		return 1
	}
	return 0
}
