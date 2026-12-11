// Package impl contains the implementation for generating hierarchical AGENTS.md files.
package impl

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Config defines the configuration for synchronizing AGENTS.md files.
type Config struct {
	RootDir string
	DryRun  bool
}

// FolderNode represents a single directory and its recursive subdirectories.
type FolderNode struct {
	RelPath    string   `json:"rel_path"`
	AbsPath    string   `json:"abs_path"`
	IsRoot     bool     `json:"is_root"`
	Subfolders []string `json:"subfolders"`
}

// RootNavigationNotice is the mandatory explanation required at the top-level AGENTS.md.
const RootNavigationNotice = "Agents can rely on the AGENTS.md file in any given folder to learn about what that folder does plus what is below it."

// Sync walks RootDir, parses optional JSON descriptions from r, writes AGENTS.md
// files to every non-hidden folder, and emits a JSON summary to w.
func Sync(r io.Reader, w io.Writer, cfg Config) ([]FolderNode, error) {
	custom, err := readCustomDescriptions(r)
	if err != nil {
		return nil, err
	}
	dirs, err := collectDirectories(cfg.RootDir)
	if err != nil {
		return nil, err
	}
	nodes := buildFolderNodes(cfg.RootDir, dirs)
	descriptions := buildDescriptions(cfg.RootDir, nodes, custom)
	if err := writeNodes(nodes, descriptions, cfg.DryRun); err != nil {
		return nil, err
	}
	return nodes, writeSummary(w, nodes)
}

func readCustomDescriptions(r io.Reader) (map[string]string, error) {
	if r == nil {
		return nil, nil
	}
	data, err := io.ReadAll(r)
	if err != nil || len(strings.TrimSpace(string(data))) == 0 {
		return nil, err
	}
	var custom map[string]string
	if err := json.Unmarshal(data, &custom); err != nil {
		return nil, err
	}
	return custom, nil
}

func buildDescriptions(rootDir string, nodes []FolderNode, custom map[string]string) map[string]string {
	result := defaultDescriptions()
	applyAlwaysOnDescriptions(rootDir, nodes, result)
	for k, v := range custom {
		result[k] = v
	}
	return result
}

func applyAlwaysOnDescriptions(rootDir string, nodes []FolderNode, dest map[string]string) {
	alwaysOn := map[string]bool{}
	for _, node := range nodes {
		parts := strings.Split(node.RelPath, "/")
		if len(parts) == 2 && parts[0] == "skills" && isRegularFile(filepath.Join(rootDir, "skills", parts[1], "SKILL.md")) {
			alwaysOn[parts[1]] = true
			dest[node.RelPath] = fmt.Sprintf("Always-on skill directory for %s.", parts[1])
		}
	}
	for _, node := range nodes {
		parts := strings.Split(node.RelPath, "/")
		if len(parts) >= 3 && parts[0] == "skills" && alwaysOn[parts[1]] {
			if _, isCode := inferCodeDescription(node.RelPath); !isCode {
				dest[node.RelPath] = fmt.Sprintf("Contains components and resources for %s.", parts[len(parts)-1])
			}
		}
	}
}

func isRegularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func collectDirectories(rootDir string) ([]string, error) {
	cleanRoot := filepath.Clean(rootDir)
	var dirs []string
	err := filepath.WalkDir(cleanRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if shouldSkipDir(path, cleanRoot, d) {
			return filepath.SkipDir
		}
		if d.IsDir() {
			dirs = append(dirs, path)
		}
		return nil
	})
	sort.Strings(dirs)
	return dirs, err
}

func shouldSkipDir(path, rootDir string, d fs.DirEntry) bool {
	return path != rootDir && d.IsDir() && strings.HasPrefix(d.Name(), ".")
}

func buildFolderNodes(rootDir string, dirs []string) []FolderNode {
	nodes := make([]FolderNode, 0, len(dirs))
	for _, dir := range dirs {
		rel, _ := filepath.Rel(rootDir, dir)
		rel = filepath.ToSlash(rel)
		nodes = append(nodes, FolderNode{
			RelPath:    rel,
			AbsPath:    dir,
			IsRoot:     rel == ".",
			Subfolders: findSubfolders(dir, dirs),
		})
	}
	return nodes
}

func findSubfolders(parent string, allDirs []string) []string {
	var subs []string
	prefix := filepath.Clean(parent) + string(filepath.Separator)
	for _, candidate := range allDirs {
		cleanCand := filepath.Clean(candidate)
		if strings.HasPrefix(cleanCand, prefix) {
			rel, _ := filepath.Rel(parent, cleanCand)
			subs = append(subs, filepath.ToSlash(rel))
		}
	}
	sort.Strings(subs)
	return subs
}

func writeNodes(nodes []FolderNode, descriptions map[string]string, dryRun bool) error {
	if dryRun {
		return nil
	}
	for _, node := range nodes {
		content := RenderAgentsMarkdown(node, descriptions)
		target := filepath.Join(node.AbsPath, "AGENTS.md")
		if err := os.WriteFile(target, []byte(content), 0644); err != nil {
			return err
		}
	}
	return nil
}

func writeSummary(w io.Writer, nodes []FolderNode) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(nodes)
}

