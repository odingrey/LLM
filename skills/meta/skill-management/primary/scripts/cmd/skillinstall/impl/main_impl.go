// Package impl implements the command-line runner for the skillinstall multi-flavor installer.
package impl

import (
	"flag"
	"fmt"
	"io"

	"example.com/llm/skill-manager/scripts/skillinstall"
)

// Run parses CLI flags, executes skillinstall.Install, and returns a Unix exit code.
func Run(r io.Reader, out io.Writer, errOut io.Writer, args []string) int {
	fs := flag.NewFlagSet("skillinstall", flag.ContinueOnError)
	fs.SetOutput(errOut)
	var cfg skillinstall.Config
	fs.StringVar(&cfg.RootDir, "root", ".", "LLM2 framework root directory")
	fs.StringVar(&cfg.HomeDir, "home", "", "Override home directory (defaults to current user home)")
	fs.StringVar(&cfg.Target, "target", "auto", "Target flavor: auto, all, antigravity, claude, cursor")
	fs.BoolVar(&cfg.Uninstall, "uninstall", false, "Remove installed llm-bridge drop-in rule files")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if _, err := skillinstall.Install(r, out, cfg); err != nil {
		_, _ = fmt.Fprintln(errOut, err)
		return 1
	}
	return 0
}
