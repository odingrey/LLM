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

func writeFixtureFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
		t.Fatalf("mkdir %s: %v", full, err)
	}
	if err := os.WriteFile(full, []byte(content), 0644); err != nil {
		t.Fatalf("write %s: %v", full, err)
	}
}

func setupFrameworkFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFixtureFile(t, root, "skills.json", `{
  "always_on": [
    "skills/concise-style/SKILL.md"
  ],
  "tasks": {
    "coding/planning: Designing architecture": "skills/coding/planning/primary/SKILL.md",
    "meta/skill-writing: Authoring skills": "skills/meta/skill-writing/alt-v2/SKILL.md"
  }
}
`)
	writeFixtureFile(t, root, "skills/concise-style/SKILL.md", "---\nname: concise-style\nactivation: always-on\ndescription: Keeps answers concise.\n---\n# Concise\n")
	writeFixtureFile(t, root, "skills/concise-style/scripts/helper.txt", "auxiliary file inside always-on skill\n")
	writeFixtureFile(t, root, "skills/alpha-guard/SKILL.md", "---\nname: alpha-guard\nactivation: always-on\ndescription: >-\n  Multi-line guard\n  description text.\n---\n# Alpha\n")
	writeFixtureFile(t, root, "skills/coding/planning/primary/SKILL.md", "---\nname: designbot\nactivation: on-demand\ncategory: coding\nsubcategory: planning\ndescription: \"Primary planner\"\n---\n# Designbot\n")
	writeFixtureFile(t, root, "skills/coding/planning/agile-alt/SKILL.md", "---\nname: agile-planner\nactivation: on-demand\ncategory: coding\nsubcategory: planning\ndescription: 'Agile alternative'\n---\n# Agile\n")
	writeFixtureFile(t, root, "skills/meta/skill-writing/primary/SKILL.md", "---\nname: skill-creator\nactivation: on-demand\ncategory: meta\nsubcategory: skill-writing\ndescription: Creates skills.\n---\n# Skill Creator\n")
	writeFixtureFile(t, root, "skills/meta/skill-writing/alt-v2/SKILL.md", "---\nname: skill-creator-v2\nactivation: on-demand\ncategory: meta\nsubcategory: skill-writing\ndescription: V2 skill creator.\n---\n# V2\n")
	return root
}

func TestScanDiscoversAlwaysOnAndOnDemandHierarchy(t *testing.T) {
	root := setupFrameworkFixture(t)
	state, err := Scan(root)
	if err != nil {
		t.Fatalf("Scan returned error: %v", err)
	}
	if len(state.AlwaysOn) != 2 {
		t.Fatalf("expected 2 always-on skills, got %d", len(state.AlwaysOn))
	}
	if state.AlwaysOn[0].Name != "alpha-guard" || state.AlwaysOn[0].Path != "skills/alpha-guard/SKILL.md" || state.AlwaysOn[0].Enabled {
		t.Fatalf("unexpected first always-on skill: %+v", state.AlwaysOn[0])
	}
	if state.AlwaysOn[0].Description != "Multi-line guard description text." {
		t.Fatalf("unexpected multi-line description: %q", state.AlwaysOn[0].Description)
	}
	if state.AlwaysOn[1].Name != "concise-style" || state.AlwaysOn[1].Path != "skills/concise-style/SKILL.md" || !state.AlwaysOn[1].Enabled {
		t.Fatalf("unexpected second always-on skill: %+v", state.AlwaysOn[1])
	}
	if len(state.Categories) != 2 {
		t.Fatalf("expected 2 categories, got %d", len(state.Categories))
	}
	planning := state.Categories[0].Subcategories[0]
	if planning.ActiveVariant != "primary" || planning.Task != "Designing architecture" {
		t.Fatalf("unexpected planning subcategory: %+v", planning)
	}
	if len(planning.Variants) != 2 || planning.Variants[0].Folder != "primary" || planning.Variants[0].Path != "skills/coding/planning/primary/SKILL.md" || !planning.Variants[0].IsPrimary || !planning.Variants[0].Active {
		t.Fatalf("expected primary first and active, got %+v", planning.Variants)
	}
	if planning.Variants[1].Folder != "agile-alt" || planning.Variants[1].Active {
		t.Fatalf("expected agile-alt second and inactive, got %+v", planning.Variants[1])
	}
	writing := state.Categories[1].Subcategories[0]
	if writing.ActiveVariant != "alt-v2" {
		t.Fatalf("expected alt-v2 active, got %q", writing.ActiveVariant)
	}
	if writing.Variants[0].Folder != "primary" || writing.Variants[0].Active {
		t.Fatalf("expected primary first and inactive, got %+v", writing.Variants[0])
	}
	if writing.Variants[1].Folder != "alt-v2" || !writing.Variants[1].Active {
		t.Fatalf("expected alt-v2 active, got %+v", writing.Variants[1])
	}
}

