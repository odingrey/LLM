// Package impl implements manifest validation and drift reconciliation for LLM2 skills.
package impl

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ValidationReport reports manifest and skill-tree invariant checks.
type ValidationReport struct {
	Valid      bool     `json:"valid"`
	Violations []string `json:"violations"`
}

// ReconcileReport summarizes automatic manifest repairs applied by Reconcile.
type ReconcileReport struct {
	Changed           bool     `json:"changed"`
	RemovedAlwaysOn   []string `json:"removed_always_on"`
	RemovedTasks      []string `json:"removed_tasks"`
	RevertedToPrimary []string `json:"reverted_to_primary"`
	RegisteredTasks   []string `json:"registered_tasks"`
}

// Validate checks manifest and skill-tree invariants under rootDir.
func Validate(rootDir string) (ValidationReport, error) {
	manifest, err := loadManifest(rootDir)
	if err != nil {
		return ValidationReport{}, err
	}
	violations := validateAlwaysOnManifest(rootDir, manifest.AlwaysOn)
	taskViolations, counts := validateTasksManifest(rootDir, manifest.Tasks)
	violations = append(violations, taskViolations...)
	violations = append(violations, validateOnDemandDisk(rootDir, counts)...)
	violations = append(violations, findStrayJSON(rootDir, filepath.Join(rootDir, "skills"))...)
	return ValidationReport{
		Valid:      len(violations) == 0,
		Violations: violations,
	}, nil
}

func validateAlwaysOnManifest(rootDir string, entries []string) []string {
	seen := map[string]bool{}
	violations := []string{}
	for _, entry := range entries {
		norm := filepath.ToSlash(entry)
		if seen[norm] {
			violations = append(violations, fmt.Sprintf("duplicate always_on entry: %s", norm))
			continue
		}
		seen[norm] = true
		if !isValidAlwaysOnPath(rootDir, norm) {
			violations = append(violations, fmt.Sprintf("invalid or missing always_on entry: %s", entry))
		}
	}
	return violations
}

func validateTasksManifest(rootDir string, tasks map[string]string) ([]string, map[string]int) {
	keys := sortedTaskKeys(tasks)
	counts := map[string]int{}
	var violations []string
	for _, key := range keys {
		cat, sub, ok := parseTaskScope(key)
		if !ok {
			violations = append(violations, fmt.Sprintf("invalid task key: %s", key))
			continue
		}
		scope := cat + "/" + sub
		counts[scope]++
		if counts[scope] > 1 {
			violations = append(violations, fmt.Sprintf("duplicate task entry for %s: %s", scope, key))
		}
		if !isValidOnDemandPath(rootDir, cat, sub, tasks[key]) {
			violations = append(violations, fmt.Sprintf("broken task target for %s: %s", scope, tasks[key]))
		}
	}
	return violations, counts
}

func validateOnDemandDisk(rootDir string, counts map[string]int) []string {
	skillsDir := filepath.Join(rootDir, "skills")
	var violations []string
	for _, cat := range listCategoryDirs(rootDir) {
		for _, sub := range listSubdirs(filepath.Join(skillsDir, cat)) {
			primaryRel := onDemandSkillRel(Target{Category: cat, Subcategory: sub, Variant: "primary"})
			if !fileExists(rootDir, primaryRel) {
				violations = append(violations, fmt.Sprintf("subcategory %s/%s missing primary/SKILL.md", cat, sub))
			}
			if counts[cat+"/"+sub] == 0 {
				violations = append(violations, fmt.Sprintf("unregistered subcategory %s/%s", cat, sub))
			}
		}
	}
	return violations
}

func findStrayJSON(rootDir, dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var violations []string
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		full := filepath.Join(dir, entry.Name())
		if entry.IsDir() {
			violations = append(violations, findStrayJSON(rootDir, full)...)
			continue
		}
		if strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
			rel, _ := filepath.Rel(rootDir, full)
			violations = append(violations, fmt.Sprintf("forbidden JSON file under skills: %s", filepath.ToSlash(rel)))
		}
	}
	return violations
}

// Reconcile repairs manifest drift in skills.json under rootDir.
func Reconcile(rootDir string) (ReconcileReport, error) {
	manifest, err := loadManifest(rootDir)
	if err != nil {
		return ReconcileReport{}, err
	}
	cleanAlways, removedAlways := reconcileAlwaysOn(rootDir, manifest.AlwaysOn)
	cleanTasks, seenScopes, removedTasks, reverted := reconcileTasks(rootDir, manifest.Tasks)
	registered := registerMissingSubcategories(rootDir, cleanTasks, seenScopes)
	changed := len(removedAlways) > 0 || len(removedTasks) > 0 || len(reverted) > 0 || len(registered) > 0
	if changed {
		if err := saveManifest(rootDir, Manifest{AlwaysOn: cleanAlways, Tasks: cleanTasks}); err != nil {
			return ReconcileReport{}, err
		}
	}
	return ReconcileReport{
		Changed:           changed,
		RemovedAlwaysOn:   removedAlways,
		RemovedTasks:      removedTasks,
		RevertedToPrimary: reverted,
		RegisteredTasks:   registered,
	}, nil
}

