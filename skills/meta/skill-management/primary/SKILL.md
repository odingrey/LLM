---
name: skill-manager
activation: on-demand
category: meta
subcategory: skill-management
description: >-
  Manages the LLM2 skill framework lifecycle: inspecting active skills, toggling
  always-on skills and on-demand A/B alternatives in skills.json, promoting
  winning alternatives to primary, creating subcategories or updating task triggers,
  validating and reconciling manifest drift, installing standalone drop-in rules
  for Antigravity, Claude Code, and Cursor, and launching the localhost Skill
  Manager web dashboard.
---

# Skill Manager

This skill defines the mandatory workflows and deterministic Go scripts for managing skills, A/B variants, task triggers, manifest reconciliation, global agent bridges, and the local dashboard in the LLM2 framework.

## Core Rules

1. **Flattened `skills/` Layout & Deterministic Go Tooling Over Manual Edits**:
   - Always-on skills live directly at `skills/<name>/SKILL.md` (`activation: always-on`) and register in `skills.json` under `always_on` as `"skills/<name>/SKILL.md"`.
   - On-demand skills live at `skills/<category>/<subcategory>/[primary|<alt>]/SKILL.md` (no `SKILL.md` directly inside `skills/<category>/`; frontmatter `activation: on-demand`, `category`, `subcategory`) and register in `skills.json` under `tasks` as `"<category>/<subcategory>: <task>": "skills/<category>/<subcategory>/<variant>/SKILL.md"`.
   - Always run the Go scripts under `./scripts/` rather than hand-editing `skills.json` or renaming variant folders manually.
   - All CLIs accept standard flags and optional JSON overrides on `stdin`, emit structured JSON on `stdout`, and write errors to `stderr`.

2. **Always-One-Active Invariant & Order Preservation**:
   - Every on-demand subcategory contains one `primary` baseline folder and zero or more sibling alternative folders.
   - Toggling an alternative ON edits only `skills.json` to swap that alternative in for `primary`.
   - Toggling an active alternative OFF edits only `skills.json` to revert cleanly back to `primary`.
   - Disabling `primary` directly is rejected; activate a sibling alternative instead.
   - Toggling always-on skills preserves the explicit ordering of existing entries in `always_on` (newly enabled paths append to the end without duplicates).

3. **Safe Standalone Global Integration**:
   - Global installation only creates or removes standalone bridge rule files (`llm-bridge.md` or `llm-bridge.mdc`) in native agent rules directories.
   - Never modify pre-existing user files such as `CLAUDE.md`, `AGENTS.md`, `GEMINI.md`, or personal rule files.

4. **Browser Dashboard Boundaries & Loopback-Only Binding**:
   - The localhost web dashboard (`skillweb`) is strictly for toggling active skills and read-only preview of `SKILL.md` and `skills.json`.
   - `skillweb` strictly enforces loopback-only binding (`127.0.0.1`, `localhost`, or `::1`) and rejects `0.0.0.0`, wildcard `:port`, or external hosts.
   - Structural operations (authoring skills, adding subcategories, updating task descriptions, reconciling drift, or promoting an alternative to `primary`) are always executed through the CLI or an agent workflow.

5. **Automatic Post-Promotion Synchronization**:
   - When promoting a winning alternative to `primary`, `skillmgr` automatically executes `docsync` (`skills/writing/documentation/primary/scripts/cmd/docsync/main.go`) and `agentstree` (`skills/meta/skill-writing/primary/scripts/cmd/agentstree/main.go`) if present under the framework root and reports `synced_docs` and `synced_agents` in its JSON output.

## Workflows

### 1. Inspect Full Skill State

Run `skillmgr` from `./scripts` to scan both disk and `skills.json` into a structured state view:

- Entrypoint: [cmd/skillmgr/main.go](./scripts/cmd/skillmgr/main.go)
- Command: `go run ./cmd/skillmgr/main.go -root <framework-root> -action list`

### 2. Toggle Always-On Skills and On-Demand A/B Alternatives

Toggling edits only root `skills.json` and leaves skill files untouched.

- Enable or disable an always-on skill (`skills/<skill-folder>/SKILL.md`, preserving order in `always_on`):
  - `go run ./cmd/skillmgr/main.go -root <framework-root> -action toggle -scope always-on -name <skill-folder> -enabled=true`
  - Equivalent direct action: `-action toggle-always-on -name <skill-folder> -enabled=false`
- Activate an on-demand alternative (`skills/<category>/<subcategory>/<alt-folder>/SKILL.md`, swapping out `primary`):
  - `go run ./cmd/skillmgr/main.go -root <framework-root> -action toggle -scope on-demand -category <category> -subcategory <subcategory> -variant <alt-folder> -enabled=true`
  - Equivalent direct action: `-action toggle-on-demand`