func TestToggleAlwaysOnUpdatesManifestOnlyAndPreservesEmptyArray(t *testing.T) {
	root := setupFrameworkFixture(t)
	writeFixtureFile(t, root, "skills/zeta-guard/SKILL.md", "---\nname: zeta-guard\nactivation: always-on\ndescription: Zeta.\n---\n")

	state, err := ToggleAlwaysOn(root, "alpha-guard", true)
	if err != nil {
		t.Fatalf("enable alpha-guard failed: %v", err)
	}
	if !state.AlwaysOn[0].Enabled || !state.AlwaysOn[1].Enabled {
		t.Fatalf("expected both always-on skills enabled, got %+v", state.AlwaysOn)
	}
	if _, err := ToggleAlwaysOn(root, "zeta-guard", true); err != nil {
		t.Fatalf("enable zeta-guard failed: %v", err)
	}
	// Enabling an already-enabled skill must not duplicate or reorder.
	if _, err := ToggleAlwaysOn(root, "alpha-guard", true); err != nil {
		t.Fatalf("idempotent enable failed: %v", err)
	}
	// Verify exact insertion order preserved in skills.json: concise-style, alpha-guard, zeta-guard.
	var m Manifest
	rawBefore, err := os.ReadFile(filepath.Join(root, "skills.json"))
	if err != nil || json.Unmarshal(rawBefore, &m) != nil {
		t.Fatalf("read/parse skills.json failed: %v", err)
	}
	wantOrder := []string{
		"skills/concise-style/SKILL.md",
		"skills/alpha-guard/SKILL.md",
		"skills/zeta-guard/SKILL.md",
	}
	if strings.Join(m.AlwaysOn, ",") != strings.Join(wantOrder, ",") {
		t.Fatalf("expected always_on order %v, got %v", wantOrder, m.AlwaysOn)
	}
	// Disabling middle item preserves order of remaining entries.
	if _, err := ToggleAlwaysOn(root, "alpha-guard", false); err != nil {
		t.Fatalf("disable alpha-guard failed: %v", err)
	}
	rawMid, _ := os.ReadFile(filepath.Join(root, "skills.json"))
	m = Manifest{}
	_ = json.Unmarshal(rawMid, &m)
	wantMid := []string{
		"skills/concise-style/SKILL.md",
		"skills/zeta-guard/SKILL.md",
	}
	if strings.Join(m.AlwaysOn, ",") != strings.Join(wantMid, ",") {
		t.Fatalf("expected remaining order %v, got %v", wantMid, m.AlwaysOn)
	}
	if _, err := ToggleAlwaysOn(root, "zeta-guard", false); err != nil {
		t.Fatalf("disable zeta-guard failed: %v", err)
	}
	state, err = ToggleAlwaysOn(root, "concise-style", false)
	if err != nil {
		t.Fatalf("disable concise-style failed: %v", err)
	}
	if state.AlwaysOn[0].Enabled || state.AlwaysOn[1].Enabled || state.AlwaysOn[2].Enabled {
		t.Fatalf("expected all always-on disabled, got %+v", state.AlwaysOn)
	}
	raw, err := os.ReadFile(filepath.Join(root, "skills.json"))
	if err != nil {
		t.Fatalf("read skills.json: %v", err)
	}
	if !strings.Contains(string(raw), `"always_on": []`) {
		t.Fatalf("expected empty JSON array for always_on, got:\n%s", string(raw))
	}
	// Rejects missing always-on skill, on-demand category directory, and unsafe name.
	if _, err := ToggleAlwaysOn(root, "nonexistent", true); err == nil {
		t.Fatalf("expected error for missing always-on skill")
	}
	if _, err := ToggleAlwaysOn(root, "coding", true); err == nil {
		t.Fatalf("expected error when toggling an on-demand category as always-on")
	}
	if _, err := ToggleAlwaysOn(root, "../escape", true); err == nil {
		t.Fatalf("expected error for unsafe skill name")
	}
}

func TestToggleOnDemandSwapsAlternativeAndSnapsBackToPrimary(t *testing.T) {
	root := setupFrameworkFixture(t)
	writeFixtureFile(t, root, "skills/meta/skill-writing/alt-v3/SKILL.md", "---\nname: v3\nactivation: on-demand\ncategory: meta\nsubcategory: skill-writing\ndescription: V3.\n---\n")

	state, err := ToggleOnDemand(root, Target{Category: "coding", Subcategory: "planning", Variant: "agile-alt"}, true)
	if err != nil {
		t.Fatalf("activate agile-alt failed: %v", err)
	}
	if state.Categories[0].Subcategories[0].ActiveVariant != "agile-alt" {
		t.Fatalf("expected agile-alt active, got %q", state.Categories[0].Subcategories[0].ActiveVariant)
	}
	if _, err := ToggleOnDemand(root, Target{Category: "coding", Subcategory: "planning", Variant: "primary"}, false); err == nil || !strings.Contains(err.Error(), "cannot disable primary directly") {
		t.Fatalf("expected error disabling primary directly, got: %v", err)
	}
	state, err = ToggleOnDemand(root, Target{Category: "coding", Subcategory: "planning", Variant: "agile-alt"}, false)
	if err != nil {
		t.Fatalf("deactivate agile-alt failed: %v", err)
	}
	if state.Categories[0].Subcategories[0].ActiveVariant != "primary" {
		t.Fatalf("expected snap back to primary, got %q", state.Categories[0].Subcategories[0].ActiveVariant)
	}
	state, err = ToggleOnDemand(root, Target{Category: "meta", Subcategory: "skill-writing", Variant: "alt-v3"}, false)
	if err != nil {
		t.Fatalf("deactivate inactive alternative failed: %v", err)
	}
	if state.Categories[1].Subcategories[0].ActiveVariant != "alt-v2" {
		t.Fatalf("expected alt-v2 to remain active, got %q", state.Categories[1].Subcategories[0].ActiveVariant)
	}
	if _, err := ToggleOnDemand(root, Target{Category: "coding", Subcategory: "planning", Variant: "missing"}, true); err == nil {
		t.Fatalf("expected error for missing variant")
	}
	if _, err := ToggleOnDemand(root, Target{Category: "coding", Subcategory: "unknown-sub", Variant: "primary"}, true); err == nil {
		t.Fatalf("expected error for unregistered subcategory")
	}
}

