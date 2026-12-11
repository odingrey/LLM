package impl

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupInstallFixture(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "SKILL.md"), []byte("---\nname: llm-hub\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	// Pre-populate Antigravity and Claude dirs plus existing user files that must never be touched.
	for rel, content := range map[string]string{
		".gemini/config/rules/my-personal-rule.md": "keep-gemini",
		".claude/CLAUDE.md":                        "keep-claude",
	} {
		full := filepath.Join(home, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return root, home
}

func TestInstallAutoDetectsAndLeavesUserFilesUntouched(t *testing.T) {
	root, home := setupInstallFixture(t)
	var out bytes.Buffer
	rep, err := Install(nil, &out, Config{RootDir: root, HomeDir: home, Target: "auto"})
	if err != nil {
		t.Fatalf("Install auto failed: %v", err)
	}
	if len(rep.Results) != 2 {
		t.Fatalf("expected 2 auto-detected targets (antigravity, claude), got %+v", rep.Results)
	}
	antiRule := filepath.Join(home, ".gemini/config/rules/llm-bridge.md")
	claudeRule := filepath.Join(home, ".claude/rules/llm-bridge.md")
	cursorRule := filepath.Join(home, ".cursor/rules/llm-bridge.mdc")

	for _, p := range []string{antiRule, claudeRule} {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("expected drop-in rule at %s: %v", p, err)
		}
		text := string(data)
		if !strings.Contains(text, filepath.Join(root, "SKILL.md")) || !strings.Contains(text, "always_on") || !strings.Contains(text, "tasks") {
			t.Fatalf("unexpected drop-in rule content at %s:\n%s", p, text)
		}
	}
	if _, err := os.Stat(cursorRule); !os.IsNotExist(err) {
		t.Fatalf("cursor rule should not be created when .cursor does not exist in auto mode")
	}

	// Verify existing user files were never modified.
	if b, _ := os.ReadFile(filepath.Join(home, ".gemini/config/rules/my-personal-rule.md")); string(b) != "keep-gemini" {
		t.Fatalf("personal gemini rule was modified: %q", string(b))
	}
	if b, _ := os.ReadFile(filepath.Join(home, ".claude/CLAUDE.md")); string(b) != "keep-claude" {
		t.Fatalf("personal CLAUDE.md was modified: %q", string(b))
	}
}

func TestInstallAllAndCursorFrontmatter(t *testing.T) {
	root, home := setupInstallFixture(t)
	var out bytes.Buffer
	rep, err := Install(nil, &out, Config{RootDir: root, HomeDir: home, Target: "all"})
	if err != nil {
		t.Fatalf("Install all failed: %v", err)
	}
	if len(rep.Results) != 3 {
		t.Fatalf("expected 3 targets for all, got %+v", rep.Results)
	}
	cursorData, err := os.ReadFile(filepath.Join(home, ".cursor/rules/llm-bridge.mdc"))
	if err != nil {
		t.Fatalf("missing cursor rule: %v", err)
	}
	text := string(cursorData)
	if !strings.HasPrefix(text, "---\ndescription:") || !strings.Contains(text, "alwaysApply: true") || !strings.Contains(text, filepath.Join(root, "SKILL.md")) {
		t.Fatalf("unexpected cursor .mdc content:\n%s", text)
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }

func TestUninstallRemovesOnlyOwnedRulesAndIsIdempotent(t *testing.T) {
	root, home := setupInstallFixture(t)
	var out bytes.Buffer
	if _, err := Install(nil, &out, Config{RootDir: root, HomeDir: home, Target: "all"}); err != nil {
		t.Fatalf("install failed: %v", err)
	}

	// Uninstall single flavor (cursor) via stdin JSON override.
	out.Reset()
	in := strings.NewReader(`{"root_dir":"` + filepath.ToSlash(root) + `","home_dir":"` + filepath.ToSlash(home) + `","target":"cursor","uninstall":true}`)
	rep, err := Install(in, &out, Config{})
	if err != nil {
		t.Fatalf("uninstall cursor failed: %v", err)
	}
	if len(rep.Results) != 1 || rep.Results[0].Status != "removed" {
		t.Fatalf("expected cursor removed, got %+v", rep.Results)
	}
	if _, err := os.Stat(filepath.Join(home, ".cursor/rules/llm-bridge.mdc")); !os.IsNotExist(err) {
		t.Fatalf("expected cursor rule removed")
	}

	// Idempotent second uninstall reports already-absent.
	out.Reset()
	rep2, err := Install(nil, &out, Config{RootDir: root, HomeDir: home, Target: "cursor", Uninstall: true})
	if err != nil || len(rep2.Results) != 1 || rep2.Results[0].Status != "already-absent" {
		t.Fatalf("expected already-absent on second uninstall, rep=%+v err=%v", rep2, err)
	}

	// Uninstall remaining via auto; personal user files remain untouched.
	out.Reset()
	rep3, err := Install(nil, &out, Config{RootDir: root, HomeDir: home, Target: "auto", Uninstall: true})
	if err != nil || len(rep3.Results) != 3 {
		t.Fatalf("expected auto uninstall across detected dirs, rep=%+v err=%v", rep3, err)
	}
	if b, _ := os.ReadFile(filepath.Join(home, ".gemini/config/rules/my-personal-rule.md")); string(b) != "keep-gemini" {
		t.Fatalf("personal gemini rule lost: %q", string(b))
	}
	if b, _ := os.ReadFile(filepath.Join(home, ".claude/CLAUDE.md")); string(b) != "keep-claude" {
		t.Fatalf("personal CLAUDE.md lost: %q", string(b))
	}
}

func TestInstallEdgeCasesAndErrors(t *testing.T) {
	root, home := setupInstallFixture(t)
	var out bytes.Buffer

	// Defaults: empty Target, empty RootDir (via cwd), empty HomeDir (via $HOME), whitespace stdin.
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWD) })
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	if _, err := Install(strings.NewReader("   "), &out, Config{}); err != nil {
		t.Fatalf("expected defaults to succeed, got: %v", err)
	}

	// Unset HOME triggers os.UserHomeDir error.
	t.Setenv("HOME", "")
	if _, err := Install(nil, &out, Config{RootDir: root}); err == nil {
		t.Fatalf("expected error when HOME is unset and HomeDir empty")
	}
	t.Setenv("HOME", home)

	// Missing SKILL.md under rootDir.
	if _, err := Install(nil, &out, Config{RootDir: t.TempDir(), HomeDir: home, Target: "all"}); err == nil {
		t.Fatalf("expected error when SKILL.md missing")
	}
	// Unsupported target.
	if _, err := Install(nil, &out, Config{RootDir: root, HomeDir: home, Target: "bogus"}); err == nil {
		t.Fatalf("expected error for unsupported target")
	}
	// Reader error and invalid JSON.
	if _, err := Install(errReader{}, &out, Config{RootDir: root, HomeDir: home}); err == nil {
		t.Fatalf("expected reader error")
	}
	if _, err := Install(strings.NewReader("{bad"), &out, Config{RootDir: root, HomeDir: home}); err == nil {
		t.Fatalf("expected JSON error")
	}

	// MkdirAll failure (regular file blocking rules dir).
	badHome := t.TempDir()
	if err := os.MkdirAll(filepath.Join(badHome, ".cursor"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badHome, ".cursor", "rules"), []byte("file"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(nil, &out, Config{RootDir: root, HomeDir: badHome, Target: "cursor"}); err == nil {
		t.Fatalf("expected MkdirAll failure when rules path is a file")
	}

	// WriteFile failure + Uninstall os.Remove failure (non-empty directory at bridge path).
	dirConflictHome := t.TempDir()
	nested := filepath.Join(dirConflictHome, ".claude", "rules", "llm-bridge.md", "child")
	if err := os.MkdirAll(nested, 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(nil, &out, Config{RootDir: root, HomeDir: dirConflictHome, Target: "claude"}); err == nil {
		t.Fatalf("expected WriteFile failure when target path is a directory")
	}
	if _, err := Install(nil, &out, Config{RootDir: root, HomeDir: dirConflictHome, Target: "claude", Uninstall: true}); err == nil {
		t.Fatalf("expected Remove failure on non-empty directory")
	}
}
