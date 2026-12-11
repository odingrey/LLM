// Package impl implements disk scanning, YAML frontmatter parsing, and safe file reads for LLM2 skills.
package impl

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Scan reads skills.json and discovers all always-on and on-demand skills under rootDir.
func Scan(rootDir string) (State, error) {
	manifest, err := loadManifest(rootDir)
	if err != nil {
		return State{}, err
	}
	alwaysOn, cats := scanSkillsDir(rootDir, manifest)
	return State{AlwaysOn: alwaysOn, Categories: cats}, nil
}

func scanSkillsDir(rootDir string, manifest Manifest) ([]AlwaysOnSkill, []Category) {
	skillsDir := filepath.Join(rootDir, "skills")
	entries, err := os.ReadDir(skillsDir)
	if err != nil {
		return []AlwaysOnSkill{}, []Category{}
	}
	enabled := enabledAlwaysOnSet(manifest.AlwaysOn)
	alwaysOn := make([]AlwaysOnSkill, 0, len(entries))
	cats := make([]Category, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if skill, ok := tryScanAlwaysOn(skillsDir, e.Name(), enabled); ok {
			alwaysOn = append(alwaysOn, skill)
			continue
		}
		cats = append(cats, Category{Name: e.Name(), Subcategories: scanSubcategories(skillsDir, e.Name(), manifest.Tasks)})
	}
	sort.Slice(alwaysOn, func(i, j int) bool { return alwaysOn[i].Name < alwaysOn[j].Name })
	sort.Slice(cats, func(i, j int) bool { return cats[i].Name < cats[j].Name })
	return alwaysOn, cats
}

func enabledAlwaysOnSet(active []string) map[string]bool {
	enabled := make(map[string]bool, len(active))
	for _, p := range active {
		enabled[filepath.ToSlash(p)] = true
	}
	return enabled
}

func tryScanAlwaysOn(skillsDir, name string, enabled map[string]bool) (AlwaysOnSkill, bool) {
	meta, ok := readSkillMeta(filepath.Join(skillsDir, name, "SKILL.md"), name)
	if !ok {
		return AlwaysOnSkill{}, false
	}
	rel := alwaysOnSkillRel(name)
	return AlwaysOnSkill{
		Name:        name,
		Path:        rel,
		Description: meta.description,
		Enabled:     enabled[rel],
	}, true
}

func scanSubcategories(skillsDir, cat string, tasks map[string]string) []Subcategory {
	catDir := filepath.Join(skillsDir, cat)
	entries, _ := os.ReadDir(catDir)
	subs := make([]Subcategory, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		subs = append(subs, buildSubcategory(catDir, cat, e.Name(), tasks))
	}
	sort.Slice(subs, func(i, j int) bool { return subs[i].Name < subs[j].Name })
	return subs
}

func buildSubcategory(catDir, cat, sub string, tasks map[string]string) Subcategory {
	taskKey, taskDesc, activePath := findTaskEntry(tasks, cat, sub)
	variants, activeVariant := scanVariants(filepath.Join(catDir, sub), cat, sub, activePath)
	return Subcategory{
		Category:      cat,
		Name:          sub,
		TaskKey:       taskKey,
		Task:          taskDesc,
		ActiveVariant: activeVariant,
		Variants:      variants,
	}
}

func scanVariants(subDir, cat, sub, activePath string) ([]Variant, string) {
	entries, _ := os.ReadDir(subDir)
	variants := make([]Variant, 0, len(entries))
	activeVariant := ""
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		meta, ok := readSkillMeta(filepath.Join(subDir, e.Name(), "SKILL.md"), e.Name())
		if !ok {
			continue
		}
		rel := onDemandSkillRel(Target{Category: cat, Subcategory: sub, Variant: e.Name()})
		active := rel == filepath.ToSlash(activePath)
		if active {
			activeVariant = e.Name()
		}
		variants = append(variants, Variant{
			Folder:      e.Name(),
			Name:        meta.name,
			Path:        rel,
			Description: meta.description,
			IsPrimary:   e.Name() == "primary",
			Active:      active,
		})
	}
	sortVariants(variants)
	return variants, activeVariant
}

func sortVariants(variants []Variant) {
	sort.Slice(variants, func(i, j int) bool {
		if variants[i].IsPrimary != variants[j].IsPrimary {
			return variants[i].IsPrimary
		}
		return variants[i].Folder < variants[j].Folder
	})
}

