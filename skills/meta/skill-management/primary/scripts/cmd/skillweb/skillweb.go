// Package skillweb exposes the CLI runner API for the skillweb command.
package skillweb

import (
	"context"
	"io"

	"example.com/llm/skill-manager/scripts/cmd/skillweb/impl"
)

// Run executes the skillweb CLI workflow using the provided streams and arguments.
var Run func(r io.Reader, out io.Writer, errOut io.Writer, args []string) int = impl.Run

// RunContext executes the skillweb CLI workflow until ctx is cancelled.
var RunContext func(ctx context.Context, r io.Reader, out io.Writer, errOut io.Writer, args []string) int = impl.RunContext
