---
name: doc-generator
activation: on-demand
category: writing
subcategory: documentation
description: >-
  Generates and validates simple, human-readable documentation and code comments
  without inline code snippets. Use this skill whenever writing comments in code,
  writing markdown documentation for humans, or synchronizing the mirrored
  documentation tree under root docs/.
---

# Doc Generator

This skill governs all documentation written to be read by humans, including code comments and the mirrored documentation files under the root `docs/` directory.

## Core Rules

1. **Always Use for Human-Facing Text**:
   - Activate this skill whenever writing code comments, package summaries, or human-readable Markdown files.
   - Use Go scripts in `scripts/` for factual extraction of API symbols, links, and mirrored file paths; use judgment for clear, human-friendly explanations.

2. **Simple and Easy to Understand**:
   - Write in plain, approachable English that explains purpose and behavior clearly without jargon overload.

3. **Never Show Code Inline (Link Instead)**:
   - Human-readable documentation must **never** include fenced code blocks or raw source code snippets.
   - Reference source files using clickable relative Markdown links so readers can inspect the source directly if desired.

4. **Two-Column API Table Caveat**:
   - If the document mirrors a public Go API file (`*.go` outside `impl/`, excluding `*_test.go`, `*_impl.go`, and `main.go`), it may include an API table.
   - The table must be strictly limited to two columns: `| API Call | Description |`.

5. **Mirrored Documentation Tree (`docs/`)**:
   - Every non-ignored file under the framework root must have a corresponding human-readable Markdown document under root `docs/` matching the exact folder structure of the source tree (`.md` files keep their name; non-`.md` files append `.md`).
   - Always skip `docs/` and everything under it (so pre-existing agent configuration documents such as `docs/agents/` are never overwritten or flagged), any hidden file or directory starting with `.` (such as `.scratch/` or `.git/`), and any `AGENTS.md` file.
   - Whenever any tracked file is created or edited, update its mirrored document under `docs/` accordingly.

## Workflows

### 1. Extract a Two-Column API Table from a Go API File

Pipe any `.go` API file (or pass `-file <path>`) to `extractapi` to produce its `| API Call | Description |` Markdown table:

- [cmd/extractapi/main.go](./scripts/cmd/extractapi/main.go)

### 2. Synchronize and Audit Mirrored Human Docs (`docs/`)

Run `docsync` with `-root <framework-root>` (plus optional `-check` for audit-only mode) to generate or verify mirrored documentation under `<root>/docs/` while ensuring zero fenced code blocks exist:

- [cmd/docsync/main.go](./scripts/cmd/docsync/main.go)
