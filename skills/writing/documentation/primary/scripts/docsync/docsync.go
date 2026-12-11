// Package docsync provides the public API for generating and auditing the
// mirrored human-readable documentation tree under root docs/.
package docsync

import (
	"io"

	"example.com/llm/doc-generator/scripts/docsync/impl"
)

// Config defines the settings for synchronizing or auditing root docs/.
type Config = impl.Config

// Report summarizes synchronized files and any documentation rule violations.
type Report = impl.Report

// Sync walks RootDir, reads optional JSON file summaries from r,
// generates or validates mirrored human docs under <root>/docs/, and writes Report to w.
var Sync func(r io.Reader, w io.Writer, cfg Config) (Report, error) = impl.Sync

// DocRelPath computes the relative path inside docs/ for a given file relative to the framework root.
var DocRelPath func(relFile string) string = impl.DocRelPath
