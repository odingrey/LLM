---
name: skill-creator
activation: on-demand
category: meta
subcategory: skill-writing
description: >-
  Authors, scaffolds, and audits skills in the LLM2 framework. Use this skill
  when designing a new always-on or on-demand skill, creating an A/B sibling
  alternative, synchronizing hierarchical AGENTS.md files, auditing framework
  compliance, or fixing systemic skill issues after a human correction.
---

# Skill Creator

This skill defines the mandatory LLM2 skill architecture, authoring rules, and Go automation workflows for creating, updating, and auditing skills.

## LLM2 Architecture

1. **Root Hub and Single Active Manifest**:
   - The root [SKILL.md](../../../../SKILL.md) is a minimal static hub that directs any coding agent to read [skills.json](../../../../skills.json).
   - Root `skills.json` is the single JSON manifest for active skills. It has two top-level keys:
     - `always_on`: ordered array of active relative paths (`skills/<name>/SKILL.md`).
     - `tasks`: map of `"<category>/<subcategory>: <task description>"` to the single active relative path (`skills/<category>/<subcategory>/<variant>/SKILL.md`).
   - Do not create per-category or per-subcategory JSON files.

2. **Flattened Directory Layout (`always-on` vs `on-demand`)**:
   - Do not create `skills/always-on/` or `skills/on-demand/` wrapper directories.
   - Always-on skills live directly under `skills/<name>/` (distinguished by `SKILL.md` directly inside `skills/<name>/` and frontmatter `activation: always-on`) and hold their own `SKILL.md`, optional `scripts/`, and supporting resources.
   - On-demand skills live directly under `skills/<category>/<subcategory>/[primary|<alt-name>]/` (distinguished by having no `SKILL.md` directly inside `skills/<category>/`, plus frontmatter `activation: on-demand`, `category`, and `subcategory`).
   - Do not collide an always-on skill folder (`skills/<name>/`) with an on-demand category folder (`skills/<category>/`).
   - Every subcategory must always contain one baseline folder literally named `primary` and zero or more sibling alternative folders (any lowercase hyphenated or underscored folder name) for A/B experiments.
   - Every subcategory must have strictly one active entry in `skills.json` -> `tasks`.

3. **YAML Frontmatter Contract**:
   - Every skill `SKILL.md` must start with YAML frontmatter declaring:
     - `name`: logical lowercase hyphenated skill name.
     - `activation`: `always-on` or `on-demand`.
     - `description`: concise trigger summary explaining what the skill does and when to load it.
   - On-demand skills must also declare `category` and `subcategory` matching their directory path.

4. **Use Go Scripts Whenever Possible**:
   - Whenever factual information must be gathered, parsed, scaffolded, synchronized, or verified, write a Go script under `scripts/` inside that skill folder.
   - Reserve LLM reasoning for judgment calls, intent interpretation, and prose synthesis.
   - Follow all 8 rules in [Code Generator](../../../coding/code-generation/primary/SKILL.md) for every Go package (Unix pipeable I/O, SOLID single-job functions <= 35 lines, 100% statement coverage in colocated `impl/*_impl_test.go`, enterprise layout, strict API/impl separation, API-only cross-package imports, human-friendly doc comments, and mirrored human docs).
   - Keep each skill's Go module path tied to its logical skill name (`example.com/llm/<skill-name>/scripts`) rather than `primary` or an alternative folder name, so promoting an alternative to `primary` never breaks Go imports.

5. **Hierarchical `AGENTS.md` in Every Non-Hidden Folder**:
   - An `AGENTS.md` file must exist at the framework root and inside every non-hidden subfolder at every depth (skipping hidden folders starting with `.` such as `.git/` and `.scratch/`).
   - The root `AGENTS.md` must include the mandatory notice: `"Agents can rely on the AGENTS.md file in any given folder to learn about what that folder does plus what is below it."`
   - Each `AGENTS.md` explains what its folder does and lists every recursive subfolder below it.
   - Never include inline code fences, `| API Call |` tables, or `func ` signatures in any `AGENTS.md` file.

6. **Mirrored Human Documentation (`docs/`)**:
   - Mirror every framework source and skill file into human-readable, code-free Markdown under the root `docs/` tree using [Doc Generator](../../../writing/documentation/primary/SKILL.md).
   - Preserve pre-existing agent configuration files under `docs/agents/` without overwriting them.

7. **Systemic Fixes Over Inline Patches (Eat Our Own Dogfood)**:
   - Whenever a human corrects an output, update the underlying skill instructions or Go script that produced the mistake.
   - Never patch generated output by hand without fixing the generator or rule.

8. **Hand-Off to Skill Manager**:
   - Do not hand-edit `skills.json` to switch active skills, promote winners, or reorganize live skill state.
   - Hand off to [Skill Manager](../../skill-management/primary/SKILL.md) (`meta/skill-management`) whenever toggling always-on or on-demand skills, promoting a winning A/B alternative to `primary`, managing categories or subcategories, updating task trigger descriptions, or launching the local Skill Manager web dashboard.

## Workflows

### 1. Scaffold a New Skill (`skillinit`)

Run `skillinit` via flags or piped JSON on stdin to create a compliant skill skeleton and sync `AGENTS.md`:

- Always-on skill: pass `-root <root> -name <name> -activation always-on -desc "<description>"` (pass `-with-scripts=false` if no Go scripts are needed).
- New on-demand primary: pass `-root <root> -name <name> -activation on-demand -category <cat> -subcategory <subcat> -variant primary -desc "<description>" -task "<task trigger>"`. Missing category/subcategory folders are created automatically, and `skills.json` is updated when present and not yet registered for that subcategory.
- New sibling A/B alternative: pass `-variant <alt-name>` inside an existing subcategory. `skills.json` stays untouched until activated via `skill-manager`.

Entrypoint: [cmd/skillinit/main.go](./scripts/cmd/skillinit/main.go)

### 2. Synchronize `AGENTS.md` Across the Tree (`agentstree`)

Run `agentstree` with `-root <root>` (and optional `-dry-run` or piped JSON folder description overrides) to discover all non-hidden directories and write compliant `AGENTS.md` files from root to leaves:

Entrypoint: [cmd/agentstree/main.go](./scripts/cmd/agentstree/main.go)

### 3. Audit Full LLM2 Compliance (`skillaudit`)

Run `skillaudit` with `-root <root>` (and optional `-skills <csv>` for skills required to provide `scripts/go.mod`) to validate the root `SKILL.md`, `skills.json` schema and targets, every subcategory's `primary/SKILL.md` and single-active invariant, YAML frontmatter across all discovered skills, `scripts/go.mod` presence, and complete API-free `AGENTS.md` coverage:

Entrypoint: [cmd/skillaudit/main.go](./scripts/cmd/skillaudit/main.go)
