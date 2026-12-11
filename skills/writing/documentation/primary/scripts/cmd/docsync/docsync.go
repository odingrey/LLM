// Package docsync exposes the CLI runner API for the docsync command.
package docsync

import (
	"io"

	"example.com/llm/doc-generator/scripts/cmd/docsync/impl"
)

// Run executes the docsync CLI workflow using the provided streams and arguments.
var Run func(r io.Reader, out io.Writer, errOut io.Writer, args []string) int = impl.Run