func TestPromoteArchivesOldPrimaryAndPromotesWinner(t *testing.T) {
	root := setupFrameworkFixture(t)
	res, err := Promote(root, Target{Category: "meta", Subcategory: "skill-writing", Variant: "alt-v2"}, "")
	if err != nil {
		t.Fatalf("Promote failed: %v", err)
	}
	if res.ArchivedAs != "skill-creator" || res.Promoted != "alt-v2" || res.ActivePath != "skills/meta/skill-writing/primary/SKILL.md" {
		t.Fatalf("unexpected PromoteResult: %+v", res)
	}
	if !strings.Contains(res.Reminder, "AGENTS.md") || !strings.Contains(res.Reminder, "docs/") {
		t.Fatalf("expected sync reminder in result, got %q", res.Reminder)
	}
	primaryBody, err := os.ReadFile(filepath.Join(root, "skills/meta/skill-writing/primary/SKILL.md"))
	if err != nil || !strings.Contains(string(primaryBody), "skill-creator-v2") {
		t.Fatalf("expected alt-v2 promoted to primary, got %q err=%v", string(primaryBody), err)
	}
	archivedBody, err := os.ReadFile(filepath.Join(root, "skills/meta/skill-writing/skill-creator/SKILL.md"))
	if err != nil || !strings.Contains(string(archivedBody), "Creates skills.") {
		t.Fatalf("expected old primary archived to skill-creator, got %q err=%v", string(archivedBody), err)
	}
	state, err := Scan(root)
	if err != nil || state.Categories[1].Subcategories[0].ActiveVariant != "primary" {
		t.Fatalf("expected manifest updated to primary, state=%+v err=%v", state, err)
	}

	// Promoting when default frontmatter folder exists appends -prev.
	writeFixtureFile(t, root, "skills/coding/planning/designbot/SKILL.md", "---\nname: old\n---\n")
	res2, err := Promote(root, Target{Category: "coding", Subcategory: "planning", Variant: "agile-alt"}, "")
	if err != nil {
		t.Fatalf("Promote with collision fallback failed: %v", err)
	}
	if res2.ArchivedAs != "designbot-prev" {
		t.Fatalf("expected archive name designbot-prev, got %q", res2.ArchivedAs)
	}

	// Explicit archive name works, and invalid/colliding requests fail.
	res3, err := Promote(root, Target{Category: "coding", Subcategory: "planning", Variant: "designbot-prev"}, "agile-archived")
	if err != nil || res3.ArchivedAs != "agile-archived" {
		t.Fatalf("Promote with explicit archive failed: res=%+v err=%v", res3, err)
	}
	if _, err := Promote(root, Target{Category: "coding", Subcategory: "planning", Variant: "primary"}, ""); err == nil {
		t.Fatalf("expected error promoting primary")
	}
	if _, err := Promote(root, Target{Category: "coding", Subcategory: "planning", Variant: "missing"}, ""); err == nil {
		t.Fatalf("expected error promoting missing variant")
	}
	if _, err := Promote(root, Target{Category: "coding", Subcategory: "planning", Variant: "designbot"}, "../bad"); err == nil {
		t.Fatalf("expected error for traversal archive name")
	}
	if _, err := Promote(root, Target{Category: "coding", Subcategory: "planning", Variant: "designbot"}, "agile-archived"); err == nil {
		t.Fatalf("expected error for colliding explicit archive name")
	}
}

func TestSetTaskCreatesAndUpdatesTaskPreservingActiveVariant(t *testing.T) {
	root := setupFrameworkFixture(t)
	writeFixtureFile(t, root, "skills/writing/documentation/primary/SKILL.md", "---\nname: doc-generator\nactivation: on-demand\ncategory: writing\nsubcategory: documentation\ndescription: Docs.\n---\n")

	state, err := SetTask(root, Target{Category: "writing", Subcategory: "documentation"}, "Writing human docs")
	if err != nil {
		t.Fatalf("SetTask new subcategory failed: %v", err)
	}
	found := false
	for _, c := range state.Categories {
		if c.Name == "writing" && len(c.Subcategories) == 1 && c.Subcategories[0].Task == "Writing human docs" && c.Subcategories[0].ActiveVariant == "primary" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected writing/documentation registered with primary active, got %+v", state.Categories)
	}

	// Updating existing task description preserves active alternative alt-v2.
	state, err = SetTask(root, Target{Category: "meta", Subcategory: "skill-writing"}, "Updated skill authoring task")
	if err != nil {
		t.Fatalf("SetTask update existing failed: %v", err)
	}
	var writingSub Subcategory
	for _, c := range state.Categories {
		if c.Name == "meta" {
			writingSub = c.Subcategories[0]
		}
	}
	if writingSub.Task != "Updated skill authoring task" || writingSub.ActiveVariant != "alt-v2" {
		t.Fatalf("expected updated task and preserved alt-v2, got %+v", writingSub)
	}
	if _, err := SetTask(root, Target{Category: "writing", Subcategory: "documentation"}, "   "); err == nil {
		t.Fatalf("expected error for empty task")
	}
	if _, err := SetTask(root, Target{Category: "writing", Subcategory: "missing-sub"}, "Missing primary"); err == nil {
		t.Fatalf("expected error when primary SKILL.md does not exist")
	}
	// Rejects collision when skills/<category>/SKILL.md exists as an always-on skill.
	writeFixtureFile(t, root, "skills/concise-style/nested/primary/SKILL.md", "---\nname: nested\n---\n")
	if _, err := SetTask(root, Target{Category: "concise-style", Subcategory: "nested"}, "Colliding task"); err == nil || !strings.Contains(err.Error(), "always-on") {
		t.Fatalf("expected always-on collision error in SetTask, got: %v", err)
	}
}

func TestReadFileAllowsMarkdownAndJSONAndBlocksUnsafePaths(t *testing.T) {
	root := setupFrameworkFixture(t)
	outside := filepath.Join(t.TempDir(), "escape.md")
	if err := os.WriteFile(outside, []byte("secret"), 0644); err != nil {
		t.Fatalf("write outside: %v", err)
	}
	writeFixtureFile(t, root, ".scratch/internal.md", "hidden")
	writeFixtureFile(t, root, "install.sh", "#!/bin/sh\n")
	if err := os.Symlink(outside, filepath.Join(root, "escape-link.md")); err != nil {
		t.Fatalf("symlink outside: %v", err)
	}
	if err := os.Symlink(filepath.Join(root, ".scratch", "internal.md"), filepath.Join(root, "hidden-link.md")); err != nil {
		t.Fatalf("symlink hidden: %v", err)
	}

	fc, err := ReadFile(root, "skills.json")
	if err != nil || fc.Path != "skills.json" || !strings.Contains(fc.Content, `"always_on"`) {
		t.Fatalf("expected valid skills.json read, got %+v err=%v", fc, err)
	}
	fc2, err := ReadFile(root, "skills/coding/planning/primary/SKILL.md")
	if err != nil || !strings.Contains(fc2.Content, "Designbot") {
		t.Fatalf("expected valid SKILL.md read, got %+v err=%v", fc2, err)
	}

	blocked := []string{
		"",
		"/etc/passwd",
		"../escape.md",
		"skills/../../escape.md",
		".scratch/internal.md",
		"install.sh",
		"escape-link.md",
		"hidden-link.md",
		"missing.md",
	}
	for _, p := range blocked {
		if _, err := ReadFile(root, p); err == nil {
			t.Fatalf("expected ReadFile to reject %q", p)
		}
	}
}

