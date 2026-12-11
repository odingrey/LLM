// Package impl implements synchronization and validation for mirrored human documentation.
package impl

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"example.com/llm/doc-generator/scripts/extractapi"
)

// Config configures the documentation synchronizer and auditor.
type Config struct {
	RootDir   string `json:"root_dir"`
	CheckOnly bool   `json:"check_only"`
}

// Report contains the results of a documentation sync or audit run.
type Report struct {
	Valid      bool     `json:"valid"`
	SyncedDocs []string `json:"synced_docs"`
	Violations []string `json:"violations"`
}

// Sync reads optional custom file summaries from r, synchronizes or checks
// mirrored docs under <root>/docs, and writes a JSON Report to w.
func Sync(r io.Reader, w io.Writer, cfg Config) (Report, error) {
	rootDir, err := resolveRoot(cfg)
	if err != nil {
		return Report{}, err
	}
	summaries, err := parseSummaries(r)
	if err != nil {
		return Report{}, err
	}
	files, err := collectSourceFiles(rootDir)
	if err != nil {
		return Report{}, err
	}
	synced, violations, err := processFiles(rootDir, cfg.CheckOnly, files, summaries)
	if err != nil {
		return Report{}, err
	}
	rep := Report{
		Valid:      len(violations) == 0,
		SyncedDocs: synced,
		Violations: violations,
	}
	return rep, writeReport(w, rep)
}

func resolveRoot(cfg Config) (string, error) {
	if root := strings.TrimSpace(cfg.RootDir); root != "" {
		return root, nil
	}
	return "", errors.New("root directory is required: set root_dir")
}

func parseSummaries(r io.Reader) (map[string]string, error) {
	out := map[string]string{}
	if r == nil {
		return out, nil
	}
	data, err := io.ReadAll(r)
	if err != nil || len(strings.TrimSpace(string(data))) == 0 {
		return out, err
	}
	err = json.Unmarshal(data, &out)
	return out, err
}

func collectSourceFiles(rootDir string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(rootDir, path)
		rel = filepath.ToSlash(rel)
		if shouldSkipEntry(rel, d) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.IsDir() {
			files = append(files, rel)
		}
		return nil
	})
	sort.Strings(files)
	return files, err
}

func shouldSkipEntry(rel string, d fs.DirEntry) bool {
	if rel == "." {
		return false
	}
	if rel == "docs" || strings.HasPrefix(rel, "docs/") {
		return true
	}
	name := d.Name()
	if strings.HasPrefix(name, ".") {
		return true
	}
	return name == "AGENTS.md"
}

// DocRelPath returns the relative path inside docs/ for a framework source file.
func DocRelPath(relFile string) string {
	if strings.HasSuffix(relFile, ".md") {
		return relFile
	}
	return relFile + ".md"
}

func processFiles(rootDir string, checkOnly bool, files []string, summaries map[string]string) ([]string, []string, error) {
	var synced []string
	var violations []string
	for _, relFile := range files {
		docRel := DocRelPath(relFile)
		docAbs := filepath.Join(rootDir, "docs", filepath.FromSlash(docRel))
		if !checkOnly {
			if err := writeDocFile(rootDir, relFile, docRel, docAbs, summaries); err != nil {
				return nil, nil, err
			}
		}
		synced = append(synced, "docs/"+docRel)
		violations = append(violations, validateDocFile(docAbs, "docs/"+docRel)...)
	}
	return synced, violations, nil
}

func writeDocFile(rootDir, relFile, docRel, docAbs string, summaries map[string]string) error {
	if err := os.MkdirAll(filepath.Dir(docAbs), 0755); err != nil {
		return err
	}
	content := renderDoc(rootDir, relFile, docRel, summaries)
	return os.WriteFile(docAbs, []byte(content), 0644)
}

func renderDoc(rootDir, relFile, docRel string, summaries map[string]string) string {
	var b strings.Builder
	title := filepath.Base(relFile)
	linkTarget := computeRelativeLink(docRel, relFile)
	b.WriteString(fmt.Sprintf("# %s\n\n", title))
	b.WriteString("## Overview\n\n")
	b.WriteString(describeSourceFile(relFile, summaries) + "\n\n")
	b.WriteString("## Source Reference\n\n")
	b.WriteString(fmt.Sprintf("- [View Source File](%s)\n", linkTarget))
	if table := buildAPITableIfApplicable(rootDir, relFile); table != "" {
		b.WriteString("\n## API Overview\n\n")
		b.WriteString(table)
	}
	return b.String()
}

