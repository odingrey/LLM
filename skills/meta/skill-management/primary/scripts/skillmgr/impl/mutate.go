// Package impl implements manifest toggle and task-mutation workflows for LLM2 skills.
package impl

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Toggle dispatches an always-on or on-demand toggle request and updates skills.json.
func Toggle(rootDir string, req ToggleRequest) (State, error) {
	switch req.Scope {
	case "always-on":
		return ToggleAlwaysOn(rootDir, req.Name, req.Enabled)
	case "on-demand":
		target := Target{Category: req.Category, Subcategory: req.Subcategory, Variant: req.Variant}
		return ToggleOnDemand(rootDir, target, req.Enabled)
	default:
		return State{}, fmt.Errorf("invalid toggle scope: %q (use always-on or on-demand)", req.Scope)
	}
}

// ToggleAlwaysOn enables or disables an always-on skill in skills.json while preserving order.
func ToggleAlwaysOn(rootDir, name string, enabled bool) (State, error) {
	if err := validateSegment("name", name); err != nil {
		return State{}, err
	}
	rel := alwaysOnSkillRel(name)
	if !fileExists(rootDir, rel) {
		return State{}, fmt.Errorf("always-on skill not found: %s", rel)
	}
	manifest, err := loadManifest(rootDir)
	if err != nil {
		return State{}, err
	}
	manifest.AlwaysOn = updateAlwaysOnList(manifest.AlwaysOn, rel, enabled)
	if err := saveManifest(rootDir, manifest); err != nil {
		return State{}, err
	}
	return Scan(rootDir)
}

func updateAlwaysOnList(current []string, target string, enabled bool) []string {
	normTarget := filepath.ToSlash(target)
	seen := make(map[string]bool, len(current)+1)
	out := make([]string, 0, len(current)+1)
	for _, entry := range current {
		norm := filepath.ToSlash(entry)
		if (!enabled && norm == normTarget) || seen[norm] {
			continue
		}
		seen[norm] = true
		out = append(out, norm)
	}
	if enabled && !seen[normTarget] {
		out = append(out, normTarget)
	}
	return out
}

// ToggleOnDemand updates only skills.json to activate a variant or snap back to primary.
func ToggleOnDemand(rootDir string, target Target, enabled bool) (State, error) {
	if err := validateTarget(target); err != nil {
		return State{}, err
	}
	manifest, err := loadManifest(rootDir)
	if err != nil {
		return State{}, err
	}
	taskKey, _, currentPath := findTaskEntry(manifest.Tasks, target.Category, target.Subcategory)
	if taskKey == "" {
		return State{}, fmt.Errorf("no task registered for %s/%s", target.Category, target.Subcategory)
	}
	nextPath, err := resolveOnDemandTarget(rootDir, target, currentPath, enabled)
	if err != nil {
		return State{}, err
	}
	manifest.Tasks[taskKey] = nextPath
	if err := saveManifest(rootDir, manifest); err != nil {
		return State{}, err
	}
	return Scan(rootDir)
}

func resolveOnDemandTarget(rootDir string, target Target, currentPath string, enabled bool) (string, error) {
	variantPath := onDemandSkillRel(target)
	primaryPath := onDemandSkillRel(Target{Category: target.Category, Subcategory: target.Subcategory, Variant: "primary"})
	if enabled {
		if !fileExists(rootDir, variantPath) {
			return "", fmt.Errorf("variant not found: %s", variantPath)
		}
		return variantPath, nil
	}
	if target.Variant == "primary" {
		return "", fmt.Errorf("cannot disable primary directly; activate an alternative instead")
	}
	if !fileExists(rootDir, primaryPath) {
		return "", fmt.Errorf("primary skill not found: %s", primaryPath)
	}
	cur := filepath.ToSlash(currentPath)
	if cur == variantPath || !fileExists(rootDir, cur) {
		return primaryPath, nil
	}
	return cur, nil
}

func ensureCategoryNotAlwaysOn(rootDir, category string) error {
	alwaysRel := alwaysOnSkillRel(category)
	if fileExists(rootDir, alwaysRel) {
		return fmt.Errorf("category %q collides with always-on skill: %s", category, alwaysRel)
	}
	return nil
}

