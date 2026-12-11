// Package agentstree exposes the CLI runner API for the agentstree command.
package agentstree

import (
	"io"

	"example.com/llm/skill-creator/scripts/cmd/agentstree/impl"
)

// Run executes the agentstree CLI workflow using the provided streams and arguments.
var Run func(r io.Reader, out io.Writer, errOut io.Writer, args []string) int = impl.Run