- Deactivate an active alternative (snaps back to `skills/<category>/<subcategory>/primary/SKILL.md`):
  - `go run ./cmd/skillmgr/main.go -root <framework-root> -action toggle -scope on-demand -category <category> -subcategory <subcategory> -variant <alt-folder> -enabled=false`
  - Passing `-variant primary -enabled=false` is rejected to protect the always-one-active invariant.

### 3. Promote a Winning Alternative to `primary`

When an A/B alternative outperforms the baseline, promote it through `skillmgr`:

1. Run promotion:
   - `go run ./cmd/skillmgr/main.go -root <framework-root> -action promote -category <category> -subcategory <subcategory> -variant <winner-folder>`
   - Optionally pass `-archive <archive-folder>` to choose the archived baseline folder name (otherwise defaults to the old primary's frontmatter `name`, adding `-prev` if that folder already exists).
2. `skillmgr` renames `skills/<category>/<subcategory>/primary` to `<archive-folder>`, renames `<winner-folder>` to `primary`, updates `skills.json` to point at `skills/<category>/<subcategory>/primary/SKILL.md`, and automatically runs `docsync` and `agentstree` when present (reporting `synced_docs` and `synced_agents`).
3. Run `skillaudit` to verify complete framework compliance.

### 4. Create a New Subcategory or Update a Task Description

- Create a new `skills/<category>/<subcategory>/primary/SKILL.md` and register it in `skills.json` (fails if `primary/SKILL.md` already exists or if `skills/<category>/SKILL.md` already exists as an always-on skill; `-task` defaults to `-desc`):
  - `go run ./cmd/skillmgr/main.go -root <framework-root> -action create-subcategory -category <category> -subcategory <subcategory> -name <skill-name> -desc "<description>" -task "<task trigger>"`
- Register or update an existing subcategory's task key in `skills.json` while preserving its currently active variant (rejects collision if `skills/<category>/SKILL.md` exists as an always-on skill):
  - `go run ./cmd/skillmgr/main.go -root <framework-root> -action set-task -category <category> -subcategory <subcategory> -task "<task trigger description>"`

### 5. Validate and Reconcile Manifest Drift

- Validate `skills.json` and the flattened `skills/` directory tree (checks duplicate/missing `always_on` paths `skills/<name>/SKILL.md`, missing/broken/duplicate `tasks` paths `skills/<category>/<subcategory>/<variant>/SKILL.md`, unregistered subcategories, missing `primary/SKILL.md`, and stray `.json` files anywhere under `skills/`):
  - `go run ./cmd/skillmgr/main.go -root <framework-root> -action validate`
- Automatically reconcile drift in `skills.json` (deduplicates and prunes missing `always_on` preserving order, removes stale/duplicate/colliding tasks, reverts broken active paths to `skills/<category>/<subcategory>/primary/SKILL.md`, and registers unregistered subcategories with a valid `primary/SKILL.md`):
  - `go run ./cmd/skillmgr/main.go -root <framework-root> -action reconcile`

### 6. Install or Uninstall Global Drop-In Rules

Drop standalone bridge rule files pointing to `<framework-root>/SKILL.md` for Antigravity (`~/.gemini/config/rules/llm-bridge.md`), Claude Code (`~/.claude/rules/llm-bridge.md`), and Cursor (`~/.cursor/rules/llm-bridge.mdc`):

- Entrypoint: [cmd/skillinstall/main.go](./scripts/cmd/skillinstall/main.go)
- Direct CLI: `go run ./cmd/skillinstall/main.go -root <framework-root> -target auto`
- Root install launcher: `./install.sh` (from framework root; defaults to `-target auto`)
- Install for all or one flavor: `./install.sh -target all` or `./install.sh -target antigravity|claude|cursor`
- Root uninstall launcher (cleanly removes only the owned bridge files without modifying user files): `./uninstall.sh` (or `./uninstall.sh -target auto`, `./uninstall.sh -target all`, `./uninstall.sh -target antigravity|claude|cursor`, or equivalently `./install.sh -target auto -uninstall`)

### 7. Launch the Skill Manager Web Dashboard

Start the zero-dependency loopback-only dashboard (`127.0.0.1:8787` by default; accepts only `127.0.0.1`, `localhost`, or `::1`) to toggle always-on and on-demand variants and preview `SKILL.md` or `skills.json` read-only:

- Entrypoint: [cmd/skillweb/main.go](./scripts/cmd/skillweb/main.go)
- Direct CLI: `go run ./cmd/skillweb/main.go -root <framework-root> -port 8787`
- Root launcher: `./run_skill_manager.sh` (or `./run_skill_manager.sh -port 9090` or `./run_skill_manager.sh -addr 127.0.0.1:9090`)
