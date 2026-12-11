package impl

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type errReader struct{}

func (errReader) Read([]byte) (int, error) {
	return 0, errors.New("read error")
}

type errWriter struct{}

func (errWriter) Write([]byte) (int, error) {
	return 0, errors.New("write error")
}

func TestSyncLLM2TreeAndSkipsHiddenDirs(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "LLM")
	dirs := []string{
		filepath.Join(root, ".git"),
		filepath.Join(root, ".scratch", "draft"),
		filepath.Join(root, "skills", "core-rules", "scripts", "linter", "impl"),
		filepath.Join(root, "skills", "core-rules", "resources"),
		filepath.Join(root, "skills", "coding", "planning", "primary"),
		filepath.Join(root, "skills", "coding", "engineering-workflow", "primary"),
		filepath.Join(root, "skills", "coding", "code-generation", "primary"),
		filepath.Join(root, "skills", "writing", "documentation", "primary"),
		filepath.Join(root, "skills", "meta", "skill-writing", "primary", "scripts", "cmd", "skillinit", "impl"),
		filepath.Join(root, "skills", "meta", "skill-writing", "primary", "resources"),
		filepath.Join(root, "skills", "meta", "skill-writing", "alt-v2"),
		filepath.Join(root, "skills", "meta", "skill-management", "primary"),
		filepath.Join(root, "skills", "research", "benchmarks", "primary"),
		filepath.Join(root, "docs", "agents"),
		filepath.Join(root, "docs", "skills", "core-rules"),
		filepath.Join(root, "custom-area"),
		filepath.Join(root, "unmapped-area"),
	}
	for _, d := range dirs {
		mustMkdir(t, d)
	}
	if err := os.WriteFile(filepath.Join(root, "skills", "core-rules", "SKILL.md"), []byte("---\nname: core-rules\nactivation: always-on\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}

	defaults := defaultDescriptions()
	if _, exists := defaults["skills/always-on"]; exists {
		t.Fatalf("defaultDescriptions must not include legacy skills/always-on")
	}
	if _, exists := defaults["skills/on-demand"]; exists {
		t.Fatalf("defaultDescriptions must not include legacy skills/on-demand")
	}

	customJSON := `{"custom-area": "Custom workspace area for testing."}`
	var out bytes.Buffer
	nodes, err := Sync(strings.NewReader(customJSON), &out, Config{RootDir: root})
	if err != nil {
		t.Fatalf("Sync failed: %v", err)
	}
	if len(nodes) == 0 {
		t.Fatalf("expected folder nodes to be returned")
	}

	var decoded []FolderNode
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatalf("expected valid JSON summary on stdout: %v", err)
	}
	if len(decoded) != len(nodes) {
		t.Fatalf("stdout node count %d != returned %d", len(decoded), len(nodes))
	}

	rootContent := mustReadFile(t, filepath.Join(root, "AGENTS.md"))
	for _, want := range []string{
		"# AGENTS.md - LLM/",
		RootNavigationNotice,
		"`skills/core-rules/`: Always-on skill directory for core-rules.",
		"`skills/core-rules/resources/`: Contains components and resources for resources.",
		"`skills/coding/`: On-demand skill category for software planning, engineering workflows, and code generation.",
		"`skills/coding/planning/`: Subcategory for architecture design, project phasing, and specification planning skills.",
		"`skills/coding/engineering-workflow/`: Subcategory for plan execution, Git branching, TDD, and code review workflow skills.",
		"`skills/coding/code-generation/`: Subcategory for Go code generation, scaffolding, and structural linting skills.",
		"`skills/writing/`: On-demand skill category for human-readable documentation and prose skills.",
		"`skills/writing/documentation/`: Subcategory for human-readable documentation, API extraction, and mirrored docs skills.",
		"`skills/meta/`: On-demand skill category for authoring, auditing, and managing framework skills.",
		"`skills/meta/skill-writing/`: Subcategory for creating, scaffolding, and auditing LLM2 skills.",
		"`skills/meta/skill-management/`: Subcategory for toggling active skills, promoting alternatives, and running the skill dashboard.",
		"`skills/meta/skill-writing/primary/`: Primary baseline skill variant for meta/skill-writing.",
		"`skills/meta/skill-writing/alt-v2/`: Alternative skill variant alt-v2 for A/B testing in meta/skill-writing.",
		"`skills/meta/skill-writing/primary/resources/`: Contains components and resources for resources.",
		"`skills/research/`: On-demand skill category grouping research subcategories.",
		"`skills/research/benchmarks/`: Subcategory for benchmarks skills with a primary baseline and optional alternatives.",
		"`skills/research/benchmarks/primary/`: Primary baseline skill variant for research/benchmarks.",
		"Public API package for linter.",
		"CLI entrypoint package for the skillinit command.",
		"Human-readable documentation mirroring the skills/core-rules folder.",
		"Agent configuration documents and task trackers stored alongside mirrored documentation.",
		"Custom workspace area for testing.",
		"Contains components and resources for unmapped-area.",
	} {
		if !strings.Contains(rootContent, want) {
			t.Fatalf("root AGENTS.md missing %q:\n%s", want, rootContent)
		}
	}
	for _, forbidden := range []string{".git", ".scratch", "```", "| API Call |", "func "} {
		if strings.Contains(rootContent, forbidden) {
			t.Fatalf("root AGENTS.md contains forbidden text %q", forbidden)
		}
	}

	if _, err := os.Stat(filepath.Join(root, ".scratch", "AGENTS.md")); !os.IsNotExist(err) {
		t.Fatalf("expected no AGENTS.md inside hidden .scratch directory")
	}

	leafContent := mustReadFile(t, filepath.Join(root, "custom-area", "AGENTS.md"))
	if !strings.Contains(leafContent, "This folder has no subfolders.") {
		t.Fatalf("expected leaf folder notice in custom-area AGENTS.md:\n%s", leafContent)
	}
}