// SetTask creates or updates a subcategory task entry in skills.json.
func SetTask(rootDir string, target Target, task string) (State, error) {
	if err := validateTargetScope(target); err != nil {
		return State{}, err
	}
	cleanTask := strings.TrimSpace(task)
	if cleanTask == "" {
		return State{}, fmt.Errorf("task description is required")
	}
	if err := ensureCategoryNotAlwaysOn(rootDir, target.Category); err != nil {
		return State{}, err
	}
	primaryRel := onDemandSkillRel(Target{Category: target.Category, Subcategory: target.Subcategory, Variant: "primary"})
	if !fileExists(rootDir, primaryRel) {
		return State{}, fmt.Errorf("primary skill not found: %s", primaryRel)
	}
	manifest, err := loadManifest(rootDir)
	if err != nil {
		return State{}, err
	}
	updateTaskKey(rootDir, manifest.Tasks, target, cleanTask, primaryRel)
	if err := saveManifest(rootDir, manifest); err != nil {
		return State{}, err
	}
	return Scan(rootDir)
}

func updateTaskKey(rootDir string, tasks map[string]string, target Target, cleanTask, primaryRel string) {
	oldKey, _, currentPath := findTaskEntry(tasks, target.Category, target.Subcategory)
	activePath := primaryRel
	if oldKey != "" {
		if fileExists(rootDir, currentPath) {
			activePath = filepath.ToSlash(currentPath)
		}
		delete(tasks, oldKey)
	}
	tasks[target.Category+"/"+target.Subcategory+": "+cleanTask] = activePath
}

// CreateSubcategory creates primary/SKILL.md for a new subcategory and registers it in skills.json.
func CreateSubcategory(rootDir string, req CreateSubcategoryRequest) (State, error) {
	if err := validateCreateSubcategory(req); err != nil {
		return State{}, err
	}
	if err := ensureCategoryNotAlwaysOn(rootDir, req.Category); err != nil {
		return State{}, err
	}
	manifest, err := loadManifest(rootDir)
	if err != nil {
		return State{}, err
	}
	primaryRel := onDemandSkillRel(Target{Category: req.Category, Subcategory: req.Subcategory, Variant: "primary"})
	if err := writePrimarySkill(rootDir, primaryRel, req); err != nil {
		return State{}, err
	}
	task := strings.TrimSpace(req.Task)
	if task == "" {
		task = strings.TrimSpace(req.Description)
	}
	manifest.Tasks[req.Category+"/"+req.Subcategory+": "+task] = primaryRel
	if err := saveManifest(rootDir, manifest); err != nil {
		return State{}, err
	}
	return Scan(rootDir)
}

func writePrimarySkill(rootDir, primaryRel string, req CreateSubcategoryRequest) error {
	if fileExists(rootDir, primaryRel) {
		return fmt.Errorf("primary skill already exists: %s", primaryRel)
	}
	primaryAbs := filepath.Join(rootDir, filepath.FromSlash(primaryRel))
	if err := os.MkdirAll(filepath.Dir(primaryAbs), 0755); err != nil {
		return err
	}
	return os.WriteFile(primaryAbs, []byte(renderPrimarySkillMD(req)), 0644)
}

func validateCreateSubcategory(req CreateSubcategoryRequest) error {
	if err := validateTargetScope(Target{Category: req.Category, Subcategory: req.Subcategory}); err != nil {
		return err
	}
	if err := validateSegment("name", req.Name); err != nil {
		return err
	}
	if strings.TrimSpace(req.Description) == "" {
		return fmt.Errorf("description is required")
	}
	return nil
}

func renderPrimarySkillMD(req CreateSubcategoryRequest) string {
	desc := strings.TrimSpace(req.Description)
	return fmt.Sprintf("---\nname: %s\nactivation: on-demand\ncategory: %s\nsubcategory: %s\ndescription: >-\n  %s\n---\n\n# %s\n\n%s\n",
		req.Name, req.Category, req.Subcategory, desc, req.Name, desc)
}
