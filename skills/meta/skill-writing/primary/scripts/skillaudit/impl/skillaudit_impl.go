// Package impl implements the LLM2 compliance auditor.
package impl

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"example.com/llm/skill-creator/scripts/agentstree"
)

var safeSegmentPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

// Config configures the LLM2 skill auditor.
type Config struct {
	RootDir        string   `json:"root_dir"`
	RequiredSkills []string `json:"required_skills"`
}

// Report summarizes all audit checks and violations.
type Report struct {
	Valid      bool     `json:"valid"`
	CheckedDir int      `json:"checked_dirs"`
	Violations []string `json:"violations"`
}

type skillManifest struct {
	AlwaysOn []string          `json:"always_on"`
	Tasks    map[string]string `json:"tasks"`
}

type discoveredSkill struct {
	RelDir      string
	AbsDir      string
	Activation  string
	Category    string
	Subcategory string
	Variant     string
	Name        string
}

// Audit reads optional JSON Config overrides from r, audits RootDir, and writes Report to w.
func Audit(r io.Reader, w io.Writer, cfg Config) (Report, error) {
	mergedCfg, err := mergeConfig(r, cfg)
	if err != nil {
		return Report{}, err
	}
	var syncBuf bytes.Buffer
	nodes, err := agentstree.Sync(nil, &syncBuf, agentstree.Config{RootDir: mergedCfg.RootDir, DryRun: true})
	if err != nil {
		return Report{}, err
	}
	violations := collectViolations(mergedCfg, nodes)
	rep := Report{
		Valid:      len(violations) == 0,
		CheckedDir: len(nodes),
		Violations: violations,
	}
	return rep, encodeReport(w, rep)
}

func mergeConfig(r io.Reader, base Config) (Config, error) {
	if r == nil {
		return base, nil
	}
	data, err := io.ReadAll(r)
	if err != nil || len(strings.TrimSpace(string(data))) == 0 {
		return base, err
	}
	var override Config
	if err := json.Unmarshal(data, &override); err != nil {
		return base, err
	}
	if override.RootDir != "" {
		base.RootDir = override.RootDir
	}
	if len(override.RequiredSkills) > 0 {
		base.RequiredSkills = override.RequiredSkills
	}
	return base, nil
}

func collectViolations(cfg Config, nodes []agentstree.FolderNode) []string {
	var violations []string
	violations = append(violations, checkAgentsNodes(nodes)...)
	violations = append(violations, checkRootHub(cfg.RootDir)...)
	activeCounts, manifestOK, manifestViolations := checkManifest(cfg.RootDir)
	violations = append(violations, manifestViolations...)
	skills, skillViolations := discoverAndCheckSkills(cfg.RootDir, activeCounts, manifestOK)
	violations = append(violations, skillViolations...)
	violations = append(violations, checkSkillScripts(skills, cfg.RequiredSkills)...)
	return violations
}

func checkAgentsNodes(nodes []agentstree.FolderNode) []string {
	var violations []string
	for _, node := range nodes {
		violations = append(violations, checkSingleNode(node)...)
	}
	return violations
}

func checkSingleNode(node agentstree.FolderNode) []string {
	data, err := os.ReadFile(filepath.Join(node.AbsPath, "AGENTS.md"))
	if err != nil {
		return []string{fmt.Sprintf("missing AGENTS.md in %s", node.RelPath)}
	}
	text := string(data)
	var v []string
	if node.IsRoot && !strings.Contains(text, "rely on the AGENTS.md file in any given folder") {
		v = append(v, "root AGENTS.md missing navigation reliance statement")
	}
	if containsAPILeakage(text) {
		v = append(v, fmt.Sprintf("AGENTS.md in %s contains forbidden API information", node.RelPath))
	}
	for _, sub := range node.Subfolders {
		if !strings.Contains(text, sub) {
			v = append(v, fmt.Sprintf("AGENTS.md in %s missing subfolder %s", node.RelPath, sub))
		}
	}
	return v
}

func containsAPILeakage(text string) bool {
	return strings.Contains(text, "```") ||
		strings.Contains(text, "| API Call |") ||
		strings.Contains(text, "func ")
}

func checkRootHub(rootDir string) []string {
	data, err := os.ReadFile(filepath.Join(rootDir, "SKILL.md"))
	if err != nil {
		return []string{"root SKILL.md is missing"}
	}
	text := string(data)
	var v []string
	if !strings.Contains(text, "skills.json") {
		v = append(v, "root SKILL.md does not reference skills.json")
	}
	return append(v, checkRootFrontmatter(text)...)
}

