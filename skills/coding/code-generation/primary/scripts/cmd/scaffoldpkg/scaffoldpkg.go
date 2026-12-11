// Package scaffoldpkg exposes the CLI runner API for the scaffoldpkg command.
package scaffoldpkg

import (
	"io"

	"example.com/llm/code-generator/scripts/cmd/scaffoldpkg/impl"
)

// Run executes the scaffoldpkg CLI workflow using the provided streams and arguments.
var Run func(r io.Reader, out io.Writer, errOut io.Writer, args []string) int = impl.Run
