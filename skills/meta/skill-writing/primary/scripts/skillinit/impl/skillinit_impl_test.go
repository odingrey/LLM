package impl

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type badReader struct{}

func (badReader) Read([]byte) (int, error) {
	return 0, errors.New("read failed")
}

type badWriter struct{}

func (badWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}

func TestScaffoldAlwaysOnSkill(t *testing.T) {
	tmp := t.TempDir()
	var out bytes.Buffer
	res, err := Scaffold(nil, &out, Spec{
		RootDir:     tmp,
		Name:        "style-guard",
		Activation:  "always-on",
		Description: "Enforces baseline style conventions in every session.",
	})
	if err != nil {
		t.Fatalf("Scaffold failed: %v", err)
	}

	wantDir := filepath.Join(tmp, "skills", "style-guard")
	if res.SkillDir != wantDir || res.Activation != "always-on" || res.Registered {
		t.Fatalf("unexpected result: %+v", res)
	}
	if res.AgentsSync == 0 {
		t.Fatalf("expected AGENTS.md files to be synced")
	}

	skillMD := mustRead(t, filepath.Join(wantDir, "SKILL.md"))
	for _, want := range []string{
		"name: style-guard",
		"activation: always-on",
		"Enforces baseline style conventions in every session.",
	} {
		if !strings.Contains(skillMD, want) {
			t.Fatalf("SKILL.md missing %q:\n%s", want, skillMD)
		}
	}

	goMod := mustRead(t, filepath.Join(wantDir, "scripts", "go.mod"))
	if !strings.Contains(goMod, "module example.com/llm/style-guard/scripts") {
		t.Fatalf("unexpected go.mod:\n%s", goMod)
	}

	if _, err := os.Stat(filepath.Join(wantDir, "AGENTS.md")); err != nil {
		t.Fatalf("expected AGENTS.md in skill dir: %v", err)
	}

	noScripts := false
	out.Reset()
	res2, err := Scaffold(nil, &out, Spec{
		RootDir:     tmp,
		Name:        "tone-rules",
		Activation:  "always-on",
		Description: "Sets prose clarity rules without Go scripts.",
		WithScripts: &noScripts,
	})
	if err != nil {
		t.Fatalf("Scaffold without scripts failed: %v", err)
	}
	if len(res2.Created) != 1 {
		t.Fatalf("expected 1 created file without scripts, got %v", res2.Created)
	}
	if _, err := os.Stat(filepath.Join(res2.SkillDir, "scripts")); !os.IsNotExist(err) {
		t.Fatalf("expected no scripts/ directory when WithScripts is false")
	}
}

func TestScaffoldOnDemandPrimaryAndAlternative(t *testing.T) {
	tmp := t.TempDir()
	manifestPath := filepath.Join(tmp, "skills.json")
	if err := os.WriteFile(manifestPath, []byte(`{"always_on": [], "tasks": {}}`+"\n"), 0644); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	res, err := Scaffold(nil, &out, Spec{
		RootDir:     tmp,
		Name:        "api-tester",
		Category:    "coding",
		Subcategory: "testing",
		Description: "Writes and executes API integration test suites.",
		Task:        "Writing or running API integration tests",
	})
	if err != nil {
		t.Fatalf("Scaffold primary failed: %v", err)
	}
	wantDir := filepath.Join(tmp, "skills", "coding", "testing", "primary")
	if res.SkillDir != wantDir || res.Variant != "primary" || !res.Registered {
		t.Fatalf("unexpected primary result: %+v", res)
	}

	skillMD := mustRead(t, filepath.Join(wantDir, "SKILL.md"))
	for _, want := range []string{
		"name: api-tester",
		"activation: on-demand",
		"category: coding",
		"subcategory: testing",
	} {
		if !strings.Contains(skillMD, want) {
			t.Fatalf("primary SKILL.md missing %q:\n%s", want, skillMD)
		}
	}

	manifestText := mustRead(t, manifestPath)
	wantKey := `"coding/testing: Writing or running API integration tests": "skills/coding/testing/primary/SKILL.md"`
	if !strings.Contains(manifestText, wantKey) {
		t.Fatalf("skills.json missing registered entry %s:\n%s", wantKey, manifestText)
	}

	// Re-scaffolding the same primary must be idempotent and not duplicate registration.
	out.Reset()
	resDup, err := Scaffold(nil, &out, Spec{
		RootDir:     tmp,
		Name:        "api-tester",
		Category:    "coding",
		Subcategory: "testing",
		Description: "Different description should not overwrite existing files.",
		Task:        "Different task should not duplicate",
	})
	if err != nil {
		t.Fatalf("re-scaffold primary failed: %v", err)
	}
	if resDup.Registered {
		t.Fatalf("expected Registered=false when subcategory already exists in skills.json")
	}

	// Scaffolding a sibling alternative must NOT alter skills.json and must keep module name independent of variant.
	out.Reset()
	resAlt, err := Scaffold(nil, &out, Spec{
		RootDir:     tmp,
		Name:        "api-tester-fast",
		Category:    "coding",
		Subcategory: "testing",
		Variant:     "fast-runner",
		Description: "Alternative fast testing workflow for A/B experiments.",
	})
	if err != nil {
		t.Fatalf("Scaffold alternative failed: %v", err)
	}
	wantAltDir := filepath.Join(tmp, "skills", "coding", "testing", "fast-runner")
	if resAlt.SkillDir != wantAltDir || resAlt.Registered {
		t.Fatalf("unexpected alt result: %+v", resAlt)
	}
	altGoMod := mustRead(t, filepath.Join(wantAltDir, "scripts", "go.mod"))
	if !strings.Contains(altGoMod, "module example.com/llm/api-tester-fast/scripts") {
		t.Fatalf("expected module path independent of variant, got:\n%s", altGoMod)
	}

	// Scaffolding another primary without Task falls back to Description.
	out.Reset()
	resFallback, err := Scaffold(nil, &out, Spec{
		RootDir:     tmp,
		Name:        "release-notes",
		Category:    "writing",
		Subcategory: "changelog",
		Description: "Generates concise release notes from git commits.",
	})
	if err != nil || !resFallback.Registered {
		t.Fatalf("expected fallback registration, got res=%+v err=%v", resFallback, err)
	}
	manifestText2 := mustRead(t, manifestPath)
	if !strings.Contains(manifestText2, `"writing/changelog: Generates concise release notes from git commits."`) {
		t.Fatalf("expected description fallback in skills.json:\n%s", manifestText2)
	}
}