func computeRelativeLink(docRel, targetRel string) string {
	docDir := filepath.Join("docs", filepath.Dir(filepath.FromSlash(docRel)))
	targetPath := filepath.FromSlash(targetRel)
	rel, _ := filepath.Rel(docDir, targetPath)
	return filepath.ToSlash(rel)
}

func describeSourceFile(relFile string, summaries map[string]string) string {
	if custom, ok := summaries[relFile]; ok && custom != "" {
		return custom
	}
	base := filepath.Base(relFile)
	if desc, ok := describeGoFile(relFile, base); ok {
		return desc
	}
	return describeNonGoFile(relFile, base)
}

func describeGoFile(relFile, base string) (string, bool) {
	if !strings.HasSuffix(base, ".go") {
		return "", false
	}
	switch {
	case strings.HasSuffix(base, "_test.go"):
		pkg := filepath.Base(filepath.Dir(filepath.Dir(relFile)))
		return fmt.Sprintf("Provides unit tests verifying the concrete implementation of the %s package.", pkg), true
	case strings.HasSuffix(base, "_impl.go") || isInsideImplDir(relFile):
		pkg := filepath.Base(filepath.Dir(filepath.Dir(relFile)))
		return fmt.Sprintf("Contains the internal implementation functions and execution logic for the %s package.", pkg), true
	case base == "main.go":
		cmd := filepath.Base(filepath.Dir(relFile))
		return fmt.Sprintf("Serves as the command-line entrypoint for the %s Unix pipeable script.", cmd), true
	default:
		pkg := strings.TrimSuffix(base, ".go")
		return fmt.Sprintf("Declares the public API types and entrypoints for the %s package.", pkg), true
	}
}

func describeNonGoFile(relFile, base string) string {
	switch {
	case base == "SKILL.md":
		return describeSkillDoc(relFile)
	case base == "skills.json":
		return "Stores the root manifest of active always-on skills and on-demand task routing entries."
	case base == "go.mod":
		return "Declares the Go module path and language version for this skill's automation scripts."
	case strings.HasSuffix(base, ".sh"):
		return fmt.Sprintf("Provides the %s shell script entrypoint for launching or automating framework workflows.", base)
	case strings.HasSuffix(base, ".html"):
		return fmt.Sprintf("Defines the %s HTML interface template embedded for local web tooling.", base)
	default:
		return fmt.Sprintf("Provides supporting configuration or resources for %s.", relFile)
	}
}

func describeSkillDoc(relFile string) string {
	dir := filepath.ToSlash(filepath.Dir(relFile))
	if dir == "." {
		return "Defines the root framework hub instructions for loading active always-on and on-demand skills."
	}
	return fmt.Sprintf("Defines the workflow instructions, rules, and script links for the %s skill.", dir)
}

func isInsideImplDir(relFile string) bool {
	return strings.Contains("/"+filepath.ToSlash(relFile), "/impl/")
}

func isPublicGoAPIFile(relFile string) bool {
	base := filepath.Base(relFile)
	if !strings.HasSuffix(base, ".go") || strings.HasSuffix(base, "_test.go") || strings.HasSuffix(base, "_impl.go") {
		return false
	}
	return base != "main.go" && !isInsideImplDir(relFile)
}

func buildAPITableIfApplicable(rootDir, relFile string) string {
	if !isPublicGoAPIFile(relFile) {
		return ""
	}
	absPath := filepath.Join(rootDir, filepath.FromSlash(relFile))
	data, err := os.ReadFile(absPath)
	if err != nil {
		return ""
	}
	var buf bytes.Buffer
	_, _ = extractapi.Extract(absPath, bytes.NewReader(data), &buf)
	return buf.String()
}

func validateDocFile(docAbs, docLabel string) []string {
	data, err := os.ReadFile(docAbs)
	if err != nil {
		return []string{fmt.Sprintf("missing mirrored doc %s", docLabel)}
	}
	text := string(data)
	var v []string
	if strings.Contains(text, "```") {
		v = append(v, fmt.Sprintf("%s contains forbidden inline code block", docLabel))
	}
	if !strings.Contains(text, "[View Source File](") {
		v = append(v, fmt.Sprintf("%s missing source file link", docLabel))
	}
	if strings.Contains(text, "|") && !strings.Contains(text, "| API Call | Description |") {
		v = append(v, fmt.Sprintf("%s contains a table that does not match | API Call | Description |", docLabel))
	}
	return v
}

func writeReport(w io.Writer, rep Report) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(rep)
}
