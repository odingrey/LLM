# skillinit.go

## Overview

Declares the public API types and entrypoints for the skillinit package.

## Source Reference

- [View Source File](../../../../../../../skills/meta/skill-writing/primary/scripts/skillinit/skillinit.go)

## API Overview

| API Call | Description |
| --- | --- |
| Spec | Spec defines the attributes of a new LLM2 skill to scaffold. |
| Result | Result reports the paths and manifest registration state created during skill scaffolding. |
| Scaffold | Scaffold reads optional JSON Spec overrides from r, creates the skill skeleton, optionally registers new on-demand primaries in skills.json, synchronizes AGENTS.md files, and writes Result to w. |
