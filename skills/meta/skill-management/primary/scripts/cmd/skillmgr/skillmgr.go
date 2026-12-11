// Package skillmgr exposes the CLI runner API for the skillmgr command.
package skillmgr

import (
	"io"

	"example.com/llm/skill-manager/scripts/cmd/skillmgr/impl"
)

// Run executes the skillmgr CLI workflow using the provided streams and arguments.
var Run func(r io.Reader, out io.Writer, errOut io.Writer, args []string) int = impl.Run
