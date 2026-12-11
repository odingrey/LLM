// Package skillaudit exposes the CLI runner API for the skillaudit command.
package skillaudit

import (
	"io"

	"example.com/llm/skill-creator/scripts/cmd/skillaudit/impl"
)

// Run executes the skillaudit CLI workflow using the provided streams and arguments.
var Run func(r io.Reader, out io.Writer, errOut io.Writer, args []string) int = impl.Run