func checkRootFrontmatter(text string) []string {
	fields, ok := parseFrontmatter(text)
	if !ok {
		return []string{"root SKILL.md has invalid YAML frontmatter"}
	}
	var v []string
	if strings.TrimSpace(fields["name"]) == "" {
		v = append(v, "root SKILL.md missing name")
	}
	if strings.TrimSpace(fields["activation"]) != "always-on" {
		v = append(v, "root SKILL.md activation must be always-on")
	}
	if strings.TrimSpace(fields["description"]) == "" {
		v = append(v, "root SKILL.md missing description")
	}
	return v
}

func checkManifest(rootDir string) (map[string]int, bool, []string) {
	data, err := os.ReadFile(filepath.Join(rootDir, "skills.json"))
	if err != nil {
		return nil, false, []string{"root skills.json is missing"}
	}
	var m skillManifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, false, []string{fmt.Sprintf("root skills.json failed to parse: %v", err)}
	}
	if m.AlwaysOn == nil || m.Tasks == nil {
		return nil, false, []string{"root skills.json missing required always_on or tasks fields"}
	}
	var v []string
	v = append(v, validateAlwaysOnEntries(rootDir, m.AlwaysOn)...)
	activeCounts, taskViolations := validateTaskEntries(rootDir, m.Tasks)
	v = append(v, taskViolations...)
	return activeCounts, true, v
}

func validateAlwaysOnEntries(rootDir string, entries []string) []string {
	seen := map[string]bool{}
	var v []string
	for _, rel := range entries {
		norm := filepath.ToSlash(rel)
		if seen[norm] {
			v = append(v, fmt.Sprintf("duplicate always_on entry in skills.json: %s", norm))
			continue
		}
		seen[norm] = true
		if !isValidAlwaysOnTarget(rootDir, norm) {
			v = append(v, fmt.Sprintf("invalid always_on entry in skills.json: %s", rel))
		}
	}
	return v
}

func isValidAlwaysOnTarget(rootDir, rel string) bool {
	parts := strings.Split(filepath.ToSlash(rel), "/")
	if len(parts) != 3 || parts[0] != "skills" || !isSafeSegment(parts[1]) || isLegacyWrapper(parts[1]) || parts[2] != "SKILL.md" {
		return false
	}
	return isExistingFile(filepath.Join(rootDir, filepath.FromSlash(rel)))
}

