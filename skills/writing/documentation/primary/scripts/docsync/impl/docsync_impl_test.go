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

type failReader struct{}

func (failReader) Read([]byte) (int, error) {
	return 0, errors.New("read failed")
}

func TestSyncMirrorsFrameworkFilesAndSkipsIgnoredPaths(t *testing.T) {
	tmp := t.TempDir()

	// Ignored paths: pre-existing docs/agents, hidden dirs/files, AGENTS.md
	agentConfig := "# Agent Tracker\n```yaml\nmode: local\n```\n"
	mustWrite(t, filepath.Join(tmp, "docs", "agents", "config.md"), agentConfig)
	mustWrite(t, filepath.Join(tmp, ".scratch", "draft.md"), "scratch notes")
	mustWrite(t, filepath.Join(tmp, ".git", "config"), "git config")
	mustWrite(t, filepath.Join(tmp, ".env"), "LOCAL=1")
	mustWrite(t, filepath.Join(tmp, "AGENTS.md"), "root nav")
	mustWrite(t, filepath.Join(tmp, "skills", "AGENTS.md"), "nested nav")

	// Tracked LLM2 framework files
	mustWrite(t, filepath.Join(tmp, "SKILL.md"), "---\nname: llm-hub\n---\n")
	mustWrite(t, filepath.Join(tmp, "skills.json"), `{"always_on":[],"tasks":{}}`)
	mustWrite(t, filepath.Join(tmp, "install.sh"), "#!/usr/bin/env bash\n")
	mustWrite(t, filepath.Join(tmp, "uninstall.sh"), "#!/usr/bin/env bash\n")
	skillBase := filepath.Join(tmp, "skills", "demo", "sample", "primary")
	mustWrite(t, filepath.Join(skillBase, "SKILL.md"), "---\nname: demo\n---\n")
	mustWrite(t, filepath.Join(skillBase, "scripts", "go.mod"), "module example.com/demo\n\ngo 1.23.2\n")
	mustWrite(t, filepath.Join(skillBase, "scripts", "foo", "foo.go"), "package foo\n// DoWork executes a task.\nfunc DoWork() {}\n")
	mustWrite(t, filepath.Join(skillBase, "scripts", "foo", "impl", "foo_impl.go"), "package impl\n// InternalRun executes internal work.\nfunc InternalRun() {}\n")
	mustWrite(t, filepath.Join(skillBase, "scripts", "foo", "impl", "helper.go"), "package impl\n// HelperFn assists internal work.\nfunc HelperFn() {}\n")
	mustWrite(t, filepath.Join(skillBase, "scripts", "foo", "impl", "foo_impl_test.go"), "package impl\n")
	mustWrite(t, filepath.Join(skillBase, "scripts", "cmd", "foo", "main.go"), "package main\n// MainExport is ignored for API tables.\nfunc MainExport() {}\nfunc main() {}\n")
	mustWrite(t, filepath.Join(skillBase, "scripts", "web", "impl", "index.html"), "<!doctype html><html></html>")
	mustWrite(t, filepath.Join(skillBase, "notes.txt"), "supporting notes")
	mustWrite(t, filepath.Join(skillBase, "custom.txt"), "custom resource")

	customJSON := `{"skills/demo/sample/primary/custom.txt": "Custom summary for testing."}`
	var out bytes.Buffer
	rep, err := Sync(strings.NewReader(customJSON), &out, Config{RootDir: tmp})
	if err != nil || !rep.Valid {
		t.Fatalf("expected valid sync, got rep=%+v err=%v", rep, err)
	}
	if len(rep.SyncedDocs) != 14 {
		t.Fatalf("expected 14 synced docs, got %d: %v", len(rep.SyncedDocs), rep.SyncedDocs)
	}

	assertDocContains(t, filepath.Join(tmp, "docs", "SKILL.md"), "root framework hub", "[View Source File](../SKILL.md)")
	assertDocContains(t, filepath.Join(tmp, "docs", "skills.json.md"), "manifest", "[View Source File](../skills.json)")
	assertDocContains(t, filepath.Join(tmp, "docs", "install.sh.md"), "install.sh shell script", "[View Source File](../install.sh)")
	assertDocContains(t, filepath.Join(tmp, "docs", "uninstall.sh.md"), "uninstall.sh shell script", "[View Source File](../uninstall.sh)")
	assertDocContains(t, filepath.Join(tmp, "docs", "skills", "demo", "sample", "primary", "SKILL.md"), "skills/demo/sample/primary", "[View Source File](../../../../../skills/demo/sample/primary/SKILL.md)")
	assertDocContains(t, filepath.Join(tmp, "docs", "skills", "demo", "sample", "primary", "scripts", "go.mod.md"), "Go module path")
	assertDocContains(t, filepath.Join(tmp, "docs", "skills", "demo", "sample", "primary", "scripts", "foo", "foo.go.md"), "public API", "| API Call | Description |", "| DoWork | DoWork executes a task. |")
	implDoc := filepath.Join(tmp, "docs", "skills", "demo", "sample", "primary", "scripts", "foo", "impl", "foo_impl.go.md")
	helperDoc := filepath.Join(tmp, "docs", "skills", "demo", "sample", "primary", "scripts", "foo", "impl", "helper.go.md")
	testDoc := filepath.Join(tmp, "docs", "skills", "demo", "sample", "primary", "scripts", "foo", "impl", "foo_impl_test.go.md")
	mainDoc := filepath.Join(tmp, "docs", "skills", "demo", "sample", "primary", "scripts", "cmd", "foo", "main.go.md")
	assertDocContains(t, implDoc, "internal implementation", "foo package")
	assertDocContains(t, helperDoc, "internal implementation", "foo package")
	assertDocContains(t, testDoc, "unit tests", "foo package")
	assertDocContains(t, mainDoc, "command-line entrypoint", "foo")
	for _, noTableDoc := range []string{implDoc, helperDoc, testDoc, mainDoc} {
		assertDocExcludes(t, noTableDoc, "| API Call | Description |", "## API Overview")
	}
	assertDocContains(t, filepath.Join(tmp, "docs", "skills", "demo", "sample", "primary", "scripts", "web", "impl", "index.html.md"), "HTML")
	assertDocContains(t, filepath.Join(tmp, "docs", "skills", "demo", "sample", "primary", "notes.txt.md"), "supporting")
	assertDocContains(t, filepath.Join(tmp, "docs", "skills", "demo", "sample", "primary", "custom.txt.md"), "Custom summary for testing.")

	// Verify docs/agents/config.md was untouched
	gotAgentConfig, err := os.ReadFile(filepath.Join(tmp, "docs", "agents", "config.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(gotAgentConfig) != agentConfig {
		t.Fatalf("docs/agents/config.md was modified: got %q", string(gotAgentConfig))
	}

	// Verify ignored paths were not mirrored
	for _, skipped := range []string{".scratch", ".git", ".env.md", "AGENTS.md"} {
		if _, err := os.Stat(filepath.Join(tmp, "docs", skipped)); !os.IsNotExist(err) {
			t.Fatalf("expected %s to be skipped, but found under docs/", skipped)
		}
	}

	if DocRelPath("SKILL.md") != "SKILL.md" || DocRelPath("skills.json") != "skills.json.md" {
		t.Fatalf("unexpected DocRelPath mapping")
	}
}

func TestSyncRootDirAndCheckMode(t *testing.T) {
	tmp := t.TempDir()
	agentDoc := "# Agent Config\n```json\n{}\n```\n"
	mustWrite(t, filepath.Join(tmp, "docs", "agents", "tracker.md"), agentDoc)
	mustWrite(t, filepath.Join(tmp, "SKILL.md"), "---\nname: hub\n---\n")
	mustWrite(t, filepath.Join(tmp, "skills.json"), `{}`)

	var cfgFromJSON Config
	if err := json.Unmarshal([]byte(`{"root_dir":"`+filepath.ToSlash(tmp)+`","check_only":false}`), &cfgFromJSON); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	rep, err := Sync(nil, &out, cfgFromJSON)
	if err != nil || !rep.Valid {
		t.Fatalf("expected valid sync via RootDir, got rep=%+v err=%v", rep, err)
	}

	// CheckOnly right after sync must pass even though docs/agents/tracker.md has fenced code blocks.
	out.Reset()
	repCheckOK, err := Sync(strings.NewReader("   "), &out, Config{RootDir: tmp, CheckOnly: true})
	if err != nil || !repCheckOK.Valid {
		t.Fatalf("expected CheckOnly to pass while ignoring docs/agents/, got rep=%+v err=%v", repCheckOK, err)
	}

	// Introduce all 4 violation types and re-check.
	badDoc := "# Broken\n```go\nfmt.Println()\n```\n| Bad | Table |\n"
	if err := os.WriteFile(filepath.Join(tmp, "docs", "SKILL.md"), []byte(badDoc), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(tmp, "docs", "skills.json.md")); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	repBad, err := Sync(nil, &out, Config{RootDir: tmp, CheckOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if repBad.Valid || len(repBad.Violations) != 4 {
		t.Fatalf("expected 4 violations in CheckOnly mode, got %+v", repBad)
	}
}

func TestSyncErrorsAndUnreadableGoFile(t *testing.T) {
	tmp := t.TempDir()
	var out bytes.Buffer

	if _, err := Sync(nil, &out, Config{}); err == nil {
		t.Fatalf("expected error when RootDir is empty")
	}
	if _, err := Sync(failReader{}, &out, Config{RootDir: tmp}); err == nil {
		t.Fatalf("expected reader error")
	}
	if _, err := Sync(strings.NewReader("{bad-json"), &out, Config{RootDir: tmp}); err == nil {
		t.Fatalf("expected JSON parse error")
	}
	if _, err := Sync(nil, &out, Config{RootDir: filepath.Join(tmp, "missing")}); err == nil {
		t.Fatalf("expected walk error on missing root")
	}

	// Unreadable Go file gracefully omits API table rather than failing Sync.
	unreadableGo := filepath.Join(tmp, "pkg", "unreadable.go")
	mustWrite(t, unreadableGo, "package pkg\n// Run does work.\nfunc Run() {}\n")
	if err := os.Chmod(unreadableGo, 0000); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chmod(unreadableGo, 0644) }()
	rep, err := Sync(nil, &out, Config{RootDir: tmp})
	if err != nil || !rep.Valid {
		t.Fatalf("expected graceful sync with unreadable Go file, got rep=%+v err=%v", rep, err)
	}
	unreadableDoc, err := os.ReadFile(filepath.Join(tmp, "docs", "pkg", "unreadable.go.md"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(unreadableDoc), "## API Overview") {
		t.Fatalf("expected no API Overview for unreadable Go file, got:\n%s", string(unreadableDoc))
	}

	// Regular file at <root>/docs blocks directory creation.
	blocked := t.TempDir()
	mustWrite(t, filepath.Join(blocked, "SKILL.md"), "ok")
	mustWrite(t, filepath.Join(blocked, "docs"), "blocker file")
	if _, err := Sync(nil, &out, Config{RootDir: blocked}); err == nil {
		t.Fatalf("expected error when docs path is a regular file")
	}
}

func assertDocContains(t *testing.T, path string, substrings ...string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read %s: %v", path, err)
	}
	text := string(data)
	if strings.Contains(text, "```") {
		t.Fatalf("mirrored doc %s must not contain inline code blocks:\n%s", path, text)
	}
	for _, sub := range substrings {
		if !strings.Contains(text, sub) {
			t.Errorf("expected %s to contain %q, got:\n%s", path, sub, text)
		}
	}
}

func assertDocExcludes(t *testing.T, path string, forbidden ...string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read %s: %v", path, err)
	}
	text := string(data)
	for _, sub := range forbidden {
		if strings.Contains(text, sub) {
			t.Errorf("expected %s NOT to contain %q, got:\n%s", path, sub, text)
		}
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}