func reconcileAlwaysOn(rootDir string, current []string) ([]string, []string) {
	seen := map[string]bool{}
	kept := make([]string, 0, len(current))
	removed := []string{}
	for _, entry := range current {
		norm := filepath.ToSlash(entry)
		if seen[norm] || !isValidAlwaysOnPath(rootDir, norm) {
			removed = append(removed, entry)
			continue
		}
		seen[norm] = true
		kept = append(kept, norm)
	}
	return kept, removed
}

func reconcileTasks(rootDir string, tasks map[string]string) (map[string]string, map[string]bool, []string, []string) {
	kept := make(map[string]string, len(tasks))
	seenScopes := map[string]bool{}
	removed := []string{}
	reverted := []string{}
	for _, key := range sortedTaskKeys(tasks) {
		cat, sub, ok := parseTaskScope(key)
		scope := cat + "/" + sub
		primaryRel := onDemandSkillRel(Target{Category: cat, Subcategory: sub, Variant: "primary"})
		if !ok || seenScopes[scope] || fileExists(rootDir, alwaysOnSkillRel(cat)) || !fileExists(rootDir, primaryRel) {
			removed = append(removed, key)
			continue
		}
		seenScopes[scope] = true
		targetPath := filepath.ToSlash(tasks[key])
		if !isValidOnDemandPath(rootDir, cat, sub, targetPath) {
			targetPath = primaryRel
			reverted = append(reverted, scope)
		}
		kept[key] = targetPath
	}
	return kept, seenScopes, removed, reverted
}

func registerMissingSubcategories(rootDir string, tasks map[string]string, seenScopes map[string]bool) []string {
	skillsDir := filepath.Join(rootDir, "skills")
	registered := []string{}
	for _, cat := range listCategoryDirs(rootDir) {
		for _, sub := range listSubdirs(filepath.Join(skillsDir, cat)) {
			scope := cat + "/" + sub
			primaryRel := onDemandSkillRel(Target{Category: cat, Subcategory: sub, Variant: "primary"})
			if seenScopes[scope] || !fileExists(rootDir, primaryRel) {
				continue
			}
			meta, _ := readSkillMeta(filepath.Join(rootDir, filepath.FromSlash(primaryRel)), sub)
			desc := strings.TrimSpace(meta.description)
			if desc == "" {
				desc = sub
			}
			key := scope + ": " + desc
			tasks[key] = primaryRel
			registered = append(registered, key)
		}
	}
	return registered
}

func sortedTaskKeys(tasks map[string]string) []string {
	keys := make([]string, 0, len(tasks))
	for k := range tasks {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func parseTaskScope(key string) (string, string, bool) {
	idx := strings.Index(key, ": ")
	if idx <= 0 || strings.TrimSpace(key[idx+2:]) == "" {
		return "", "", false
	}
	parts := strings.Split(key[:idx], "/")
	if len(parts) != 2 || validateSegment("category", parts[0]) != nil || validateSegment("subcategory", parts[1]) != nil {
		return "", "", false
	}
	return parts[0], parts[1], true
}

func isValidAlwaysOnPath(rootDir, rel string) bool {
	parts := strings.Split(filepath.ToSlash(rel), "/")
	if len(parts) != 3 || parts[0] != "skills" || parts[2] != "SKILL.md" {
		return false
	}
	return validateSegment("name", parts[1]) == nil && fileExists(rootDir, rel)
}

func isValidOnDemandPath(rootDir, cat, sub, rel string) bool {
	parts := strings.Split(filepath.ToSlash(rel), "/")
	if len(parts) != 5 || parts[0] != "skills" || parts[4] != "SKILL.md" {
		return false
	}
	if parts[1] != cat || parts[2] != sub || validateSegment("variant", parts[3]) != nil {
		return false
	}
	return !fileExists(rootDir, alwaysOnSkillRel(cat)) && fileExists(rootDir, rel)
}

func listCategoryDirs(rootDir string) []string {
	var cats []string
	for _, name := range listSubdirs(filepath.Join(rootDir, "skills")) {
		if !fileExists(rootDir, alwaysOnSkillRel(name)) {
			cats = append(cats, name)
		}
	}
	return cats
}

func listSubdirs(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	return names
}
