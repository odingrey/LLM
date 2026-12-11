// Package skillmgr provides the public API for scanning, toggling, promoting,
// and managing skills in the LLM2 framework.
package skillmgr

import (
	"io"

	"example.com/llm/skill-manager/scripts/skillmgr/impl"
)

// Manifest represents the root skills.json file.
type Manifest = impl.Manifest

// AlwaysOnSkill represents a discovered always-on skill and its activation state.
type AlwaysOnSkill = impl.AlwaysOnSkill

// Variant represents a primary or alternative skill folder within a subcategory.
type Variant = impl.Variant

// Subcategory represents a task subcategory and its available skill variants.
type Subcategory = impl.Subcategory

// Category groups related on-demand skill subcategories.
type Category = impl.Category

// State captures the complete discovered skill tree and active selections.
type State = impl.State

// Target identifies an on-demand skill location by category, subcategory, and optional variant.
type Target = impl.Target

// ToggleRequest describes a single always-on or on-demand toggle operation.
type ToggleRequest = impl.ToggleRequest

// PromoteResult reports the outcome of promoting an alternative skill to primary.
type PromoteResult = impl.PromoteResult

// CreateSubcategoryRequest defines parameters for creating a new subcategory primary skill.
type CreateSubcategoryRequest = impl.CreateSubcategoryRequest

// ValidationReport reports manifest and skill-tree invariant checks.
type ValidationReport = impl.ValidationReport

// ReconcileReport summarizes automatic manifest repairs applied by Reconcile.
type ReconcileReport = impl.ReconcileReport

// FileContent holds a safely read relative path and its UTF-8 text contents.
type FileContent = impl.FileContent

// Request holds CLI or piped JSON inputs for Execute.
type Request = impl.Request

// Scan reads skills.json and discovers all always-on and on-demand skills under rootDir.
var Scan func(rootDir string) (State, error) = impl.Scan

// Toggle dispatches an always-on or on-demand toggle request and updates skills.json.
var Toggle func(rootDir string, req ToggleRequest) (State, error) = impl.Toggle

// ToggleAlwaysOn enables or disables an always-on skill in skills.json while preserving order.
var ToggleAlwaysOn func(rootDir, name string, enabled bool) (State, error) = impl.ToggleAlwaysOn

// ToggleOnDemand updates only skills.json to activate a variant or snap back to primary.
var ToggleOnDemand func(rootDir string, target Target, enabled bool) (State, error) = impl.ToggleOnDemand

// Promote archives the current primary folder and renames variant to primary.
var Promote func(rootDir string, target Target, archiveName string) (PromoteResult, error) = impl.Promote

// SetTask creates or updates a subcategory task entry in skills.json.
var SetTask func(rootDir string, target Target, task string) (State, error) = impl.SetTask

// CreateSubcategory creates primary/SKILL.md for a new subcategory and registers it in skills.json.
var CreateSubcategory func(rootDir string, req CreateSubcategoryRequest) (State, error) = impl.CreateSubcategory

// Validate checks manifest and skill-tree invariants under rootDir.
var Validate func(rootDir string) (ValidationReport, error) = impl.Validate

// Reconcile repairs manifest drift in skills.json under rootDir.
var Reconcile func(rootDir string) (ReconcileReport, error) = impl.Reconcile

// ReadFile safely reads an allowed .md or .json file strictly inside rootDir.
var ReadFile func(rootDir, relPath string) (FileContent, error) = impl.ReadFile

// Execute merges optional JSON overrides from r, runs the requested skillmgr action, and writes JSON to w.
var Execute func(r io.Reader, w io.Writer, req Request) error = impl.Execute
