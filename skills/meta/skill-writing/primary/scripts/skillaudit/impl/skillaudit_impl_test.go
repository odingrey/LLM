package impl

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.com/llm/skill-creator/scripts/agentstree"
)

type badReader struct{}

func (badReader) Read([]byte) (int, error) {
	return 0, errors.New("read error")
}

type badWriter struct{}

func (badWriter) Write([]byte) (int, error) {
	return 0, errors.New("write error")
}

func TestAuditValidLLM2Repository(t *testing.T) {
	root := buildValidLLM2Repo(t)

	var out bytes.Buffer
	overrideJSON := `{"root_dir": "` + filepath.ToSlash(root) + `", "required_skills": ["skill-creator", "skills/baseline-guard"]}`
	rep, err := Audit(strings.NewReader(overrideJSON), &out, Config{})
	if err != nil {
		t.Fatalf("Audit returned error: %v", err)
	}
	if !rep.Valid || len(rep.Violations) != 0 {
		t.Fatalf("expected valid report with 0 violations, got %+v", rep)
	}
	if rep.CheckedDir == 0 {
		t.Fatalf("expected CheckedDir > 0")
	}

	var decoded Report
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatalf("expected JSON report on stdout: %v", err)
	}
	if !decoded.Valid || decoded.CheckedDir != rep.CheckedDir {
		t.Fatalf("decoded report mismatch: %+v vs %+v", decoded, rep)
	}
}

func TestAuditRootHubAndManifestViolations(t *testing.T) {
	// Missing root SKILL.md and missing skills.json
	root1 := buildValidLLM2Repo(t)
	_ = os.Remove(filepath.Join(root1, "SKILL.md"))
	_ = os.Remove(filepath.Join(root1, "skills.json"))
	rep1 := runAudit(t, root1)
	assertHasViolation(t, rep1, "root SKILL.md is missing")
	assertHasViolation(t, rep1, "root skills.json is missing")

	// Root SKILL.md without frontmatter or skills.json reference + invalid JSON manifest
	root2 := buildValidLLM2Repo(t)
	mustWrite(t, filepath.Join(root2, "SKILL.md"), "# Hub without manifest ref\n")
	mustWrite(t, filepath.Join(root2, "skills.json"), "{bad-json")
	rep2 := runAudit(t, root2)
	assertHasViolation(t, rep2, "root SKILL.md does not reference skills.json")
	assertHasViolation(t, rep2, "root SKILL.md has invalid YAML frontmatter")
	assertHasViolation(t, rep2, "root skills.json failed to parse")

	// Root SKILL.md with incomplete frontmatter fields
	root2b := buildValidLLM2Repo(t)
	mustWrite(t, filepath.Join(root2b, "SKILL.md"), "---\nactivation: on-demand\n---\nRead skills.json.\n")
	rep2b := runAudit(t, root2b)
	assertHasViolation(t, rep2b, "root SKILL.md missing name")
	assertHasViolation(t, rep2b, "root SKILL.md activation must be always-on")
	assertHasViolation(t, rep2b, "root SKILL.md missing description")

	// Manifest missing required top-level keys
	root3 := buildValidLLM2Repo(t)
	mustWrite(t, filepath.Join(root3, "skills.json"), "{}\n")
	rep3 := runAudit(t, root3)
	assertHasViolation(t, rep3, "root skills.json missing required always_on or tasks fields")

	// Invalid always_on paths, duplicates, unsafe segments, legacy wrapper paths, and invalid task keys/targets
	root4 := buildValidLLM2Repo(t)
	mustWrite(t, filepath.Join(root4, "skills", "baseline-guard", "sub", "primary", "SKILL.md"), "---\nname: sub\nactivation: on-demand\ncategory: baseline-guard\nsubcategory: sub\ndescription: Colliding sub.\n---\n")
	syncAgents(t, root4)
	badManifest := `{
  "always_on": [
    "skills/baseline-guard/SKILL.md",
    "skills/baseline-guard/SKILL.md",
    "skills/.hidden/SKILL.md",
    "skills/UpperName/SKILL.md",
    "skills/always-on/baseline-guard/SKILL.md",
    "skills/always-on/SKILL.md",
    "skills/does-not-exist/SKILL.md"
  ],
  "tasks": {
    "no-colon-key": "skills/meta/skill-writing/primary/SKILL.md",
    "badscope: missing slash": "skills/meta/skill-writing/primary/SKILL.md",
    "UpperCat/sub: uppercase scope": "skills/meta/skill-writing/primary/SKILL.md",
    "on-demand/coding: legacy wrapper scope": "skills/on-demand/coding/primary/SKILL.md",
    "meta/skill-writing: ": "skills/meta/skill-writing/primary/SKILL.md",
    "meta/skill-writing: wrong target": "skills/coding/planning/primary/SKILL.md",
    "meta/skill-writing: legacy target": "skills/on-demand/meta/skill-writing/primary/SKILL.md",
    "meta/skill-writing: wrong tree": "skills/baseline-guard/SKILL.md",
    "baseline-guard/sub: collides with always-on": "skills/baseline-guard/sub/primary/SKILL.md",
    "coding/planning: missing target": "skills/coding/planning/ghost/SKILL.md"
  }
}`
	mustWrite(t, filepath.Join(root4, "skills.json"), badManifest)
	rep4 := runAudit(t, root4)
	assertHasViolation(t, rep4, "duplicate always_on entry")
	assertHasViolation(t, rep4, "invalid always_on entry in skills.json: skills/always-on/baseline-guard/SKILL.md")
	assertHasViolation(t, rep4, "invalid always_on entry in skills.json: skills/always-on/SKILL.md")
	assertHasViolation(t, rep4, "invalid task key in skills.json: on-demand/coding: legacy wrapper scope")
	assertHasViolation(t, rep4, "invalid task target for meta/skill-writing: skills/on-demand/meta/skill-writing/primary/SKILL.md")
	assertHasViolation(t, rep4, "invalid task target for baseline-guard/sub: skills/baseline-guard/sub/primary/SKILL.md")
}

