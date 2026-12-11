// Package impl implements the command-line runner for skillinit.
package impl

import (
	"flag"
	"fmt"
	"io"

	"example.com/llm/skill-creator/scripts/skillinit"
)

// Run parses CLI flags, executes skillinit.Scaffold, and returns an exit code.
func Run(r io.Reader, out io.Writer, errOut io.Writer, args []string) int {
	spec, err := parseFlags(errOut, args)
	if err != nil {
		return 2
	}
	if _, err := skillinit.Scaffold(r, out, spec); err != nil {
		_, _ = fmt.Fprintln(errOut, err)
		return 1
	}
	return 0
}

func parseFlags(errOut io.Writer, args []string) (skillinit.Spec, error) {
	fs := flag.NewFlagSet("skillinit", flag.ContinueOnError)
	fs.SetOutput(errOut)
	root := fs.String("root", ".", "Root framework directory")
	name := fs.String("name", "", "Skill name (lowercase hyphenated)")
	activation := fs.String("activation", "on-demand", "Skill activation (on-demand or always-on)")
	category := fs.String("category", "", "Top-level category for on-demand skills")
	subcategory := fs.String("subcategory", "", "Subcategory for on-demand skills")
	variant := fs.String("variant", "primary", "Variant folder name for on-demand skills")
	desc := fs.String("desc", "", "Skill description")
	task := fs.String("task", "", "Task trigger description for skills.json registration")
	mod := fs.String("module", "", "Optional Go module path for scripts")
	withScripts := fs.Bool("with-scripts", true, "Create starter scripts/go.mod directory")
	if err := fs.Parse(args); err != nil {
		return skillinit.Spec{}, err
	}
	return skillinit.Spec{
		RootDir: *root, Name: *name, Activation: *activation,
		Category: *category, Subcategory: *subcategory, Variant: *variant,
		Description: *desc, Task: *task, ModulePath: *mod, WithScripts: withScripts,
	}, nil
}
