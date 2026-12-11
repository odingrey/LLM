// Package codelint exposes the CLI runner API for the codelint command.
package codelint

import (
	"io"

	"example.com/llm/code-generator/scripts/cmd/codelint/impl"
)

// Run executes the codelint CLI workflow using the provided streams and arguments.
var Run func(r io.Reader, out io.Writer, errOut io.Writer, args []string) int = impl.Run
