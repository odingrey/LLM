// Package agentstree provides the public API for generating hierarchical
// AGENTS.md files across an LLM2 framework directory tree without API leakage.
package agentstree

import (
	"io"

	"example.com/llm/skill-creator/scripts/agentstree/impl"
)

// RootNavigationNotice is the mandatory navigation statement required in the root AGENTS.md.
const RootNavigationNotice = impl.RootNavigationNotice

// Config defines the parameters for synchronizing AGENTS.md files across a root folder.
type Config = impl.Config

// FolderNode describes a single folder and all recursive subfolders beneath it.
type FolderNode = impl.FolderNode

// Sync walks RootDir, reads optional JSON folder descriptions from r,
// generates AGENTS.md in RootDir and every non-hidden subfolder, and writes a JSON summary to w.
var Sync func(r io.Reader, w io.Writer, cfg Config) ([]FolderNode, error) = impl.Sync

// RenderAgentsMarkdown formats the AGENTS.md content for a single FolderNode.
var RenderAgentsMarkdown func(node FolderNode, descriptions map[string]string) string = impl.RenderAgentsMarkdown