func TestExecuteSupportsStdinJSONOverridesAndAllActions(t *testing.T) {
	root := setupFrameworkFixture(t)
	var out bytes.Buffer
	if err := Execute(nil, &out, Request{RootDir: root}); err != nil {
		t.Fatalf("default list failed: %v", err)
	}
	var st State
	if err := json.Unmarshal(out.Bytes(), &st); err != nil || len(st.Categories) != 2 {
		t.Fatalf("invalid list JSON: %s err=%v", out.String(), err)
	}

	// JSON stdin override with enabled=false via toggle-always-on.
	out.Reset()
	in := strings.NewReader(`{"action":"toggle-always-on","name":"concise-style","enabled":false}`)
	if err := Execute(in, &out, Request{RootDir: root, Enabled: true}); err != nil {
		t.Fatalf("stdin toggle-always-on failed: %v", err)
	}
	if strings.Contains(out.String(), `"enabled": true`) {
		t.Fatalf("expected concise-style disabled, got:\n%s", out.String())
	}

	// toggle alias with scope=always-on and scope=on-demand.
	out.Reset()
	if err := Execute(nil, &out, Request{RootDir: root, Action: "toggle", Scope: "always-on", Name: "alpha-guard", Enabled: true}); err != nil {
		t.Fatalf("toggle always-on failed: %v", err)
	}
	out.Reset()
	if err := Execute(nil, &out, Request{RootDir: root, Action: "toggle", Scope: "on-demand", Category: "coding", Subcategory: "planning", Variant: "agile-alt", Enabled: true}); err != nil {
		t.Fatalf("toggle on-demand failed: %v", err)
	}
	out.Reset()
	if err := Execute(nil, &out, Request{RootDir: root, Action: "toggle-on-demand", Category: "coding", Subcategory: "planning", Variant: "agile-alt", Enabled: false}); err != nil {
		t.Fatalf("toggle-on-demand failed: %v", err)
	}
	out.Reset()
	if err := Execute(nil, &out, Request{RootDir: root, Action: "set-task", Category: "coding", Subcategory: "planning", Task: "New planning task"}); err != nil {
		t.Fatalf("set-task failed: %v", err)
	}
	out.Reset()
	if err := Execute(nil, &out, Request{RootDir: root, Action: "promote", Category: "meta", Subcategory: "skill-writing", Variant: "alt-v2"}); err != nil {
		t.Fatalf("promote failed: %v", err)
	}
	out.Reset()
	if err := Execute(nil, &out, Request{RootDir: root, Action: "read", Path: "skills.json"}); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if err := Execute(nil, &out, Request{RootDir: root, Action: "toggle", Scope: "bad"}); err == nil {
		t.Fatalf("expected error for bad toggle scope")
	}
	if err := Execute(nil, &out, Request{RootDir: root, Action: "unknown"}); err == nil {
		t.Fatalf("expected error for unknown action")
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("boom") }

func makeReadOnly(t *testing.T, path string, mode os.FileMode) {
	t.Helper()
	if err := os.Chmod(path, mode); err != nil {
		t.Fatalf("chmod %s: %v", path, err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0755) })
}

func TestScanEdgeCasesAndFrontmatterFallbacks(t *testing.T) {
	emptyRoot := t.TempDir()
	if _, err := Scan(emptyRoot); err == nil {
		t.Fatalf("expected error when skills.json missing")
	}
	writeFixtureFile(t, emptyRoot, "skills.json", "{invalid")
	if _, err := Scan(emptyRoot); err == nil {
		t.Fatalf("expected error on invalid JSON")
	}
	writeFixtureFile(t, emptyRoot, "skills.json", `{}`)
	st, err := Scan(emptyRoot)
	if err != nil || len(st.AlwaysOn) != 0 || len(st.Categories) != 0 {
		t.Fatalf("expected empty state for empty manifest, got %+v err=%v", st, err)
	}

	// Hidden dirs, files directly in skills/, empty category dir, no frontmatter, line without colon, exact cat/sub key.
	writeFixtureFile(t, emptyRoot, "skills.json", `{"always_on":[],"tasks":{"cat/sub":"skills/cat/sub/primary/SKILL.md"}}`)
	writeFixtureFile(t, emptyRoot, "skills/AGENTS.md", "# index\n")
	writeFixtureFile(t, emptyRoot, "skills/.hidden/SKILL.md", "---\nname: hidden\n---\n")
	writeFixtureFile(t, emptyRoot, "skills/plain/SKILL.md", "# No frontmatter\n")
	if err := os.MkdirAll(filepath.Join(emptyRoot, "skills/empty-cat"), 0755); err != nil {
		t.Fatal(err)
	}
	writeFixtureFile(t, emptyRoot, "skills/cat/.hidden/primary/SKILL.md", "# hidden\n")
	writeFixtureFile(t, emptyRoot, "skills/cat/sub/.hidden/SKILL.md", "# hidden\n")
	if err := os.MkdirAll(filepath.Join(emptyRoot, "skills/cat/sub/empty-variant"), 0755); err != nil {
		t.Fatal(err)
	}
	writeFixtureFile(t, emptyRoot, "skills/cat/sub/primary/SKILL.md", "---\nnot-a-kv-line\ndescription: >-\n  Hello\n---\n")
	writeFixtureFile(t, emptyRoot, "skills/cat/alpha/primary/SKILL.md", "---\nname: alpha\ndescription: Alpha.\n---\n")

	st, err = Scan(emptyRoot)
	if err != nil {
		t.Fatalf("Scan edge fixture failed: %v", err)
	}
	if len(st.AlwaysOn) != 1 || st.AlwaysOn[0].Name != "plain" || st.AlwaysOn[0].Path != "skills/plain/SKILL.md" {
		t.Fatalf("unexpected always-on edge result: %+v", st.AlwaysOn)
	}
	if len(st.Categories) != 2 || st.Categories[0].Name != "cat" || st.Categories[1].Name != "empty-cat" || len(st.Categories[0].Subcategories) != 2 || st.Categories[0].Subcategories[0].Name != "alpha" || st.Categories[0].Subcategories[1].TaskKey != "cat/sub" || st.Categories[0].Subcategories[1].Variants[0].Name != "primary" {
		t.Fatalf("unexpected category edge result: %+v", st.Categories)
	}
}