// RenderAgentsMarkdown formats the AGENTS.md content for a single FolderNode.
func RenderAgentsMarkdown(node FolderNode, descriptions map[string]string) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("# AGENTS.md - %s\n\n", displayTitle(node)))
	if node.IsRoot {
		b.WriteString(RootNavigationNotice + "\n\n")
	}
	b.WriteString("## Folder Overview\n\n")
	b.WriteString(describeFolder(node.RelPath, descriptions) + "\n\n")
	b.WriteString("## Subfolders\n\n")
	b.WriteString(renderSubfolderList(node, descriptions))
	return b.String()
}

func displayTitle(node FolderNode) string {
	if !node.IsRoot {
		return node.RelPath
	}
	base := filepath.Base(filepath.Clean(node.AbsPath))
	if base == "." || base == string(filepath.Separator) {
		return "LLM/"
	}
	return base + "/"
}

func renderSubfolderList(node FolderNode, descriptions map[string]string) string {
	if len(node.Subfolders) == 0 {
		return "This folder has no subfolders.\n"
	}
	var b strings.Builder
	for _, sub := range node.Subfolders {
		fullRel := joinRel(node.RelPath, sub)
		desc := describeFolder(fullRel, descriptions)
		b.WriteString(fmt.Sprintf("- `%s/`: %s\n", sub, desc))
	}
	return b.String()
}

func joinRel(parentRel, sub string) string {
	if parentRel == "." {
		return sub
	}
	return parentRel + "/" + sub
}

func describeFolder(relPath string, descriptions map[string]string) string {
	if desc, ok := descriptions[relPath]; ok && desc != "" {
		return desc
	}
	return inferFolderDescription(relPath)
}

func inferFolderDescription(relPath string) string {
	if strings.HasPrefix(relPath, "docs/") {
		target := strings.TrimPrefix(relPath, "docs/")
		return fmt.Sprintf("Human-readable documentation mirroring the %s folder.", target)
	}
	if desc, ok := inferCodeDescription(relPath); ok {
		return desc
	}
	if desc, ok := inferSkillsDescription(relPath); ok {
		return desc
	}
	parts := strings.Split(relPath, "/")
	return fmt.Sprintf("Contains components and resources for %s.", parts[len(parts)-1])
}

func inferCodeDescription(relPath string) (string, bool) {
	parts := strings.Split(relPath, "/")
	last := parts[len(parts)-1]
	if last == "impl" && len(parts) >= 2 {
		return fmt.Sprintf("Concrete implementation and unit tests for the %s package.", parts[len(parts)-2]), true
	}
	if last == "cmd" {
		return "Command-line entrypoints for pipeable Go scripts.", true
	}
	if last == "scripts" {
		return "Go automation scripts and packages for factual processing and validation.", true
	}
	if len(parts) >= 2 && parts[len(parts)-2] == "cmd" {
		return fmt.Sprintf("CLI entrypoint package for the %s command.", last), true
	}
	if len(parts) >= 2 && parts[len(parts)-2] == "scripts" {
		return fmt.Sprintf("Public API package for %s.", last), true
	}
	return "", false
}

func inferSkillsDescription(relPath string) (string, bool) {
	parts := strings.Split(relPath, "/")
	if len(parts) < 2 || parts[0] != "skills" {
		return "", false
	}
	switch len(parts) {
	case 2:
		return fmt.Sprintf("On-demand skill category grouping %s subcategories.", parts[1]), true
	case 3:
		return fmt.Sprintf("Subcategory for %s skills with a primary baseline and optional alternatives.", parts[2]), true
	case 4:
		return describeVariant(parts[1], parts[2], parts[3]), true
	}
	return "", false
}

func describeVariant(category, subcategory, variant string) string {
	if variant == "primary" {
		return fmt.Sprintf("Primary baseline skill variant for %s/%s.", category, subcategory)
	}
	return fmt.Sprintf("Alternative skill variant %s for A/B testing in %s/%s.", variant, category, subcategory)
}

func defaultDescriptions() map[string]string {
	return map[string]string{
		".":                                  "Root LLM2 framework directory holding the hub skill, active manifest, skills tree, and mirrored human docs.",
		"skills":                             "Root directory containing always-on and on-demand agent skills.",
		"skills/coding":                      "On-demand skill category for software planning, engineering workflows, and code generation.",
		"skills/coding/planning":             "Subcategory for architecture design, project phasing, and specification planning skills.",
		"skills/coding/engineering-workflow": "Subcategory for plan execution, Git branching, TDD, and code review workflow skills.",
		"skills/coding/code-generation":      "Subcategory for Go code generation, scaffolding, and structural linting skills.",
		"skills/writing":                     "On-demand skill category for human-readable documentation and prose skills.",
		"skills/writing/documentation":       "Subcategory for human-readable documentation, API extraction, and mirrored docs skills.",
		"skills/meta":                        "On-demand skill category for authoring, auditing, and managing framework skills.",
		"skills/meta/skill-writing":          "Subcategory for creating, scaffolding, and auditing LLM2 skills.",
		"skills/meta/skill-management":       "Subcategory for toggling active skills, promoting alternatives, and running the skill dashboard.",
		"docs":                               "Mirrored human-readable documentation tree corresponding to framework source and skill files.",
		"docs/agents":                        "Agent configuration documents and task trackers stored alongside mirrored documentation.",
	}
}