func TestAuditSubcategoriesAndFrontmatterViolations(t *testing.T) {
	// Subcategory missing primary/SKILL.md and having 0 active entries
	root1 := buildValidLLM2Repo(t)
	orphanAlt := filepath.Join(root1, "skills", "writing", "editing", "alt-only")
	mustWrite(t, filepath.Join(orphanAlt, "SKILL.md"), "---\nname: alt-only\nactivation: on-demand\ncategory: writing\nsubcategory: editing\ndescription: Editing alt.\n---\n")
	syncAgents(t, root1)
	rep1 := runAudit(t, root1)
	assertHasViolation(t, rep1, "subcategory writing/editing missing primary/SKILL.md")
	assertHasViolation(t, rep1, "subcategory writing/editing has no active entry in skills.json")

	// Subcategory with 2 active entries in skills.json
	root2 := buildValidLLM2Repo(t)
	dupManifest := `{
  "always_on": ["skills/baseline-guard/SKILL.md"],
  "tasks": {
    "meta/skill-writing: Creating skills": "skills/meta/skill-writing/primary/SKILL.md",
    "coding/planning: Primary plan": "skills/coding/planning/primary/SKILL.md",
    "coding/planning: Duplicate alt plan": "skills/coding/planning/fast-plan/SKILL.md"
  }
}`
	mustWrite(t, filepath.Join(root2, "skills.json"), dupManifest)
	rep2 := runAudit(t, root2)
	assertHasViolation(t, rep2, "subcategory coding/planning has 2 active entries in skills.json")

	// Frontmatter violations across always-on and on-demand skills
	root3 := buildValidLLM2Repo(t)
	// Variant directory missing SKILL.md
	if err := os.MkdirAll(filepath.Join(root3, "skills", "coding", "planning", "empty-variant"), 0755); err != nil {
		t.Fatal(err)
	}
	// Unsafe always-on skill directory name
	mustWrite(t, filepath.Join(root3, "skills", "BadAlways", "SKILL.md"), "---\nname: bad-always\nactivation: always-on\ndescription: Unsafe dir name.\n---\n")
	// Always-on skill with wrong activation + malformed line without colon
	mustWrite(t, filepath.Join(root3, "skills", "baseline-guard", "SKILL.md"), "---\nname: baseline-guard\nactivation: on-demand\nbadline\ndescription: >-\n---\n")
	// On-demand skill with unclosed frontmatter
	mustWrite(t, filepath.Join(root3, "skills", "coding", "planning", "fast-plan", "SKILL.md"), "---\nname: fast-plan\nactivation: on-demand\n")
	// On-demand skill with mismatched category, subcategory, and missing name
	mustWrite(t, filepath.Join(root3, "skills", "coding", "planning", "primary", "SKILL.md"), "---\nactivation: always-on\ncategory: wrong\nsubcategory: wrong-sub\ndescription: bad\n---\n")
	// On-demand skill with no frontmatter at all
	mustWrite(t, filepath.Join(root3, "skills", "meta", "skill-writing", "primary", "SKILL.md"), "# No frontmatter\n")
	syncAgents(t, root3)

	rep3 := runAudit(t, root3)
	assertHasViolation(t, rep3, "skills/coding/planning/empty-variant missing SKILL.md")
	assertHasViolation(t, rep3, "unsafe directory name under skills/: BadAlways")
	assertHasViolation(t, rep3, "skills/baseline-guard SKILL.md activation must be always-on")
	assertHasViolation(t, rep3, "skills/baseline-guard SKILL.md missing description")
	assertHasViolation(t, rep3, "skills/coding/planning/fast-plan SKILL.md has invalid YAML frontmatter")
	assertHasViolation(t, rep3, "skills/coding/planning/primary SKILL.md missing name")
	assertHasViolation(t, rep3, "skills/coding/planning/primary SKILL.md activation must be on-demand")
	assertHasViolation(t, rep3, "skills/coding/planning/primary SKILL.md category must match coding")
	assertHasViolation(t, rep3, "skills/coding/planning/primary SKILL.md subcategory must match planning")
	assertHasViolation(t, rep3, "skills/meta/skill-writing/primary SKILL.md has invalid YAML frontmatter")
}

