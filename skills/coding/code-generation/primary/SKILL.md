---
name: code-generator
activation: on-demand
category: coding
subcategory: code-generation
description: >-
  Enterprise Go code generator and linter enforcing Unix pipeable scripts,
  SOLID single-responsibility functions, 100% unit test coverage, strict
  API/impl separation, dependency boundaries, and mirrored human docs under
  root docs/. Use this skill whenever writing, scaffolding, editing, or
  reviewing Go scripts and packages.
---

# Code Generator

This skill defines the mandatory engineering rules and Go tooling for creating, modifying, and verifying all code in the framework.

## Core Rules

1. **Unix-Style Pipeable Scripts**:
   - Scripts must behave like standard Unix utilities: read input from `stdin` (`io.Reader`), write structured output to `stdout` (`io.Writer`), write diagnostics to `stderr`, accept flags/variables, and remain simple and composable.

2. **SOLID Coding Principles**:
   - Write small functions that each perform one clear job (at most 35 lines per non-test function, including signature and closing brace).
   - When a workflow requires multiple steps, write a coordinator function that delegates to small single-job helper functions.

3. **100% Unit Tested Alongside Implementation**:
   - Maintain 100% statement coverage across implementation packages (`go test -cover ./...`).
   - Place unit tests (`*_impl_test.go`) in the exact same `impl/` folder as the implementation code (`*_impl.go`) they test.

4. **Enterprise Folder Structure**:
   - Structure modules and packages cleanly with clear boundaries and predictable naming conventions suitable for an enterprise codebase.

5. **Strict API and Implementation Separation**:
   - Every package `/foo` must separate its public contract from its implementation using the layout:
     - `/foo/bar.go` - Public API types and function bindings only
     - `/foo/impl/bar_impl.go` - Concrete implementation
     - `/foo/impl/bar_impl_test.go` - Unit tests alongside implementation

6. **Inspect Only Dependency APIs**:
   - When consuming a dependency, read and import **only** its API file (`/foo/bar.go`), never its `/foo/impl/bar_impl.go` file.
   - Always assume the dependency implementation is correct. Only inspect a dependency's `impl/` if it exhibits strange or unexpected runtime behavior.

7. **Use Doc Generator for Code Comments**:
   - Whenever writing comments in code, follow the active `doc-generator` skill resolved via the `writing/documentation` task in root [skills.json](../../../../skills.json) (default primary: [Doc Generator](../../../writing/documentation/primary/SKILL.md)) so comments are clear, concise, and written for human comprehension.

8. **Mirrored Human Documentation (`docs/`)**:
   - Every file must have a corresponding human-readable Markdown document under root `docs/` mirroring the exact folder structure of the repository.
   - Whenever any file is created or edited, update its corresponding document under root `docs/` using the active `doc-generator` skill resolved via the `writing/documentation` task in root [skills.json](../../../../skills.json) (default primary: [Doc Generator](../../../writing/documentation/primary/SKILL.md)).

## Workflows

### 1. Scaffold a New API/Impl Separated Go Package

Run `scaffoldpkg` to generate `/foo/bar.go`, `/foo/impl/bar_impl.go`, and `/foo/impl/bar_impl_test.go`:

- [cmd/scaffoldpkg/main.go](./scripts/cmd/scaffoldpkg/main.go)

### 2. Audit Go Code Against All 8 Rules

Run `codelint` (using `-root` to point at the repository root) to verify API/impl separation, cross-package `/impl` import boundaries, SOLID function sizing, comment presence, and mirrored root `docs/` coverage:

- [cmd/codelint/main.go](./scripts/cmd/codelint/main.go)
