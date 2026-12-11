// Package impl implements the command-line runner for the skillweb localhost server.
package impl

import (
	"context"
	"flag"
	"fmt"
	"io"

	"example.com/llm/skill-manager/scripts/skillweb"
)

// Run parses CLI flags and runs the Skill Manager web server using a background context.
func Run(r io.Reader, out io.Writer, errOut io.Writer, args []string) int {
	return RunContext(context.Background(), r, out, errOut, args)
}

// RunContext parses CLI flags, serves the Skill Manager UI until ctx cancels, and returns a Unix exit code.
func RunContext(ctx context.Context, _ io.Reader, out io.Writer, errOut io.Writer, args []string) int {
	fs := flag.NewFlagSet("skillweb", flag.ContinueOnError)
	fs.SetOutput(errOut)
	root := fs.String("root", ".", "LLM2 framework root directory")
	addr := fs.String("addr", "", "Loopback listen address (overrides -port)")
	port := fs.Int("port", 8787, "Loopback listen port on 127.0.0.1")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	listenAddr := *addr
	if listenAddr == "" {
		listenAddr = fmt.Sprintf("127.0.0.1:%d", *port)
	}
	err := skillweb.Serve(ctx, skillweb.Config{
		RootDir: *root,
		Addr:    listenAddr,
		Out:     out,
	})
	if err != nil {
		_, _ = fmt.Fprintln(errOut, err)
		return 1
	}
	return 0
}