func syncAgents(t *testing.T, root string) {
	t.Helper()
	var syncBuf bytes.Buffer
	if _, err := agentstree.Sync(nil, &syncBuf, agentstree.Config{RootDir: root}); err != nil {
		t.Fatalf("agentstree.Sync failed: %v", err)
	}
}

func TestAuditAgentsScriptsAndErrors(t *testing.T) {
	root := buildValidLLM2Repo(t)
	// Break root AGENTS.md (no notice, API leakage, missing subfolders) and remove a child AGENTS.md
	mustWrite(t, filepath.Join(root, "AGENTS.md"), "# Broken Root\n```go\nfunc Foo()\n```\n")
	_ = os.Remove(filepath.Join(root, "docs", "AGENTS.md"))
	// Remove scripts/go.mod from a skill that has a scripts/ dir
	_ = os.Remove(filepath.Join(root, "skills", "meta", "skill-writing", "primary", "scripts", "go.mod"))

	var out bytes.Buffer
	rep, err := Audit(strings.NewReader("   "), &out, Config{
		RootDir:        root,
		RequiredSkills: []string{"designbot", "missing-skill"},
	})
	if err != nil {
		t.Fatalf("Audit failed: %v", err)
	}
	assertHasViolation(t, rep, "root AGENTS.md missing navigation reliance statement")
	assertHasViolation(t, rep, "AGENTS.md in . contains forbidden API information")
	assertHasViolation(t, rep, "AGENTS.md in . missing subfolder docs")
	assertHasViolation(t, rep, "missing AGENTS.md in docs")
	assertHasViolation(t, rep, "skill skills/meta/skill-writing/primary missing scripts/go.mod")
	assertHasViolation(t, rep, "skill skills/coding/planning/primary missing scripts/go.mod")
	assertHasViolation(t, rep, "required skill missing-skill not found")

	// Empty directory without skills/ folder covers missing always-on / on-demand subdirs.
	emptyRoot := t.TempDir()
	mustWrite(t, filepath.Join(emptyRoot, "SKILL.md"), "---\nname: llm-hub\nactivation: always-on\ndescription: Minimal root hub.\n---\nRead skills.json.\n")
	mustWrite(t, filepath.Join(emptyRoot, "skills.json"), `{"always_on": [], "tasks": {}}`+"\n")
	syncAgents(t, emptyRoot)
	repEmpty := runAudit(t, emptyRoot)
	if !repEmpty.Valid {
		t.Fatalf("expected minimal empty framework to pass audit, got %+v", repEmpty)
	}

	// Error cases
	if _, err := Audit(badReader{}, &out, Config{RootDir: root}); err == nil {
		t.Fatalf("expected error from badReader")
	}
	if _, err := Audit(strings.NewReader("{bad"), &out, Config{RootDir: root}); err == nil {
		t.Fatalf("expected error from invalid JSON")
	}
	if _, err := Audit(nil, &out, Config{RootDir: filepath.Join(root, "nonexistent")}); err == nil {
		t.Fatalf("expected error from missing root")
	}
	if _, err := Audit(nil, badWriter{}, Config{RootDir: emptyRoot}); err == nil {
		t.Fatalf("expected error from badWriter")
	}
}

