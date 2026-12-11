// Package codelint provides the public API for auditing Go packages against
// the code-generator rules (API/impl separation, SOLID function sizing,
// dependency boundaries, comments, and mirrored human docs).
package codelint

import (
	"io"

	"example.com/llm/code-generator/scripts/codelint/impl"
)

// Config defines the settings for running the Go code linter.
type Config = impl.Config

// Report contains the results and any rule violations discovered by Lint.
type Report = impl.Report

// Lint reads optional JSON Config overrides from r, inspects ScriptsDir,
// writes Report as JSON to w, and returns the Report.
var Lint func(r io.Reader, w io.Writer, cfg Config) (Report, error) = impl.Lint