func TestTogglePromoteSetTaskAndReadFileErrorPaths(t *testing.T) {
	root := setupFrameworkFixture(t)
	if _, err := ToggleAlwaysOn(root, "bad:name", true); err == nil {
		t.Fatalf("expected invalid segment error for colon")
	}
	// Missing skills.json when toggling always-on.
	noManifest := t.TempDir()
	writeFixtureFile(t, noManifest, "skills/a/SKILL.md", "# A\n")
	if _, err := ToggleAlwaysOn(noManifest, "a", true); err == nil {
		t.Fatalf("expected error when skills.json missing")
	}
	if _, err := ToggleOnDemand(root, Target{Category: "../bad", Subcategory: "sub", Variant: "v"}, true); err == nil {
		t.Fatalf("expected category validation error")
	}
	if _, err := ToggleOnDemand(root, Target{Category: "coding", Subcategory: "../bad", Variant: "v"}, true); err == nil {
		t.Fatalf("expected subcategory validation error")
	}
	if _, err := ToggleOnDemand(noManifest, Target{Category: "coding", Subcategory: "planning", Variant: "primary"}, true); err == nil {
		t.Fatalf("expected missing manifest error in ToggleOnDemand")
	}

	// ToggleOnDemand missing primary when disabling alt.
	noPrim := t.TempDir()
	writeFixtureFile(t, noPrim, "skills.json", `{"always_on":[],"tasks":{"c/s: t":"skills/c/s/alt/SKILL.md"}}`)
	writeFixtureFile(t, noPrim, "skills/c/s/alt/SKILL.md", "# Alt\n")
	if _, err := ToggleOnDemand(noPrim, Target{Category: "c", Subcategory: "s", Variant: "alt"}, false); err == nil {
		t.Fatalf("expected missing primary error")
	}

	// Promote error paths: invalid triple, missing primary, archive conflicts, double collision, missing manifest.
	if _, err := Promote(root, Target{Category: "../bad", Subcategory: "s", Variant: "alt"}, ""); err == nil {
		t.Fatalf("expected invalid triple error")
	}
	if _, err := Promote(noPrim, Target{Category: "c", Subcategory: "s", Variant: "alt"}, ""); err == nil {
		t.Fatalf("expected missing primary error in Promote")
	}
	if _, err := Promote(root, Target{Category: "coding", Subcategory: "planning", Variant: "agile-alt"}, "primary"); err == nil {
		t.Fatalf("expected conflict with primary archive name")
	}
	// Default name falls back to previous-primary when frontmatter name is "primary", and errors if both exist.
	colRoot := t.TempDir()
	writeFixtureFile(t, colRoot, "skills.json", `{"always_on":[],"tasks":{}}`)
	writeFixtureFile(t, colRoot, "skills/c/s/primary/SKILL.md", "---\nname: primary\n---\n")
	writeFixtureFile(t, colRoot, "skills/c/s/alt/SKILL.md", "---\nname: alt\n---\n")
	writeFixtureFile(t, colRoot, "skills/c/s/previous-primary/SKILL.md", "# 1\n")
	writeFixtureFile(t, colRoot, "skills/c/s/previous-primary-prev/SKILL.md", "# 2\n")
	if _, err := Promote(colRoot, Target{Category: "c", Subcategory: "s", Variant: "alt"}, ""); err == nil {
		t.Fatalf("expected double-collision archive error")
	}
	// Promote without pre-existing task key creates one.
	if err := os.RemoveAll(filepath.Join(colRoot, "skills/c/s/previous-primary-prev")); err != nil {
		t.Fatal(err)
	}
	if res, err := Promote(colRoot, Target{Category: "c", Subcategory: "s", Variant: "alt"}, ""); err != nil || res.ArchivedAs != "previous-primary-prev" {
		t.Fatalf("expected promotion creating task key, res=%+v err=%v", res, err)
	}
	// Promote when skills.json is missing fails before rename.
	noManProm := t.TempDir()
	writeFixtureFile(t, noManProm, "skills/c/s/primary/SKILL.md", "---\nname: old\n---\n")
	writeFixtureFile(t, noManProm, "skills/c/s/alt/SKILL.md", "---\nname: alt\n---\n")
	if _, err := Promote(noManProm, Target{Category: "c", Subcategory: "s", Variant: "alt"}, ""); err == nil {
		t.Fatalf("expected Promote error when manifest missing")
	}

	// SetTask error paths.
	if _, err := SetTask(root, Target{Category: "../bad", Subcategory: "s"}, "task"); err == nil {
		t.Fatalf("expected invalid category error")
	}
	if _, err := SetTask(root, Target{Category: "coding", Subcategory: "../bad"}, "task"); err == nil {
		t.Fatalf("expected invalid subcategory error")
	}
	if _, err := SetTask(noManProm, Target{Category: "c", Subcategory: "s"}, "task"); err == nil {
		t.Fatalf("expected missing manifest error in SetTask")
	}

	// ReadFile error paths: missing rootDir and directory ending in .md.
	if _, err := ReadFile(filepath.Join(root, "does-not-exist"), "skills.json"); err == nil {
		t.Fatalf("expected error for missing rootDir")
	}
	if err := os.MkdirAll(filepath.Join(root, "dir.md"), 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFile(root, "dir.md"); err == nil {
		t.Fatalf("expected error reading directory named dir.md")
	}

	// fileExists with empty rel returns false.
	if fileExists(root, "") {
		t.Fatalf("expected empty rel to not exist")
	}
}

func TestWriteFailuresAndExecuteStreamErrors(t *testing.T) {
	root := setupFrameworkFixture(t)
	manifestPath := filepath.Join(root, "skills.json")
	makeReadOnly(t, manifestPath, 0444)

	if _, err := ToggleAlwaysOn(root, "alpha-guard", true); err == nil {
		t.Fatalf("expected write error on read-only skills.json")
	}
	if _, err := ToggleOnDemand(root, Target{Category: "coding", Subcategory: "planning", Variant: "agile-alt"}, true); err == nil {
		t.Fatalf("expected write error in ToggleOnDemand")
	}
	if _, err := SetTask(root, Target{Category: "coding", Subcategory: "planning"}, "Updated"); err == nil {
		t.Fatalf("expected write error in SetTask")
	}
	if _, err := Promote(root, Target{Category: "coding", Subcategory: "planning", Variant: "agile-alt"}, "old-planner"); err == nil {
		t.Fatalf("expected write error in Promote")
	}

	// Read-only subcategory dir fails os.Rename in swapVariantDirs.
	roRoot := setupFrameworkFixture(t)
	subDir := filepath.Join(roRoot, "skills/coding/planning")
	makeReadOnly(t, subDir, 0555)
	if _, err := Promote(roRoot, Target{Category: "coding", Subcategory: "planning", Variant: "agile-alt"}, "old-planner"); err == nil {
		t.Fatalf("expected rename error on read-only subcategory dir")
	}

	// Execute error paths: errReader, bad JSON, and empty RootDir default ".".
	var out bytes.Buffer
	if err := Execute(errReader{}, &out, Request{RootDir: root}); err == nil {
		t.Fatalf("expected read error from Execute")
	}
	if err := Execute(strings.NewReader("{bad"), &out, Request{RootDir: root}); err == nil {
		t.Fatalf("expected JSON unmarshal error from Execute")
	}
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWD) })
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := Execute(nil, &out, Request{}); err != nil {
		t.Fatalf("expected default RootDir '.' to work: %v", err)
	}
}

