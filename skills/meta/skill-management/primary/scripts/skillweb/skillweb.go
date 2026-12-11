// Package skillweb provides the public API for the localhost Skill Manager web dashboard.
package skillweb

import (
	"context"
	"net/http"

	"example.com/llm/skill-manager/scripts/skillweb/impl"
)

// Config configures the localhost Skill Manager web server.
type Config = impl.Config

// NewHandler constructs an http.Handler serving the dashboard UI and read/toggle API routes.
var NewHandler func(rootDir string) http.Handler = impl.NewHandler

// Serve binds a localhost HTTP listener, serves the Skill Manager UI, and shuts down when ctx cancels.
var Serve func(ctx context.Context, cfg Config) error = impl.Serve
