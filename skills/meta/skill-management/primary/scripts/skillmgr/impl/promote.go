// Package impl implements primary promotion workflows for LLM2 on-demand skills.
package impl

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var syncToolRunner = defaultSyncToolRunner

// Promote archives the current primary folder and renames variant to primary.
func Promote(rootDir string, target Target, archiveName string) (PromoteResult, error) {
	if err := validatePromoteInputs(rootDir, target); err != nil {
		return PromoteResult{}, err
	}
	subDir := filepath.Join(rootDir, "skills", target.Category, target.Subcategory)
	resolvedArchive, err := resolveArchiveName(subDir, target.Variant, archiveName)
	if err != nil {
		return PromoteResult{}, err
	}
	manifest, err := loadManifest(rootDir)
	if err != nil {
		return PromoteResult{}, err
	}
	if err := swapVariantDirs(subDir, target.Variant, resolvedArchive); err != nil {
		return PromoteResult{}, err
	}
	return finalizePromotion(rootDir, manifest, target, resolvedArchive)
}

func validatePromoteInputs(rootDir string, target Target) error {
	if err := validateTarget(target); err != nil {
		return err
	}
	if target.Variant == "primary" {
		return fmt.Errorf("variant %q is already primary", target.Variant)
	}
	primaryTarget := Target{Category: target.Category, Subcategory: target.Subcategory, Variant: "primary"}
	if !fileExists(rootDir, onDemandSkillRel(primaryTarget)) {
		return fmt.Errorf("primary skill missing in %s/%s", target.Category, target.Subcategory)
	}
	if !fileExists(rootDir, onDemandSkillRel(target)) {
		return fmt.Errorf("variant skill %q missing in %s/%s", target.Variant, target.Category, target.Subcategory)
	}
	return nil
}

func resolveArchiveName(subDir, variant, requested string) (string, error) {
	if strings.TrimSpace(requested) != "" {
		if err := validateSegment("archive_name", requested); err != nil {
			return "", err
		}
		if requested == "primary" || requested == variant {
			return "", fmt.Errorf("archive_name %q conflicts with active folder names", requested)
		}
		if _, err := os.Stat(filepath.Join(subDir, requested)); err == nil {
			return "", fmt.Errorf("archive folder %q already exists", requested)
		}
		return requested, nil
	}
	return inferArchiveName(subDir, variant)
}

func inferArchiveName(subDir, variant string) (string, error) {
	meta, _ := readSkillMeta(filepath.Join(subDir, "primary", "SKILL.md"), "previous-primary")
	candidate := meta.name
	if validateSegment("archive_name", candidate) != nil || candidate == "primary" || candidate == variant {
		candidate = "previous-primary"
	}
	if _, err := os.Stat(filepath.Join(subDir, candidate)); err == nil {
		candidate += "-prev"
	}
	if _, err := os.Stat(filepath.Join(subDir, candidate)); err == nil {
		return "", fmt.Errorf("archive folder %q already exists; specify archive_name explicitly", candidate)
	}
	return candidate, nil
}

func swapVariantDirs(subDir, variant, archiveName string) error {
	primaryDir := filepath.Join(subDir, "primary")
	archiveDir := filepath.Join(subDir, archiveName)
	variantDir := filepath.Join(subDir, variant)
	if err := os.Rename(primaryDir, archiveDir); err != nil {
		return err
	}
	return os.Rename(variantDir, primaryDir)
}

func finalizePromotion(rootDir string, manifest Manifest, target Target, archiveName string) (PromoteResult, error) {
	primaryRel := onDemandSkillRel(Target{Category: target.Category, Subcategory: target.Subcategory, Variant: "primary"})
	taskKey, _, _ := findTaskEntry(manifest.Tasks, target.Category, target.Subcategory)
	if taskKey == "" {
		taskKey = target.Category + "/" + target.Subcategory + ": " + target.Subcategory
	}
	manifest.Tasks[taskKey] = primaryRel
	if err := saveManifest(rootDir, manifest); err != nil {
		return PromoteResult{}, err
	}
	syncedDocs, syncedAgents, err := runPostPromoteSync(rootDir)
	if err != nil {
		return PromoteResult{}, err
	}
	return PromoteResult{
		Category:     target.Category,
		Subcategory:  target.Subcategory,
		Promoted:     target.Variant,
		ArchivedAs:   archiveName,
		ActivePath:   primaryRel,
		SyncedDocs:   syncedDocs,
		SyncedAgents: syncedAgents,
		Reminder:     buildPromoteReminder(syncedDocs, syncedAgents),
	}, nil
}

func runPostPromoteSync(rootDir string) (bool, bool, error) {
	syncedDocs, err := runToolIfPresent(rootDir, "skills/writing/documentation/primary/scripts", "./cmd/docsync/main.go")
	if err != nil {
		return false, false, err
	}
	syncedAgents, err := runToolIfPresent(rootDir, "skills/meta/skill-writing/primary/scripts", "./cmd/agentstree/main.go")
	if err != nil {
		return syncedDocs, false, err
	}
	return syncedDocs, syncedAgents, nil
}

func runToolIfPresent(rootDir, scriptsRel, mainRel string) (bool, error) {
	scriptsDir := filepath.Join(rootDir, filepath.FromSlash(scriptsRel))
	if !fileExists(scriptsDir, strings.TrimPrefix(mainRel, "./")) {
		return false, nil
	}
	if err := syncToolRunner(scriptsDir, mainRel, rootDir); err != nil {
		return false, err
	}
	return true, nil
}

func defaultSyncToolRunner(scriptsDir, mainRel, rootDir string) error {
	cmd := exec.Command("go", "run", mainRel, "-root", rootDir)
	cmd.Dir = scriptsDir
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s failed: %w (%s)", mainRel, err, strings.TrimSpace(string(output)))
	}
	return nil
}

func buildPromoteReminder(syncedDocs, syncedAgents bool) string {
	if syncedDocs && syncedAgents {
		return "Synced docs/ (docsync) and AGENTS.md (agentstree) automatically."
	}
	return "Re-sync AGENTS.md (agentstree) and docs/ (docsync) to reflect the new primary skill."
}