func findTaskEntry(tasks map[string]string, cat, sub string) (string, string, string) {
	prefix := cat + "/" + sub
	keys := make([]string, 0, len(tasks))
	for k := range tasks {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if k == prefix {
			return k, "", tasks[k]
		}
		if strings.HasPrefix(k, prefix+":") {
			return k, strings.TrimSpace(strings.TrimPrefix(k, prefix+":")), tasks[k]
		}
	}
	return "", "", ""
}

type skillMeta struct {
	name        string
	description string
}

func readSkillMeta(path, fallbackName string) (skillMeta, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return skillMeta{}, false
	}
	fields := parseFrontmatter(string(data))
	name := fields["name"]
	if name == "" {
		name = fallbackName
	}
	return skillMeta{name: name, description: fields["description"]}, true
}

func parseFrontmatter(content string) map[string]string {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	if len(lines) < 3 || strings.TrimSpace(lines[0]) != "---" {
		return map[string]string{}
	}
	fields := map[string]string{}
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			break
		}
		k, v, next := parseFrontmatterField(lines, i)
		if k != "" {
			fields[k] = v
		}
		i = next
	}
	return fields
}

func parseFrontmatterField(lines []string, idx int) (string, string, int) {
	parts := strings.SplitN(lines[idx], ":", 2)
	if len(parts) != 2 {
		return "", "", idx
	}
	key := strings.TrimSpace(parts[0])
	val := strings.TrimSpace(parts[1])
	if val == ">" || val == ">-" || val == "|" || val == "|-" {
		return collectBlockScalar(lines, idx, key)
	}
	return key, trimQuotes(val), idx
}

func collectBlockScalar(lines []string, idx int, key string) (string, string, int) {
	var chunks []string
	next := idx
	for j := idx + 1; j < len(lines); j++ {
		if strings.TrimSpace(lines[j]) == "---" || (len(lines[j]) > 0 && lines[j][0] != ' ' && lines[j][0] != '\t') {
			break
		}
		if trimmed := strings.TrimSpace(lines[j]); trimmed != "" {
			chunks = append(chunks, trimmed)
		}
		next = j
	}
	return key, strings.Join(chunks, " "), next
}

func trimQuotes(s string) string {
	if len(s) >= 2 && ((s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'')) {
		return s[1 : len(s)-1]
	}
	return s
}

// ReadFile safely reads an allowed .md or .json file strictly inside rootDir.
func ReadFile(rootDir, relPath string) (FileContent, error) {
	cleaned, err := sanitizeRelPath(relPath)
	if err != nil {
		return FileContent{}, err
	}
	absTarget, err := resolveContainedPath(rootDir, cleaned)
	if err != nil {
		return FileContent{}, err
	}
	data, err := os.ReadFile(absTarget)
	if err != nil {
		return FileContent{}, err
	}
	return FileContent{Path: cleaned, Content: string(data)}, nil
}

func sanitizeRelPath(relPath string) (string, error) {
	trimmed := strings.TrimSpace(relPath)
	if trimmed == "" || filepath.IsAbs(trimmed) || strings.HasPrefix(trimmed, "/") || strings.HasPrefix(trimmed, `\`) {
		return "", fmt.Errorf("invalid relative path: %q", relPath)
	}
	slash := filepath.ToSlash(filepath.Clean(filepath.FromSlash(trimmed)))
	if hasForbiddenSegment(slash) {
		return "", fmt.Errorf("forbidden path segment in %q", relPath)
	}
	ext := strings.ToLower(filepath.Ext(slash))
	if ext != ".md" && ext != ".json" {
		return "", fmt.Errorf("only .md and .json files may be read: %q", relPath)
	}
	return slash, nil
}

func hasForbiddenSegment(slashPath string) bool {
	for _, seg := range strings.Split(slashPath, "/") {
		if seg == "" || seg == "." || seg == ".." || strings.HasPrefix(seg, ".") {
			return true
		}
	}
	return false
}

func resolveContainedPath(rootDir, cleaned string) (string, error) {
	absRoot, err := filepath.EvalSymlinks(rootDir)
	if err != nil {
		return "", err
	}
	absTarget, err := filepath.EvalSymlinks(filepath.Join(absRoot, filepath.FromSlash(cleaned)))
	if err != nil {
		return "", err
	}
	rel, _ := filepath.Rel(absRoot, absTarget)
	relSlash := filepath.ToSlash(rel)
	if filepath.IsAbs(rel) || hasForbiddenSegment(relSlash) {
		return "", fmt.Errorf("path escapes root directory: %q", cleaned)
	}
	return absTarget, nil
}