func TestValidateDetectsManifestAndTreeViolations(t *testing.T) {
	cleanRoot := setupFrameworkFixture(t)
	rep, err := Validate(cleanRoot)
	if err != nil || !rep.Valid || len(rep.Violations) != 0 {
		t.Fatalf("expected clean fixture valid, got rep=%+v err=%v", rep, err)
	}
	minimalRoot := t.TempDir()
	writeFixtureFile(t, minimalRoot, "skills.json", `{"always_on":[],"tasks":{}}`)
	if minRep, err := Validate(minimalRoot); err != nil || !minRep.Valid {
		t.Fatalf("expected minimal repo without skills/ valid, got rep=%+v err=%v", minRep, err)
	}

	root := setupFrameworkFixture(t)
	writeFixtureFile(t, root, "skills/concise-style/scripts/primary/SKILL.md", "---\nname: bad-nested\n---\n")
	writeFixtureFile(t, root, "skills.json", `{
  "always_on": [
    "skills/concise-style/SKILL.md",
    "skills/concise-style/SKILL.md",
    "skills/missing-skill/SKILL.md",
    "skills/always-on/concise-style/SKILL.md"
  ],
  "tasks": {
    "bad-task-key": "skills/coding/planning/primary/SKILL.md",
    "badscope: missing slash": "skills/coding/planning/primary/SKILL.md",
    "coding/planning: First": "skills/coding/planning/missing-alt/SKILL.md",
    "coding/planning: Second": "skills/concise-style/SKILL.md",
    "meta/skill-writing: Wrong scope": "skills/coding/planning/primary/SKILL.md",
    "concise-style/scripts: Collides with always-on": "skills/concise-style/scripts/primary/SKILL.md"
  }
}`)
	writeFixtureFile(t, root, "skills/writing/docs/primary/SKILL.md", "---\nname: docgen\nactivation: on-demand\ncategory: writing\nsubcategory: docs\ndescription: Human docs.\n---\n")
	writeFixtureFile(t, root, "skills/writing/orphan/alt-only/SKILL.md", "---\nname: alt\n---\n")
	writeFixtureFile(t, root, "skills/root-stray.json", `{}`)
	writeFixtureFile(t, root, "skills/concise-style/always-stray.json", `{}`)
	writeFixtureFile(t, root, "skills/coding/stray.json", `{}`)
	writeFixtureFile(t, root, "skills/.hidden/ignored.json", `{}`)

	rep, err = Validate(root)
	if err != nil {
		t.Fatalf("Validate returned error: %v", err)
	}
	if rep.Valid {
		t.Fatalf("expected invalid report, got Valid=true")
	}
	joined := strings.Join(rep.Violations, "\n")
	for _, want := range []string{
		"duplicate always_on entry",
		"missing-skill",
		"skills/always-on/concise-style/SKILL.md",
		"invalid task key",
		"duplicate task entry",
		"broken task target for coding/planning",
		"broken task target for meta/skill-writing",
		"broken task target for concise-style/scripts",
		"unregistered subcategory writing/docs",
		"missing primary/SKILL.md",
		"skills/root-stray.json",
		"skills/concise-style/always-stray.json",
		"skills/coding/stray.json",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected violation containing %q, got:\n%s", want, joined)
		}
	}
	if strings.Contains(joined, "ignored.json") {
		t.Fatalf("hidden dir JSON must be ignored, got:\n%s", joined)
	}
	if _, err := Validate(t.TempDir()); err == nil {
		t.Fatalf("expected error when skills.json missing")
	}
}

