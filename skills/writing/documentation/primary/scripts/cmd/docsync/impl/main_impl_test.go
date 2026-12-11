package impl

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRunDocSyncFlagsAndModes(t *testing.T) {
	tmp := t.TempDir()
	var out, errOut bytes.Buffer

	if code := Run(nil, &out, &errOut, []string{"-bad-flag"}); code != 2 {
		t.Fatalf("expected exit 2 on bad flag, got %d", code)
	}
	if code := Run(nil, &out, &errOut, []string{"-root", filepath.Join(tmp, "missing")}); code != 1 {
		t.Fatalf("expected exit 1 on missing root, got %d", code)
	}

	writeFixture(t, filepath.Join(tmp, "SKILL.md"), "---\nname: hub\n---\n")
	writeFixture(t, filepath.Join(tmp, "docs", "agents", "config.md"), "# Agent\n```\nkeep\n```\n")

	if code := Run(nil, &out, &errOut, []string{"-root", tmp, "-check"}); code != 1 {
		t.Fatalf("expected exit 1 on missing doc in check mode, got %d", code)
	}
	if code := Run(nil, &out, &errOut, []string{"-root", tmp}); code != 0 {
		t.Fatalf("expected exit 0 on sync via -root, got %d (stderr=%s)", code, errOut.String())
	}
	if code := Run(nil, &out, &errOut, []string{"-root", tmp, "-check"}); code != 0 {
		t.Fatalf("expected exit 0 on check after sync, got %d (stderr=%s)", code, errOut.String())
	}
}

func TestRunDocSyncRejectsLegacyFlagAndUsesDefaultRoot(t *testing.T) {
	var out, errOut bytes.Buffer

	// Legacy -skills-root flag is not supported and returns exit 2.
	if code := Run(nil, &out, &errOut, []string{"-skills-root", t.TempDir()}); code != 2 {
		t.Fatalf("expected exit 2 on unsupported -skills-root flag, got %d", code)
	}

	// Default root (".") when -root is not supplied.
	cwdRoot := t.TempDir()
	writeFixture(t, filepath.Join(cwdRoot, "skills.json"), `{}`)
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(cwdRoot); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origWD) }()

	if code := Run(nil, &out, &errOut, nil); code != 0 {
		t.Fatalf("expected exit 0 with default current directory root, got %d (stderr=%s)", code, errOut.String())
	}
	if _, err := os.Stat(filepath.Join(cwdRoot, "docs", "skills.json.md")); err != nil {
		t.Fatalf("expected mirrored doc in default root: %v", err)
	}
}

func writeFixture(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}
