// Package skillinstall exposes the CLI runner API for the skillinstall command.
package skillinstall

import (
	"io"

	"example.com/llm/skill-manager/scripts/cmd/skillinstall/impl"
)

// Run executes the skillinstall CLI workflow using the provided streams and arguments.
var Run func(r io.Reader, out io.Writer, errOut io.Writer, args []string) int = impl.Run