func TestReconcileRepairsDriftPreservingAlwaysOnOrder(t *testing.T) {
	cleanRoot := setupFrameworkFixture(t)
	noop, err := Reconcile(cleanRoot)
	if err != nil || noop.Changed {
		t.Fatalf("expected clean repo reconcile Changed=false, got rep=%+v err=%v", noop, err)
	}

	root := setupFrameworkFixture(t)
	writeFixtureFile(t, root, "skills/zeta-guard/SKILL.md", "---\nname: zeta-guard\nactivation: always-on\ndescription: Zeta.\n---\n")
	writeFixtureFile(t, root, "skills/concise-style/scripts/primary/SKILL.md", "---\nname: nested\n---\n")
	writeFixtureFile(t, root, "skills/writing/docs/primary/SKILL.md", "---\nname: docgen\nactivation: on-demand\ncategory: writing\nsubcategory: docs\ndescription: Writes human docs.\n---\n")
	writeFixtureFile(t, root, "skills/writing/notes/primary/SKILL.md", "---\nname: notes\n---\n")
	writeFixtureFile(t, root, "skills.json", `{
  "always_on": [
    "skills/zeta-guard/SKILL.md",
    "skills/missing-one/SKILL.md",
    "skills/always-on/concise-style/SKILL.md",
    "skills/zeta-guard/SKILL.md",
    "skills/alpha-guard/SKILL.md"
  ],
  "tasks": {
    "bad-key": "skills/coding/planning/primary/SKILL.md",
    "ghost/sub: Deleted": "skills/ghost/sub/primary/SKILL.md",
    "concise-style/scripts: Colliding": "skills/concise-style/scripts/primary/SKILL.md",
    "coding/planning: Primary plan": "skills/coding/planning/deleted-alt/SKILL.md",
    "coding/planning: Secondary duplicate plan": "skills/coding/planning/primary/SKILL.md",
    "meta/skill-writing: Authoring skills": "skills/meta/skill-writing/alt-v2/SKILL.md"
  }
}`)

	rep, err := Reconcile(root)
	if err != nil {
		t.Fatalf("Reconcile failed: %v", err)
	}
	if !rep.Changed || len(rep.RemovedAlwaysOn) != 3 || len(rep.RemovedTasks) != 4 || len(rep.RevertedToPrimary) != 1 || len(rep.RegisteredTasks) != 2 {
		t.Fatalf("unexpected reconcile report: %+v", rep)
	}

	m, err := loadManifest(root)
	if err != nil {
		t.Fatal(err)
	}
	wantAlways := []string{"skills/zeta-guard/SKILL.md", "skills/alpha-guard/SKILL.md"}
	if strings.Join(m.AlwaysOn, ",") != strings.Join(wantAlways, ",") {
		t.Fatalf("expected preserved order %v, got %v", wantAlways, m.AlwaysOn)
	}
	if m.Tasks["coding/planning: Primary plan"] != "skills/coding/planning/primary/SKILL.md" {
		t.Fatalf("expected coding/planning reverted to primary, got %v", m.Tasks)
	}
	if m.Tasks["writing/docs: Writes human docs."] != "skills/writing/docs/primary/SKILL.md" {
		t.Fatalf("expected writing/docs registered with frontmatter desc, got %v", m.Tasks)
	}
	if m.Tasks["writing/notes: notes"] != "skills/writing/notes/primary/SKILL.md" {
		t.Fatalf("expected writing/notes registered with fallback desc, got %v", m.Tasks)
	}

	valRep, err := Validate(root)
	if err != nil || !valRep.Valid {
		t.Fatalf("expected Validate to pass after Reconcile, got rep=%+v err=%v", valRep, err)
	}

	// Execute dispatch for validate & reconcile.
	var out bytes.Buffer
	if err := Execute(nil, &out, Request{RootDir: root, Action: "validate"}); err != nil || !strings.Contains(out.String(), `"valid": true`) {
		t.Fatalf("Execute validate failed: err=%v out=%s", err, out.String())
	}
	out.Reset()
	if err := Execute(nil, &out, Request{RootDir: root, Action: "reconcile"}); err != nil || !strings.Contains(out.String(), `"changed": false`) {
		t.Fatalf("Execute reconcile failed: err=%v out=%s", err, out.String())
	}

	// Error paths: missing manifest and read-only manifest.
	if _, err := Reconcile(t.TempDir()); err == nil {
		t.Fatalf("expected error on missing manifest in Reconcile")
	}
	roRoot := setupFrameworkFixture(t)
	writeFixtureFile(t, roRoot, "skills.json", `{"always_on":["skills/missing/SKILL.md"],"tasks":{}}`)
	makeReadOnly(t, filepath.Join(roRoot, "skills.json"), 0444)
	if _, err := Reconcile(roRoot); err == nil {
		t.Fatalf("expected write error on read-only manifest in Reconcile")
	}
}