func TestAuditStrayJSONEmptyCategoryLegacyWrappersAndGoModDecoupling(t *testing.T) {
	root := buildValidLLM2Repo(t)
	// Stray JSON under on-demand category and inside always-on skill, plus a hidden dir that must be skipped cleanly.
	mustWrite(t, filepath.Join(root, "skills", "coding", "category.json"), `{}`)
	mustWrite(t, filepath.Join(root, "skills", "baseline-guard", "extra.json"), `{}`)
	mustWrite(t, filepath.Join(root, "skills", ".hidden", "ignored.json"), `{}`)
	// Empty category directory with no subcategories.
	if err := os.MkdirAll(filepath.Join(root, "skills", "research"), 0755); err != nil {
		t.Fatal(err)
	}
	// Legacy wrapper directories directly under skills/ must be rejected.
	mustWrite(t, filepath.Join(root, "skills", "always-on", "old-skill", "SKILL.md"), "---\nname: old\nactivation: always-on\ndescription: old\n---\n")
	if err := os.MkdirAll(filepath.Join(root, "skills", "on-demand"), 0755); err != nil {
		t.Fatal(err)
	}
	// Coupled go.mod paths embedding /primary/ and /<variant>/.
	mustWrite(t, filepath.Join(root, "skills", "meta", "skill-writing", "primary", "scripts", "go.mod"),
		"module example.com/llm/meta/skill-writing/primary/scripts\n\ngo 1.23.2\n")
	mustWrite(t, filepath.Join(root, "skills", "coding", "planning", "fast-plan", "scripts", "go.mod"),
		"module example.com/llm/coding/planning/fast-plan/scripts\n\ngo 1.23.2\n")
	// Always-on skill go.mod without a module line covers fallback cleanly.
	mustWrite(t, filepath.Join(root, "skills", "baseline-guard", "scripts", "go.mod"), "go 1.23.2\n")
	syncAgents(t, root)

	rep := runAudit(t, root)
	assertHasViolation(t, rep, "forbidden JSON file under skills: skills/coding/category.json")
	assertHasViolation(t, rep, "forbidden JSON file under skills: skills/baseline-guard/extra.json")
	assertHasViolation(t, rep, "empty category directory under skills: research")
	assertHasViolation(t, rep, "legacy wrapper directory under skills/ is forbidden: skills/always-on")
	assertHasViolation(t, rep, "legacy wrapper directory under skills/ is forbidden: skills/on-demand")
	assertHasViolation(t, rep, "skills/meta/skill-writing/primary scripts/go.mod")
	assertHasViolation(t, rep, "skills/coding/planning/fast-plan scripts/go.mod")
	for _, v := range rep.Violations {
		if strings.Contains(v, "ignored.json") {
			t.Fatalf("hidden dir JSON should be ignored, got violation: %s", v)
		}
	}
}

