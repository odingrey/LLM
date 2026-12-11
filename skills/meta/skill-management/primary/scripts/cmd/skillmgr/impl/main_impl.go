// Package impl implements the command-line runner for skillmgr.
package impl

import (
	"flag"
	"fmt"
	"io"

	"example.com/llm/skill-manager/scripts/skillmgr"
)

// Run parses CLI flags, executes skillmgr.Execute, and returns a Unix exit code.
func Run(r io.Reader, out io.Writer, errOut io.Writer, args []string) int {
	req, err := parseFlags(errOut, args)
	if err != nil {
		return 2
	}
	if err := skillmgr.Execute(r, out, req); err != nil {
		_, _ = fmt.Fprintln(errOut, err)
		return 1
	}
	return 0
}

func parseFlags(errOut io.Writer, args []string) (skillmgr.Request, error) {
	fs := flag.NewFlagSet("skillmgr", flag.ContinueOnError)
	fs.SetOutput(errOut)
	var req skillmgr.Request
	fs.StringVar(&req.RootDir, "root", ".", "LLM2 framework root directory")
	fs.StringVar(&req.Action, "action", "list", "Action: list, toggle, toggle-always-on, toggle-on-demand, promote, set-task, create-subcategory, validate, reconcile, read")
	fs.StringVar(&req.Scope, "scope", "", "Toggle scope: always-on or on-demand")
	fs.StringVar(&req.Name, "name", "", "Always-on or new subcategory skill name")
	fs.StringVar(&req.Category, "category", "", "On-demand category name")
	fs.StringVar(&req.Subcategory, "subcategory", "", "On-demand subcategory name")
	fs.StringVar(&req.Variant, "variant", "", "On-demand variant folder name")
	fs.StringVar(&req.ArchiveName, "archive", "", "Optional archive folder name for promote")
	fs.StringVar(&req.Description, "desc", "", "Skill description for create-subcategory")
	fs.StringVar(&req.Task, "task", "", "Task description for set-task or create-subcategory")
	fs.StringVar(&req.Path, "path", "", "Relative file path for read")
	fs.BoolVar(&req.Enabled, "enabled", true, "Target enabled state for toggle actions")
	if err := fs.Parse(args); err != nil {
		return skillmgr.Request{}, err
	}
	return req, nil
}
