// Package impl implements the command-line runner for codelint.
package impl

import (
	"flag"
	"fmt"
	"io"

	"example.com/llm/code-generator/scripts/codelint"
)

// Run parses CLI arguments, executes codelint.Lint, and returns an exit code.
func Run(r io.Reader, out io.Writer, errOut io.Writer, args []string) int {
	fs := flag.NewFlagSet("codelint", flag.ContinueOnError)
	fs.SetOutput(errOut)
	scriptsDir := fs.String("scripts", ".", "Path to scripts/ directory to lint")
	rootDir := fs.String("root", "", "Optional path to repository root to verify mirrored docs under docs/")
	maxLines := fs.Int("max-lines", 35, "Maximum lines per function (SOLID check)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	rep, err := codelint.Lint(r, out, codelint.Config{
		ScriptsDir:  *scriptsDir,
		RootDir:     *rootDir,
		MaxFuncLine: *maxLines,
	})
	if err != nil {
		_, _ = fmt.Fprintln(errOut, err)
		return 1
	}
	if !rep.Valid {
		return 1
	}
	return 0
}
