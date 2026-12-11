// Package skillinit provides the public API for scaffolding new LLM2 skill directories
// that conform to the skill-creator architecture and rules.
package skillinit

import (
	"io"

	"example.com/llm/skill-creator/scripts/skillinit/impl"
)

// Spec defines the attributes of a new LLM2 skill to scaffold.
type Spec = impl.Spec

// Result reports the paths and manifest registration state created during skill scaffolding.
type Result = impl.Result

// Scaffold reads optional JSON Spec overrides from r, creates the skill skeleton,
// optionally registers new on-demand primaries in skills.json, synchronizes AGENTS.md files,
// and writes Result to w.
var Scaffold func(r io.Reader, w io.Writer, spec Spec) (Result, error) = impl.Scaffold
