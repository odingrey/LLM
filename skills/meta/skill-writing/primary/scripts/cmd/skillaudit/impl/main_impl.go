// Package impl implements the command-line runner for skillaudit.
package impl

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"example.com/llm/skill-creator/scripts/skillaudit"
)

// Run parses CLI flags, executes skillaudit.Audit, and returns an exit code.
func Run(r io.Reader, out io.Writer, errOut io.Writer, args []string) int {
	fs := flag.NewFlagSet("skillaudit", flag.ContinueOnError)
	fs.SetOutput(errOut)
	root := fs.String("root", ".", "Root LLM2 framework directory to audit")
	skillsCSV := fs.String("skills", "", "Comma-separated list of skill names or paths required to have Go scripts")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	rep, err := skillaudit.Audit(r, out, skillaudit.Config{
		RootDir:        *root,
		RequiredSkills: splitCSV(*skillsCSV),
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

func splitCSV(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	var out []string
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
