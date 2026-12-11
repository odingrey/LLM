// Package skillinstall provides the public API for installing and uninstalling
// standalone LLM2 bridge rule files for Antigravity, Claude Code, and Cursor.
package skillinstall

import (
	"io"

	"example.com/llm/skill-manager/scripts/skillinstall/impl"
)

// Config configures the multi-flavor drop-in rule installer.
type Config = impl.Config

// ActionResult reports the outcome for a single agent flavor.
type ActionResult = impl.ActionResult

// Report summarizes all drop-in rule files installed or removed.
type Report = impl.Report

// Install writes or removes standalone drop-in bridge rules and encodes Report to w.
var Install func(r io.Reader, w io.Writer, cfg Config) (Report, error) = impl.Install
