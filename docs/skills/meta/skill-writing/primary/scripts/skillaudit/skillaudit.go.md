# skillaudit.go

## Overview

Declares the public API types and entrypoints for the skillaudit package.

## Source Reference

- [View Source File](../../../../../../../skills/meta/skill-writing/primary/scripts/skillaudit/skillaudit.go)

## API Overview

| API Call | Description |
| --- | --- |
| Config | Config defines the parameters for auditing an LLM2 root directory. |
| Report | Report contains the findings from auditing an LLM2 directory tree. |
| Audit | Audit scans the configured RootDir, checks root hub, skills.json, subcategory invariants, YAML frontmatter, Go scripts, and AGENTS.md hierarchy, writes a JSON Report to w, and returns the Report. |