func runAudit(t *testing.T, root string) Report {
	t.Helper()
	var out bytes.Buffer
	rep, err := Audit(nil, &out, Config{RootDir: root})
	if err != nil {
		t.Fatalf("Audit failed unexpectedly: %v", err)
	}
	return rep
}

func assertHasViolation(t *testing.T, rep Report, substr string) {
	t.Helper()
	if rep.Valid {
		t.Fatalf("expected invalid report containing %q, got Valid=true", substr)
	}
	for _, v := range rep.Violations {
		if strings.Contains(v, substr) {
			return
		}
	}
	t.Fatalf("expected violation containing %q, got %v", substr, rep.Violations)
}

func buildValidLLM2Repo(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "LLM")

	// Hidden directories must be ignored cleanly.
	mustWrite(t, filepath.Join(root, ".git", "HEAD"), "ref: refs/heads/main\n")
	mustWrite(t, filepath.Join(root, ".scratch", "notes.md"), "scratch notes\n")

	// Root hub and manifest (one active always-on, two subcategories: one on primary, one on A/B alt).
	mustWrite(t, filepath.Join(root, "SKILL.md"), "---\nname: llm-hub\nactivation: always-on\ndescription: Root hub\n---\nRead skills.json.\n")
	manifest := `{
  "always_on": [
    "skills/baseline-guard/SKILL.md"
  ],
  "tasks": {
    "meta/skill-writing: Creating or auditing LLM skills": "skills/meta/skill-writing/primary/SKILL.md",
    "coding/planning: Designing project architecture": "skills/coding/planning/fast-plan/SKILL.md"
  }
}
`
	mustWrite(t, filepath.Join(root, "skills.json"), manifest)

	// Always-on skill with Go scripts.
	alwaysDir := filepath.Join(root, "skills", "baseline-guard")
	mustWrite(t, filepath.Join(alwaysDir, "SKILL.md"), "---\n# header comment\n\nname: baseline-guard\nactivation: always-on\ndescription: \"Baseline rules: always active.\"\n---\n")
	mustWrite(t, filepath.Join(alwaysDir, "scripts", "go.mod"), "module example.com/llm/baseline-guard/scripts\n\ngo 1.23.2\n")

	// On-demand skill 1: primary with multiline folded description and scripts.
	scDir := filepath.Join(root, "skills", "meta", "skill-writing", "primary")
	mustWrite(t, filepath.Join(scDir, "SKILL.md"), "---\nname: skill-creator\nactivation: on-demand\ncategory: meta\nsubcategory: skill-writing\ndescription: >-\n  Creates and audits skills\n  for the LLM2 framework.\n---\n")
	mustWrite(t, filepath.Join(scDir, "scripts", "go.mod"), "module example.com/llm/skill-creator/scripts\n\ngo 1.23.2\n")

	// On-demand skill 2: primary + active sibling alternative (no scripts dir).
	planPrimary := filepath.Join(root, "skills", "coding", "planning", "primary")
	mustWrite(t, filepath.Join(planPrimary, "SKILL.md"), "---\nname: designbot\nactivation: on-demand\ncategory: coding\nsubcategory: planning\ndescription: Designs architecture plans.\n---\n")
	planAlt := filepath.Join(root, "skills", "coding", "planning", "fast-plan")
	mustWrite(t, filepath.Join(planAlt, "SKILL.md"), "---\nname: fast-plan\nactivation: on-demand\ncategory: coding\nsubcategory: planning\ndescription: Rapid planning variant.\n---\n")

	// Pre-existing agent config docs under docs/agents/ must coexist cleanly.
	mustWrite(t, filepath.Join(root, "docs", "agents", "tracker.md"), "# Tracker\n```bash\necho ok\n```\n")

	var syncBuf bytes.Buffer
	if _, err := agentstree.Sync(nil, &syncBuf, agentstree.Config{RootDir: root}); err != nil {
		t.Fatalf("agentstree.Sync failed: %v", err)
	}
	return root
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