func validateTaskEntries(rootDir string, tasks map[string]string) (map[string]int, []string) {
	keys := make([]string, 0, len(tasks))
	for k := range tasks {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	counts := map[string]int{}
	var v []string
	for _, key := range keys {
		cat, subcat, ok := parseTaskKey(key)
		if !ok {
			v = append(v, fmt.Sprintf("invalid task key in skills.json: %s", key))
			continue
		}
		counts[cat+"/"+subcat]++
		if !isValidOnDemandTarget(rootDir, cat, subcat, tasks[key]) {
			v = append(v, fmt.Sprintf("invalid task target for %s/%s: %s", cat, subcat, tasks[key]))
		}
	}
	return counts, v
}

func parseTaskKey(key string) (string, string, bool) {
	idx := strings.Index(key, ": ")
	if idx <= 0 {
		return "", "", false
	}
	scope := key[:idx]
	desc := strings.TrimSpace(key[idx+2:])
	if desc == "" {
		return "", "", false
	}
	parts := strings.Split(scope, "/")
	if len(parts) != 2 || !isSafeSegment(parts[0]) || isLegacyWrapper(parts[0]) || !isSafeSegment(parts[1]) {
		return "", "", false
	}
	return parts[0], parts[1], true
}

func isValidOnDemandTarget(rootDir, cat, subcat, rel string) bool {
	parts := strings.Split(filepath.ToSlash(rel), "/")
	if len(parts) != 5 || parts[0] != "skills" {
		return false
	}
	if parts[1] != cat || parts[2] != subcat || !isSafeSegment(parts[3]) || parts[4] != "SKILL.md" {
		return false
	}
	if isExistingFile(filepath.Join(rootDir, "skills", cat, "SKILL.md")) {
		return false
	}
	return isExistingFile(filepath.Join(rootDir, filepath.FromSlash(rel)))
}

func isExistingFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func isExistingDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func isSafeSegment(v string) bool {
	return safeSegmentPattern.MatchString(v)
}

func isLegacyWrapper(v string) bool {
	return v == "always-on" || v == "on-demand"
}

func discoverAndCheckSkills(rootDir string, activeCounts map[string]int, manifestOK bool) ([]discoveredSkill, []string) {
	all, v := discoverSkills(rootDir, activeCounts, manifestOK)
	for i := range all {
		v = append(v, checkSkillFrontmatter(&all[i])...)
	}
	return all, v
}

func discoverSkills(rootDir string, activeCounts map[string]int, manifestOK bool) ([]discoveredSkill, []string) {
	base := filepath.Join(rootDir, "skills")
	var skills []discoveredSkill
	v := findStrayJSON(rootDir, base)
	for _, name := range listSubdirs(base) {
		if isLegacyWrapper(name) {
			v = append(v, fmt.Sprintf("legacy wrapper directory under skills/ is forbidden: skills/%s", name))
			continue
		}
		if !isSafeSegment(name) {
			v = append(v, fmt.Sprintf("unsafe directory name under skills/: %s", name))
		}
		dir := filepath.Join(base, name)
		if isExistingFile(filepath.Join(dir, "SKILL.md")) {
			skills = append(skills, discoveredSkill{
				RelDir:     "skills/" + name,
				AbsDir:     dir,
				Activation: "always-on",
			})
			continue
		}
		catSkills, catV := checkCategory(rootDir, name, activeCounts, manifestOK)
		skills = append(skills, catSkills...)
		v = append(v, catV...)
	}
	return skills, v
}

func checkCategory(rootDir, cat string, activeCounts map[string]int, manifestOK bool) ([]discoveredSkill, []string) {
	catDir := filepath.Join(rootDir, "skills", cat)
	subcats := listSubdirs(catDir)
	if len(subcats) == 0 {
		return nil, []string{fmt.Sprintf("empty category directory under skills: %s", cat)}
	}
	var skills []discoveredSkill
	var v []string
	for _, subcat := range subcats {
		subSkills, subV := checkSubcategory(rootDir, cat, subcat, activeCounts, manifestOK)
		skills = append(skills, subSkills...)
		v = append(v, subV...)
	}
	return skills, v
}

func findStrayJSON(rootDir, dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var v []string
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		full := filepath.Join(dir, entry.Name())
		if entry.IsDir() {
			v = append(v, findStrayJSON(rootDir, full)...)
			continue
		}
		if strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
			rel, _ := filepath.Rel(rootDir, full)
			v = append(v, fmt.Sprintf("forbidden JSON file under skills: %s", filepath.ToSlash(rel)))
		}
	}
	return v
}

func checkSubcategory(rootDir, cat, subcat string, activeCounts map[string]int, manifestOK bool) ([]discoveredSkill, []string) {
	subcatDir := filepath.Join(rootDir, "skills", cat, subcat)
	var v []string
	if !isExistingFile(filepath.Join(subcatDir, "primary", "SKILL.md")) {
		v = append(v, fmt.Sprintf("subcategory %s/%s missing primary/SKILL.md", cat, subcat))
	}
	if manifestOK {
		count := activeCounts[cat+"/"+subcat]
		if count == 0 {
			v = append(v, fmt.Sprintf("subcategory %s/%s has no active entry in skills.json tasks", cat, subcat))
		} else if count > 1 {
			v = append(v, fmt.Sprintf("subcategory %s/%s has %d active entries in skills.json tasks", cat, subcat, count))
		}
	}
	var skills []discoveredSkill
	for _, variant := range listSubdirs(subcatDir) {
		skills = append(skills, discoveredSkill{
			RelDir:      fmt.Sprintf("skills/%s/%s/%s", cat, subcat, variant),
			AbsDir:      filepath.Join(subcatDir, variant),
			Activation:  "on-demand",
			Category:    cat,
			Subcategory: subcat,
			Variant:     variant,
		})
	}
	return skills, v
}

func checkSkillFrontmatter(skill *discoveredSkill) []string {
	data, err := os.ReadFile(filepath.Join(skill.AbsDir, "SKILL.md"))
	if err != nil {
		return []string{fmt.Sprintf("skill %s missing SKILL.md", skill.RelDir)}
	}
	fields, ok := parseFrontmatter(string(data))
	if !ok {
		return []string{fmt.Sprintf("skill %s SKILL.md has invalid YAML frontmatter", skill.RelDir)}
	}
	skill.Name = strings.TrimSpace(fields["name"])
	return validateFrontmatterFields(*skill, fields)
}

