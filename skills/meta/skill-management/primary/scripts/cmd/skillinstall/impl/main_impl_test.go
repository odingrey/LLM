package impl

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunSkillinstallCLI(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "SKILL.md"), []byte("---\nname: llm-hub\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()

	var out, errOut bytes.Buffer
	code := Run(nil, &out, &errOut, []string{"-root", root, "-home", home, "-target", "claude"})
	if code != 0 {
		t.Fatalf("expected exit 0, got %d stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), `"status": "installed"`) {
		t.Fatalf("expected installed status, got:\n%s", out.String())
	}

	out.Reset()
	errOut.Reset()
	code = Run(nil, &out, &errOut, []string{"-root", root, "-home", home, "-target", "claude", "-uninstall"})
	if code != 0 || !strings.Contains(out.String(), `"status": "removed"`) {
		t.Fatalf("expected uninstall exit 0, got %d out=%s stderr=%s", code, out.String(), errOut.String())
	}

	out.Reset()
	errOut.Reset()
	if code := Run(nil, &out, &errOut, []string{"-unknown-flag"}); code != 2 {
		t.Fatalf("expected exit 2 on invalid flag, got %d", code)
	}

	out.Reset()
	errOut.Reset()
	if code := Run(nil, &out, &errOut, []string{"-root", root, "-home", home, "-target", "invalid"}); code != 1 {
		t.Fatalf("expected exit 1 on install error, got %d", code)
	}
}

func findFrameworkRoot(t *testing.T, marker string) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, marker)); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("could not locate %s above working directory", marker)
		}
		dir = parent
	}
}

func envWithHome(home string) []string {
	raw := os.Environ()
	env := make([]string, 0, len(raw)+1)
	for _, entry := range raw {
		if !strings.HasPrefix(entry, "HOME=") {
			env = append(env, entry)
		}
	}
	return append(env, "HOME="+home)
}

func seedFakeHome(t *testing.T, fakeHome string, userFiles map[string]string) {
	t.Helper()
	for rel, content := range userFiles {
		full := filepath.Join(fakeHome, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func assertUserFilesIntact(t *testing.T, fakeHome string, userFiles map[string]string) {
	t.Helper()
	for rel, want := range userFiles {
		got, err := os.ReadFile(filepath.Join(fakeHome, filepath.FromSlash(rel)))
		if err != nil || string(got) != want {
			t.Fatalf("existing user file %s was altered: got %q err=%v", rel, string(got), err)
		}
	}
}

func TestInstallAndUninstallShellWrappersEndToEnd(t *testing.T) {
	repoRoot := findFrameworkRoot(t, "skills.json")
	installScript := filepath.Join(repoRoot, "install.sh")
	uninstallScript := filepath.Join(repoRoot, "uninstall.sh")
	fakeHome := t.TempDir()

	// Seed existing agent directories and personal user files that must never be altered.
	userFiles := map[string]string{
		".gemini/config/GEMINI.md":               "# Personal Antigravity rules\n",
		".gemini/config/rules/personal-rule.md":  "# Personal Antigravity drop-in\n",
		".claude/CLAUDE.md":                      "# Personal Claude rules\n",
		".claude/rules/personal-claude.md":       "# Personal Claude drop-in\n",
		".cursor/rules/personal.mdc":             "# Personal Cursor rule\n",
	}
	seedFakeHome(t, fakeHome, userFiles)

	env := envWithHome(fakeHome)
	installCmd := exec.Command("bash", installScript, "-target", "auto")
	installCmd.Env = env
	if out, err := installCmd.CombinedOutput(); err != nil {
		t.Fatalf("install.sh failed: %v\n%s", err, string(out))
	}

	expectedHub := filepath.Join(repoRoot, "SKILL.md")
	bridgeFiles := []string{
		".gemini/config/rules/llm-bridge.md",
		".claude/rules/llm-bridge.md",
		".cursor/rules/llm-bridge.mdc",
	}
	for _, rel := range bridgeFiles {
		data, err := os.ReadFile(filepath.Join(fakeHome, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("expected drop-in rule %s to exist: %v", rel, err)
		}
		if !strings.Contains(string(data), expectedHub) {
			t.Fatalf("drop-in rule %s missing hub path %s:\n%s", rel, expectedHub, string(data))
		}
	}
	assertUserFilesIntact(t, fakeHome, userFiles)

	// Execute dedicated root uninstall.sh and verify only drop-ins are removed.
	uninstallCmd := exec.Command("bash", uninstallScript, "-target", "auto")
	uninstallCmd.Env = env
	out, err := uninstallCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("uninstall.sh failed: %v\n%s", err, string(out))
	}
	if !strings.Contains(string(out), `"status": "removed"`) {
		t.Fatalf("expected removed status from uninstall.sh, got:\n%s", string(out))
	}
	for _, rel := range bridgeFiles {
		if _, err := os.Stat(filepath.Join(fakeHome, filepath.FromSlash(rel))); !os.IsNotExist(err) {
			t.Fatalf("expected drop-in rule %s to be removed by uninstall.sh", rel)
		}
	}
	assertUserFilesIntact(t, fakeHome, userFiles)

	// Idempotent second run of uninstall.sh succeeds and leaves user files untouched.
	repeatCmd := exec.Command("bash", uninstallScript, "-target", "auto")
	repeatCmd.Env = env
	repeatOut, err := repeatCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("second uninstall.sh run failed: %v\n%s", err, string(repeatOut))
	}
	if !strings.Contains(string(repeatOut), `"status": "already-absent"`) {
		t.Fatalf("expected already-absent on second uninstall.sh run, got:\n%s", string(repeatOut))
	}
	assertUserFilesIntact(t, fakeHome, userFiles)
}
