// Package skillaudit provides the public API for auditing an LLM2 framework tree
// against root hub, manifest, subcategory, frontmatter, Go script, and AGENTS.md rules.
package skillaudit

import (
	"io"

	"example.com/llm/skill-creator/scripts/skillaudit/impl"
)

// Config defines the parameters for auditing an LLM2 root directory.
type Config = impl.Config

// Report contains the findings from auditing an LLM2 directory tree.
type Report = impl.Report

// Audit scans the configured RootDir, checks root hub, skills.json, subcategory
// invariants, YAML frontmatter, Go scripts, and AGENTS.md hierarchy, writes a
// JSON Report to w, and returns the Report.
var Audit func(r io.Reader, w io.Writer, cfg Config) (Report, error) = impl.Audit