func TestSyncDryRunAndDotRootTitle(t *testing.T) {
	tmp := t.TempDir()
	mustMkdir(t, filepath.Join(tmp, "alpha"))

	var out bytes.Buffer
	nodes, err := Sync(nil, &out, Config{RootDir: tmp, DryRun: true})
	if err != nil || len(nodes) != 2 {
		t.Fatalf("expected 2 nodes and nil error, got %d, %v", len(nodes), err)
	}
	if _, err := os.Stat(filepath.Join(tmp, "AGENTS.md")); !os.IsNotExist(err) {
		t.Fatalf("expected no AGENTS.md written during DryRun")
	}

	rendered := RenderAgentsMarkdown(FolderNode{RelPath: ".", AbsPath: ".", IsRoot: true}, defaultDescriptions())
	if !strings.Contains(rendered, "# AGENTS.md - LLM/") {
		t.Fatalf("expected dot root to render LLM/ title, got:\n%s", rendered)
	}
}

func TestSyncErrors(t *testing.T) {
	tmp := t.TempDir()
	var out bytes.Buffer

	if _, err := Sync(strings.NewReader("{invalid"), &out, Config{RootDir: tmp}); err == nil {
		t.Fatalf("expected JSON parse error")
	}
	if _, err := Sync(errReader{}, &out, Config{RootDir: tmp}); err == nil {
		t.Fatalf("expected reader error")
	}
	if _, err := Sync(nil, &out, Config{RootDir: filepath.Join(tmp, "nonexistent")}); err == nil {
		t.Fatalf("expected walk error for missing root")
	}

	readOnlyDir := filepath.Join(tmp, "ro")
	mustMkdir(t, readOnlyDir)
	_ = os.Chmod(readOnlyDir, 0500)
	defer func() { _ = os.Chmod(readOnlyDir, 0755) }()

	if _, err := Sync(nil, &out, Config{RootDir: readOnlyDir}); err == nil {
		t.Fatalf("expected write error on read-only directory")
	}

	if _, err := Sync(nil, errWriter{}, Config{RootDir: tmp, DryRun: true}); err == nil {
		t.Fatalf("expected writer error")
	}
}

func mustMkdir(t *testing.T, p string) {
	t.Helper()
	if err := os.MkdirAll(p, 0755); err != nil {
		t.Fatalf("mkdir %s: %v", p, err)
	}
}

func mustReadFile(t *testing.T, p string) string {
	t.Helper()
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read %s: %v", p, err)
	}
	return string(data)
}
