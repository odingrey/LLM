// Package impl implements the command-line runner for scaffoldpkg.
package impl

import (
	"flag"
	"fmt"
	"io"

	"example.com/llm/code-generator/scripts/scaffoldpkg"
)

// Run parses CLI arguments, executes scaffoldpkg.Scaffold, and returns an exit code.
func Run(r io.Reader, out io.Writer, errOut io.Writer, args []string) int {
	fs := flag.NewFlagSet("scaffoldpkg", flag.ContinueOnError)
	fs.SetOutput(errOut)
	scriptsDir := fs.String("scripts", ".", "Path to scripts/ directory")
	mod := fs.String("module", "", "Go module path (e.g. example.com/llm/my-skill/scripts)")
	pkg := fs.String("pkg", "", "Package name")
	fn := fs.String("func", "Process", "Exported function name")
	summary := fs.String("summary", "", "Short package summary")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	_, err := scaffoldpkg.Scaffold(r, out, scaffoldpkg.Spec{
		ScriptsDir: *scriptsDir,
		ModulePath: *mod,
		PkgName:    *pkg,
		FuncName:   *fn,
		Summary:    *summary,
	})
	if err != nil {
		_, _ = fmt.Fprintln(errOut, err)
		return 1
	}
	return 0
}