func TestScaffoldJSONOverridesAndMissingManifest(t *testing.T) {
	tmp := t.TempDir()
	noManifestRoot := filepath.Join(tmp, "no-manifest")
	if err := os.MkdirAll(noManifestRoot, 0755); err != nil {
		t.Fatal(err)
	}

	input := `{
		"root_dir": "` + filepath.ToSlash(noManifestRoot) + `",
		"name": "doc-checker",
		"activation": "on-demand",
		"category": "writing",
		"subcategory": "qa",
		"variant": "primary",
		"description": "Audits documentation grammar and clarity.",
		"task": "Reviewing documentation quality",
		"module_path": "example.com/custom/doc-checker/scripts",
		"with_scripts": true
	}`
	var out bytes.Buffer
	res, err := Scaffold(strings.NewReader(input), &out, Spec{})
	if err != nil {
		t.Fatalf("Scaffold with JSON overrides failed: %v", err)
	}
	if res.Registered {
		t.Fatalf("expected Registered=false when skills.json does not exist")
	}
	goMod := mustRead(t, filepath.Join(res.SkillDir, "scripts", "go.mod"))
	if !strings.Contains(goMod, "module example.com/custom/doc-checker/scripts") {
		t.Fatalf("expected custom module_path override, got:\n%s", goMod)
	}

	// Empty {} skills.json should initialize always_on and tasks cleanly.
	emptyManifestRoot := filepath.Join(tmp, "empty-manifest")
	if err := os.MkdirAll(emptyManifestRoot, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(emptyManifestRoot, "skills.json"), []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	res2, err := Scaffold(strings.NewReader("   "), &out, Spec{
		RootDir:     emptyManifestRoot,
		Name:        "quick-skill",
		Category:    "meta",
		Subcategory: "helpers",
		Description: "Helper skill for empty manifest initialization.",
	})
	if err != nil || !res2.Registered {
		t.Fatalf("expected empty manifest registration to succeed, got res=%+v err=%v", res2, err)
	}

	// Partial JSON override should preserve base fields not set in JSON.
	out.Reset()
	res3, err := Scaffold(strings.NewReader(`{"name": "partial-skill", "description": "Merged with base root."}`), &out, Spec{
		RootDir:    emptyManifestRoot,
		Activation: "always-on",
	})
	if err != nil || res3.Activation != "always-on" {
		t.Fatalf("expected partial override to preserve base fields, got res=%+v err=%v", res3, err)
	}
}

func TestScaffoldValidationAndErrors(t *testing.T) {
	tmp := t.TempDir()
	var out bytes.Buffer

	cases := []struct {
		name string
		r    string
		spec Spec
	}{
		{"invalid JSON", "{bad", Spec{RootDir: tmp}},
		{"missing name", "", Spec{RootDir: tmp, Description: "desc"}},
		{"missing description", "", Spec{RootDir: tmp, Name: "foo", Activation: "always-on"}},
		{"invalid activation", "", Spec{RootDir: tmp, Name: "foo", Activation: "manual", Description: "desc"}},
		{"missing category", "", Spec{RootDir: tmp, Name: "foo", Activation: "on-demand", Subcategory: "sub", Description: "desc"}},
		{"missing subcategory", "", Spec{RootDir: tmp, Name: "foo", Activation: "on-demand", Category: "cat", Description: "desc"}},
		{"traversal name", "", Spec{RootDir: tmp, Name: "../escape", Activation: "always-on", Description: "desc"}},
		{"dot-prefixed name", "", Spec{RootDir: tmp, Name: ".hidden", Activation: "always-on", Description: "desc"}},
		{"colon name", "", Spec{RootDir: tmp, Name: "foo:bar", Activation: "always-on", Description: "desc"}},
		{"whitespace name", "", Spec{RootDir: tmp, Name: "foo bar", Activation: "always-on", Description: "desc"}},
		{"uppercase name", "", Spec{RootDir: tmp, Name: "UpperName", Activation: "always-on", Description: "desc"}},
		{"leading dash name", "", Spec{RootDir: tmp, Name: "-bad", Activation: "always-on", Description: "desc"}},
		{"traversal category", "", Spec{RootDir: tmp, Name: "foo", Category: "a/b", Subcategory: "sub", Description: "desc"}},
		{"uppercase subcategory", "", Spec{RootDir: tmp, Name: "foo", Category: "cat", Subcategory: "BadSub", Description: "desc"}},
		{"traversal variant", "", Spec{RootDir: tmp, Name: "foo", Category: "cat", Subcategory: "sub", Variant: "..", Description: "desc"}},
		{"dot variant", "", Spec{RootDir: tmp, Name: "foo", Category: "cat", Subcategory: "sub", Variant: ".alt", Description: "desc"}},
		{"alternative without primary", "", Spec{RootDir: tmp, Name: "alt-orphan", Category: "coding", Subcategory: "orphan-sub", Variant: "fast-alt", Description: "desc"}},
		{"reserved always-on name", "", Spec{RootDir: tmp, Name: "always-on", Activation: "always-on", Description: "desc"}},
		{"reserved on-demand name", "", Spec{RootDir: tmp, Name: "on-demand", Activation: "always-on", Description: "desc"}},
		{"reserved on-demand category", "", Spec{RootDir: tmp, Name: "foo", Activation: "on-demand", Category: "on-demand", Subcategory: "sub", Description: "desc"}},
		{"reserved always-on category", "", Spec{RootDir: tmp, Name: "foo", Activation: "on-demand", Category: "always-on", Subcategory: "sub", Description: "desc"}},
	}
	for _, tc := range cases {
		var r io.Reader
		if tc.r != "" {
			r = strings.NewReader(tc.r)
		}
		if _, err := Scaffold(r, &out, tc.spec); err == nil {
			t.Fatalf("case %q: expected error, got nil", tc.name)
		}
	}

	if _, err := Scaffold(badReader{}, &out, Spec{}); err == nil {
		t.Fatalf("expected reader error")
	}

	// Corrupt skills.json
	corruptRoot := filepath.Join(tmp, "corrupt")
	_ = os.MkdirAll(corruptRoot, 0755)
	_ = os.WriteFile(filepath.Join(corruptRoot, "skills.json"), []byte("{not-json"), 0644)
	if _, err := Scaffold(nil, &out, Spec{
		RootDir: corruptRoot, Name: "s1", Category: "cat", Subcategory: "sub", Description: "desc",
	}); err == nil {
		t.Fatalf("expected error on corrupt skills.json")
	}

	// Unreadable skills.json (directory instead of file)
	dirManifestRoot := filepath.Join(tmp, "dir-manifest")
	_ = os.MkdirAll(filepath.Join(dirManifestRoot, "skills.json"), 0755)
	if _, err := Scaffold(nil, &out, Spec{
		RootDir: dirManifestRoot, Name: "s1", Category: "cat", Subcategory: "sub", Description: "desc",
	}); err == nil {
		t.Fatalf("expected error when skills.json is a directory")
	}

	// Collision checks: always-on skill cannot collide with an existing on-demand category dir,
	// and on-demand category cannot collide with an existing always-on skill.
	collisionRoot := filepath.Join(tmp, "collisions")
	if _, err := Scaffold(nil, &out, Spec{
		RootDir: collisionRoot, Name: "plan-bot", Category: "coding", Subcategory: "planning", Description: "Plans software.",
	}); err != nil {
		t.Fatalf("setup on-demand skill failed: %v", err)
	}
	if _, err := Scaffold(nil, &out, Spec{
		RootDir: collisionRoot, Name: "coding", Activation: "always-on", Description: "Collides with category dir.",
	}); err == nil {
		t.Fatalf("expected error when always-on name collides with existing on-demand category dir")
	}
	if _, err := Scaffold(nil, &out, Spec{
		RootDir: collisionRoot, Name: "style-guard", Activation: "always-on", Description: "Always-on style rules.",
	}); err != nil {
		t.Fatalf("setup always-on skill failed: %v", err)
	}
	if _, err := Scaffold(nil, &out, Spec{
		RootDir: collisionRoot, Name: "nested-bot", Category: "style-guard", Subcategory: "rules", Description: "Collides with always-on skill.",
	}); err == nil {
		t.Fatalf("expected error when on-demand category collides with existing always-on skill")
	}

	// Filesystem write errors: read-only root, read-only skill dir, read-only scripts dir, read-only parent during sync
	roRoot := filepath.Join(tmp, "ro-root")
	_ = os.MkdirAll(roRoot, 0755)
	_ = os.Chmod(roRoot, 0500)
	defer func() { _ = os.Chmod(roRoot, 0755) }()
	if _, err := Scaffold(nil, &out, Spec{RootDir: roRoot, Name: "s1", Activation: "always-on", Description: "desc"}); err == nil {
		t.Fatalf("expected mkdir error on read-only root")
	}

	roSkillRoot := filepath.Join(tmp, "ro-skill")
	skillDir := filepath.Join(roSkillRoot, "skills", "cat", "sub", "primary")
	_ = os.MkdirAll(skillDir, 0755)
	_ = os.Chmod(skillDir, 0500)
	defer func() { _ = os.Chmod(skillDir, 0755) }()
	if _, err := Scaffold(nil, &out, Spec{RootDir: roSkillRoot, Name: "s1", Category: "cat", Subcategory: "sub", Description: "desc"}); err == nil {
		t.Fatalf("expected SKILL.md write error on read-only skill dir")
	}

	roScriptsParent := filepath.Join(tmp, "ro-scripts-parent")
	spDir := filepath.Join(roScriptsParent, "skills", "s1")
	_ = os.MkdirAll(spDir, 0755)
	_ = os.WriteFile(filepath.Join(spDir, "SKILL.md"), []byte("existing"), 0644)
	_ = os.Chmod(spDir, 0500)
	defer func() { _ = os.Chmod(spDir, 0755) }()
	if _, err := Scaffold(nil, &out, Spec{RootDir: roScriptsParent, Name: "s1", Activation: "always-on", Description: "desc"}); err == nil {
		t.Fatalf("expected scripts mkdir error on read-only skill dir")
	}

	roScriptsDirRoot := filepath.Join(tmp, "ro-scripts")
	scriptsDir := filepath.Join(roScriptsDirRoot, "skills", "s1", "scripts")
	_ = os.MkdirAll(scriptsDir, 0755)
	_ = os.WriteFile(filepath.Join(roScriptsDirRoot, "skills", "s1", "SKILL.md"), []byte("existing"), 0644)
	_ = os.Chmod(scriptsDir, 0500)
	defer func() { _ = os.Chmod(scriptsDir, 0755) }()
	if _, err := Scaffold(nil, &out, Spec{RootDir: roScriptsDirRoot, Name: "s1", Activation: "always-on", Description: "desc"}); err == nil {
		t.Fatalf("expected go.mod write error on read-only scripts dir")
	}

	// agentstree.Sync error (skill files already exist in writable dir, root itself read-only)
	roSyncRoot := filepath.Join(tmp, "ro-sync")
	syncSkillDir := filepath.Join(roSyncRoot, "skills", "s1", "scripts")
	_ = os.MkdirAll(syncSkillDir, 0755)
	_ = os.WriteFile(filepath.Join(roSyncRoot, "skills", "s1", "SKILL.md"), []byte("ok"), 0644)
	_ = os.WriteFile(filepath.Join(syncSkillDir, "go.mod"), []byte("module x\n"), 0644)
	_ = os.Chmod(roSyncRoot, 0500)
	defer func() { _ = os.Chmod(roSyncRoot, 0755) }()
	if _, err := Scaffold(nil, &out, Spec{RootDir: roSyncRoot, Name: "s1", Activation: "always-on", Description: "desc"}); err == nil {
		t.Fatalf("expected AGENTS.md sync error on read-only root")
	}

	// Writer error
	okRoot := filepath.Join(tmp, "ok-writer")
	_ = os.MkdirAll(okRoot, 0755)
	if _, err := Scaffold(nil, badWriter{}, Spec{RootDir: okRoot, Name: "s1", Activation: "always-on", Description: "desc"}); err == nil {
		t.Fatalf("expected writer error")
	}
}

func mustRead(t *testing.T, p string) string {
	t.Helper()
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read %s: %v", p, err)
	}
	return string(data)
}