func validateFrontmatterFields(skill discoveredSkill, fields map[string]string) []string {
	var v []string
	if strings.TrimSpace(fields["name"]) == "" {
		v = append(v, fmt.Sprintf("skill %s SKILL.md missing name", skill.RelDir))
	}
	if strings.TrimSpace(fields["activation"]) != skill.Activation {
		v = append(v, fmt.Sprintf("skill %s SKILL.md activation must be %s", skill.RelDir, skill.Activation))
	}
	if strings.TrimSpace(fields["description"]) == "" {
		v = append(v, fmt.Sprintf("skill %s SKILL.md missing description", skill.RelDir))
	}
	if skill.Activation == "on-demand" {
		if strings.TrimSpace(fields["category"]) != skill.Category {
			v = append(v, fmt.Sprintf("skill %s SKILL.md category must match %s", skill.RelDir, skill.Category))
		}
		if strings.TrimSpace(fields["subcategory"]) != skill.Subcategory {
			v = append(v, fmt.Sprintf("skill %s SKILL.md subcategory must match %s", skill.RelDir, skill.Subcategory))
		}
	}
	return v
}

func parseFrontmatter(text string) (map[string]string, bool) {
	normalized := strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	if len(lines) < 3 || strings.TrimSpace(lines[0]) != "---" {
		return nil, false
	}
	fields := map[string]string{}
	currentKey := ""
	for _, line := range lines[1:] {
		if strings.TrimSpace(line) == "---" {
			return fields, true
		}
		currentKey = parseFrontmatterLine(line, currentKey, fields)
	}
	return nil, false
}

func parseFrontmatterLine(line, currentKey string, fields map[string]string) string {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || strings.HasPrefix(trimmed, "#") {
		return currentKey
	}
	if (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")) && currentKey != "" {
		fields[currentKey] = strings.TrimSpace(fields[currentKey] + " " + trimmed)
		return currentKey
	}
	idx := strings.Index(line, ":")
	if idx <= 0 {
		return ""
	}
	key := strings.TrimSpace(line[:idx])
	val := strings.TrimSpace(line[idx+1:])
	if val == ">-" || val == ">" || val == "|-" || val == "|" {
		fields[key] = ""
		return key
	}
	fields[key] = strings.Trim(val, `"'`)
	return key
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

func checkSkillScripts(skills []discoveredSkill, required []string) []string {
	requiredDirs := map[string]bool{}
	var v []string
	for _, req := range required {
		matched, ok := findRequiredSkill(skills, req)
		if !ok {
			v = append(v, fmt.Sprintf("required skill %s not found", req))
			continue
		}
		requiredDirs[matched.RelDir] = true
	}
	for _, skill := range skills {
		scriptsDir := filepath.Join(skill.AbsDir, "scripts")
		if isExistingDir(scriptsDir) || requiredDirs[skill.RelDir] {
			data, err := os.ReadFile(filepath.Join(scriptsDir, "go.mod"))
			if err != nil {
				v = append(v, fmt.Sprintf("skill %s missing scripts/go.mod", skill.RelDir))
				continue
			}
			v = append(v, checkGoModDecoupling(skill, string(data))...)
		}
	}
	return v
}

func checkGoModDecoupling(skill discoveredSkill, content string) []string {
	modPath := extractGoModPath(content)
	if modPath == "" {
		return nil
	}
	for _, seg := range strings.Split(modPath, "/") {
		if seg == "primary" || (skill.Variant != "" && seg == skill.Variant) {
			return []string{fmt.Sprintf("skill %s scripts/go.mod module path %q must not embed variant folder name", skill.RelDir, modPath)}
		}
	}
	return nil
}

func extractGoModPath(content string) string {
	for _, line := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == "module" {
			return fields[1]
		}
	}
	return ""
}

func findRequiredSkill(skills []discoveredSkill, req string) (discoveredSkill, bool) {
	norm := filepath.ToSlash(strings.TrimSpace(req))
	for _, skill := range skills {
		if skill.RelDir == norm || (skill.Name != "" && skill.Name == norm) {
			return skill, true
		}
	}
	return discoveredSkill{}, false
}

func encodeReport(w io.Writer, rep Report) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(rep)
}
