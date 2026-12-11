// Package extractapi exposes the CLI runner API for the extractapi command.
package extractapi

import (
	"io"

	"example.com/llm/doc-generator/scripts/cmd/extractapi/impl"
)

// Run executes the extractapi CLI workflow using the provided streams and arguments.
var Run func(r io.Reader, out io.Writer, errOut io.Writer, args []string) int = impl.Run
