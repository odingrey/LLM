// Package impl implements scanning, toggling, promotion, task updates, and safe reads for LLM2 skills.
package impl

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

var safeSegmentPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

// Manifest represents the root skills.json file.
type Manifest struct {
	AlwaysOn []string          `json:"always_on"`
	Tasks    map[string]string `json:"tasks"`
}

// AlwaysOnSkill represents a discovered always-on skill and its activation state.
type AlwaysOnSkill struct {
	Name        string `json:"name"`
	Path        string `json:"path"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
}

// Variant represents a primary or alternative skill folder within a subcategory.
type Variant struct {
	Folder      string `json:"folder"`
	Name        string `json:"name"`
	Path        string `json:"path"`
	Description string `json:"description"`
	IsPrimary   bool   `json:"is_primary"`
	Active      bool   `json:"active"`
}

// Subcategory represents a task subcategory and its available skill variants.
type Subcategory struct {
	Category      string    `json:"category"`
	Name          string    `json:"name"`
	TaskKey       string    `json:"task_key"`
	Task          string    `json:"task"`
	ActiveVariant string    `json:"active_variant"`
	Variants      []Variant `json:"variants"`
}

// Category groups related on-demand skill subcategories.
type Category struct {
	Name          string        `json:"name"`
	Subcategories []Subcategory `json:"subcategories"`
}

// State captures the complete discovered skill tree and active selections.
type State struct {
	AlwaysOn   []AlwaysOnSkill `json:"always_on"`
	Categories []Category      `json:"categories"`
}

// Target identifies an on-demand skill location by category, subcategory, and optional variant.
type Target struct {
	Category    string `json:"category"`
	Subcategory string `json:"subcategory"`
	Variant     string `json:"variant,omitempty"`
}

// ToggleRequest describes a single always-on or on-demand toggle operation.
type ToggleRequest struct {
	Scope       string `json:"scope"`
	Name        string `json:"name,omitempty"`
	Category    string `json:"category,omitempty"`
	Subcategory string `json:"subcategory,omitempty"`
	Variant     string `json:"variant,omitempty"`
	Enabled     bool   `json:"enabled"`
}

// PromoteResult reports the outcome of promoting an alternative skill to primary.
type PromoteResult struct {
	Category     string `json:"category"`
	Subcategory  string `json:"subcategory"`
	Promoted     string `json:"promoted"`
	ArchivedAs   string `json:"archived_as"`
	ActivePath   string `json:"active_path"`
	SyncedDocs   bool   `json:"synced_docs"`
	SyncedAgents bool   `json:"synced_agents"`
	Reminder     string `json:"reminder"`
}

// CreateSubcategoryRequest defines parameters for creating a new subcategory primary skill.
type CreateSubcategoryRequest struct {
	Category    string `json:"category"`
	Subcategory string `json:"subcategory"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Task        string `json:"task,omitempty"`
}

// FileContent holds a safely read relative path and its UTF-8 text contents.
type FileContent struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// Request holds CLI or piped JSON inputs for Execute.
type Request struct {
	RootDir     string `json:"root_dir"`
	Action      string `json:"action"`
	Scope       string `json:"scope,omitempty"`
	Name        string `json:"name,omitempty"`
	Category    string `json:"category,omitempty"`
	Subcategory string `json:"subcategory,omitempty"`
	Variant     string `json:"variant,omitempty"`
	ArchiveName string `json:"archive_name,omitempty"`
	Description string `json:"description,omitempty"`
	Task        string `json:"task,omitempty"`
	Path        string `json:"path,omitempty"`
	Enabled     bool   `json:"enabled"`
}

func loadManifest(rootDir string) (Manifest, error) {
	data, err := os.ReadFile(filepath.Join(rootDir, "skills.json"))
	if err != nil {
		return Manifest{}, err
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return Manifest{}, err
	}
	if m.AlwaysOn == nil {
		m.AlwaysOn = []string{}
	}
	if m.Tasks == nil {
		m.Tasks = map[string]string{}
	}
	return m, nil
}

func saveManifest(rootDir string, m Manifest) error {
	data, _ := json.MarshalIndent(m, "", "  ")
	return os.WriteFile(filepath.Join(rootDir, "skills.json"), append(data, '\n'), 0644)
}

func validateSegment(field, value string) error {
	if !safeSegmentPattern.MatchString(value) {
		return fmt.Errorf("invalid %s: %q", field, value)
	}
	return nil
}

func validateTargetScope(target Target) error {
	if err := validateSegment("category", target.Category); err != nil {
		return err
	}
	return validateSegment("subcategory", target.Subcategory)
}

func validateTarget(target Target) error {
	if err := validateTargetScope(target); err != nil {
		return err
	}
	return validateSegment("variant", target.Variant)
}

func alwaysOnSkillRel(name string) string {
	return "skills/" + name + "/SKILL.md"
}

func onDemandSkillRel(target Target) string {
	return "skills/" + target.Category + "/" + target.Subcategory + "/" + target.Variant + "/SKILL.md"
}

func fileExists(rootDir, rel string) bool {
	if rel == "" {
		return false
	}
	info, err := os.Stat(filepath.Join(rootDir, filepath.FromSlash(rel)))
	return err == nil && !info.IsDir()
}
