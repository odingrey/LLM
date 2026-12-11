# agentstree.go

## Overview

Declares the public API types and entrypoints for the agentstree package.

## Source Reference

- [View Source File](../../../../../../../skills/meta/skill-writing/primary/scripts/agentstree/agentstree.go)

## API Overview

| API Call | Description |
| --- | --- |
| RootNavigationNotice | RootNavigationNotice is the mandatory navigation statement required in the root AGENTS.md. |
| Config | Config defines the parameters for synchronizing AGENTS.md files across a root folder. |
| FolderNode | FolderNode describes a single folder and all recursive subfolders beneath it. |
| Sync | Sync walks RootDir, reads optional JSON folder descriptions from r, generates AGENTS.md in RootDir and every non-hidden subfolder, and writes a JSON summary to w. |
| RenderAgentsMarkdown | RenderAgentsMarkdown formats the AGENTS.md content for a single FolderNode. |