func TestCreateSubcategoryCreatesPrimaryAndRegistersTask(t *testing.T) {
	root := setupFrameworkFixture(t)
	state, err := CreateSubcategory(root, CreateSubcategoryRequest{
		Category:    "writing",
		Subcategory: "changelog",
		Name:        "changelog-writer",
		Description: "Generates concise release changelogs.",
		Task:        "Writing release notes and changelogs",
	})
	if err != nil {
		t.Fatalf("CreateSubcategory failed: %v", err)
	}
	skillBody, err := os.ReadFile(filepath.Join(root, "skills/writing/changelog/primary/SKILL.md"))
	if err != nil {
		t.Fatalf("expected primary SKILL.md created: %v", err)
	}
	for _, want := range []string{
		"name: changelog-writer",
		"activation: on-demand",
		"category: writing",
		"subcategory: changelog",
		"Generates concise release changelogs.",
	} {
		if !strings.Contains(string(skillBody), want) {
			t.Fatalf("primary SKILL.md missing %q:\n%s", want, string(skillBody))
		}
	}
	m, err := loadManifest(root)
	if err != nil {
		t.Fatal(err)
	}
	wantRel := "skills/writing/changelog/primary/SKILL.md"
	if m.Tasks["writing/changelog: Writing release notes and changelogs"] != wantRel {
		t.Fatalf("expected task registered in skills.json, got %v", m.Tasks)
	}
	if len(state.Categories) != 3 {
		t.Fatalf("expected 3 categories after creation, got %d", len(state.Categories))
	}

	// Empty task defaults to description via Execute dispatch.
	var out bytes.Buffer
	err = Execute(nil, &out, Request{
		RootDir:     root,
		Action:      "create-subcategory",
		Category:    "writing",
		Subcategory: "tutorials",
		Name:        "tutorial-author",
		Description: "Authors step-by-step guides.",
	})
	if err != nil {
		t.Fatalf("Execute create-subcategory failed: %v", err)
	}
	m, _ = loadManifest(root)
	if m.Tasks["writing/tutorials: Authors step-by-step guides."] != "skills/writing/tutorials/primary/SKILL.md" {
		t.Fatalf("expected default task description in manifest, got %v", m.Tasks)
	}

	// Rejects collision when skills/<category>/SKILL.md already exists as an always-on skill.
	if _, err := CreateSubcategory(root, CreateSubcategoryRequest{
		Category: "concise-style", Subcategory: "sub", Name: "clash", Description: "Should fail.",
	}); err == nil || !strings.Contains(err.Error(), "always-on") {
		t.Fatalf("expected always-on collision error in CreateSubcategory, got: %v", err)
	}
	if fileExists(root, "skills/concise-style/sub/primary/SKILL.md") {
		t.Fatalf("colliding CreateSubcategory must not create files on disk")
	}

	// Error cases: already exists, invalid segments, missing description, missing manifest, fs write errors.
	if _, err := CreateSubcategory(root, CreateSubcategoryRequest{
		Category: "writing", Subcategory: "changelog", Name: "dup", Description: "Duplicate.",
	}); err == nil {
		t.Fatalf("expected error when primary SKILL.md already exists")
	}
	for _, bad := range []CreateSubcategoryRequest{
		{Category: "BadCat", Subcategory: "sub", Name: "n", Description: "d"},
		{Category: "cat", Subcategory: ".bad", Name: "n", Description: "d"},
		{Category: "cat", Subcategory: "sub", Name: "Bad Name", Description: "d"},
		{Category: "cat", Subcategory: "sub", Name: "ok", Description: "   "},
	} {
		if _, err := CreateSubcategory(root, bad); err == nil {
			t.Fatalf("expected validation error for %+v", bad)
		}
	}
	if _, err := CreateSubcategory(t.TempDir(), CreateSubcategoryRequest{
		Category: "writing", Subcategory: "new-sub", Name: "n", Description: "d",
	}); err == nil {
		t.Fatalf("expected error when skills.json missing")
	}
	roSkillRoot := setupFrameworkFixture(t)
	makeReadOnly(t, filepath.Join(roSkillRoot, "skills"), 0555)
	if _, err := CreateSubcategory(roSkillRoot, CreateSubcategoryRequest{
		Category: "writing", Subcategory: "blocked", Name: "n", Description: "d",
	}); err == nil {
		t.Fatalf("expected mkdir error on read-only skills directory")
	}
	roWriteRoot := setupFrameworkFixture(t)
	primaryDir := filepath.Join(roWriteRoot, "skills/writing/ro-sub/primary")
	if err := os.MkdirAll(primaryDir, 0755); err != nil {
		t.Fatal(err)
	}
	makeReadOnly(t, primaryDir, 0555)
	if _, err := CreateSubcategory(roWriteRoot, CreateSubcategoryRequest{
		Category: "writing", Subcategory: "ro-sub", Name: "n", Description: "d",
	}); err == nil {
		t.Fatalf("expected write error on read-only primary dir")
	}
	roManRoot := setupFrameworkFixture(t)
	makeReadOnly(t, filepath.Join(roManRoot, "skills.json"), 0444)
	if _, err := CreateSubcategory(roManRoot, CreateSubcategoryRequest{
		Category: "writing", Subcategory: "ro-man", Name: "n", Description: "d",
	}); err == nil {
		t.Fatalf("expected saveManifest error on read-only skills.json")
	}
}

func TestPromoteAutoSyncRunsPresentToolsAndReportsErrors(t *testing.T) {
	root := setupFrameworkFixture(t)
	writeFixtureFile(t, root, "skills/writing/documentation/primary/scripts/go.mod", "module example.com/test/docgen\n\ngo 1.23.2\n")
	writeFixtureFile(t, root, "skills/writing/documentation/primary/scripts/cmd/docsync/main.go",
		"package main\nimport (\"flag\"; \"os\"; \"path/filepath\")\nfunc main() {\n\tr := flag.String(\"root\", \".\", \"\")\n\tflag.Parse()\n\t_ = os.WriteFile(filepath.Join(*r, \"docsync.ran\"), []byte(\"ok\"), 0644)\n}\n")
	writeFixtureFile(t, root, "skills/meta/skill-writing/primary/scripts/go.mod", "module example.com/test/skillcr\n\ngo 1.23.2\n")
	writeFixtureFile(t, root, "skills/meta/skill-writing/primary/scripts/cmd/agentstree/main.go",
		"package main\nimport (\"flag\"; \"os\"; \"path/filepath\")\nfunc main() {\n\tr := flag.String(\"root\", \".\", \"\")\n\tflag.Parse()\n\t_ = os.WriteFile(filepath.Join(*r, \"agentstree.ran\"), []byte(\"ok\"), 0644)\n}\n")

	res, err := Promote(root, Target{Category: "coding", Subcategory: "planning", Variant: "agile-alt"}, "old-planner")
	if err != nil {
		t.Fatalf("Promote with present sync tools failed: %v", err)
	}
	if !res.SyncedDocs || !res.SyncedAgents {
		t.Fatalf("expected SyncedDocs=true and SyncedAgents=true, got %+v", res)
	}
	if !fileExists(root, "docsync.ran") || !fileExists(root, "agentstree.ran") {
		t.Fatalf("expected real sync tool runners to execute and create marker files")
	}

	// Failing real tool exercises defaultSyncToolRunner error path.
	failDocsRoot := setupFrameworkFixture(t)
	writeFixtureFile(t, failDocsRoot, "skills/writing/documentation/primary/scripts/go.mod", "module example.com/test/docfail\n\ngo 1.23.2\n")
	writeFixtureFile(t, failDocsRoot, "skills/writing/documentation/primary/scripts/cmd/docsync/main.go",
		"package main\nimport \"os\"\nfunc main() { os.Exit(1) }\n")
	if _, err := Promote(failDocsRoot, Target{Category: "coding", Subcategory: "planning", Variant: "agile-alt"}, "old-planner"); err == nil {
		t.Fatalf("expected error when docsync tool exits non-zero")
	}

	// Failing agentstree tool via package-level runner var.
	failAgentsRoot := setupFrameworkFixture(t)
	writeFixtureFile(t, failAgentsRoot, "skills/meta/skill-writing/primary/scripts/cmd/agentstree/main.go", "package main\n")
	origRunner := syncToolRunner
	syncToolRunner = func(_, _, _ string) error { return errors.New("agentstree failed") }
	t.Cleanup(func() { syncToolRunner = origRunner })
	if _, err := Promote(failAgentsRoot, Target{Category: "coding", Subcategory: "planning", Variant: "agile-alt"}, "old-planner"); err == nil {
		t.Fatalf("expected error when agentstree runner fails")
	}
}
