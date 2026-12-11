# skillmgr.go

## Overview

Declares the public API types and entrypoints for the skillmgr package.

## Source Reference

- [View Source File](../../../../../../../skills/meta/skill-management/primary/scripts/skillmgr/skillmgr.go)

## API Overview

| API Call | Description |
| --- | --- |
| Manifest | Manifest represents the root skills.json file. |
| AlwaysOnSkill | AlwaysOnSkill represents a discovered always-on skill and its activation state. |
| Variant | Variant represents a primary or alternative skill folder within a subcategory. |
| Subcategory | Subcategory represents a task subcategory and its available skill variants. |
| Category | Category groups related on-demand skill subcategories. |
| State | State captures the complete discovered skill tree and active selections. |
| Target | Target identifies an on-demand skill location by category, subcategory, and optional variant. |
| ToggleRequest | ToggleRequest describes a single always-on or on-demand toggle operation. |
| PromoteResult | PromoteResult reports the outcome of promoting an alternative skill to primary. |
| CreateSubcategoryRequest | CreateSubcategoryRequest defines parameters for creating a new subcategory primary skill. |
| ValidationReport | ValidationReport reports manifest and skill-tree invariant checks. |
| ReconcileReport | ReconcileReport summarizes automatic manifest repairs applied by Reconcile. |
| FileContent | FileContent holds a safely read relative path and its UTF-8 text contents. |
| Request | Request holds CLI or piped JSON inputs for Execute. |
| Scan | Scan reads skills.json and discovers all always-on and on-demand skills under rootDir. |
| Toggle | Toggle dispatches an always-on or on-demand toggle request and updates skills.json. |
| ToggleAlwaysOn | ToggleAlwaysOn enables or disables an always-on skill in skills.json while preserving order. |
| ToggleOnDemand | ToggleOnDemand updates only skills.json to activate a variant or snap back to primary. |
| Promote | Promote archives the current primary folder and renames variant to primary. |
| SetTask | SetTask creates or updates a subcategory task entry in skills.json. |
| CreateSubcategory | CreateSubcategory creates primary/SKILL.md for a new subcategory and registers it in skills.json. |
| Validate | Validate checks manifest and skill-tree invariants under rootDir. |
| Reconcile | Reconcile repairs manifest drift in skills.json under rootDir. |
| ReadFile | ReadFile safely reads an allowed .md or .json file strictly inside rootDir. |
| Execute | Execute merges optional JSON overrides from r, runs the requested skillmgr action, and writes JSON to w. |
