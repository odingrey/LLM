// Package skillinit exposes the CLI runner API for the skillinit command.
package skillinit

import (
	"io"

	"example.com/llm/skill-creator/scripts/cmd/skillinit/impl"
)

// Run executes the skillinit CLI workflow using the provided streams and arguments.
var Run func(r io.Reader, out io.Writer, errOut io.Writer, args []string) int = impl.Run
