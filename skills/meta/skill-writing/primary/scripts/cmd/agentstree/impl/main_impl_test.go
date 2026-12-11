package impl

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunSuccessDryRunAndErrors(t *testing.T) {
	tmp := t.TempDir()
	if err := os.MkdirAll(filepath.Join(tmp, "skills", "coding", "planning", "primary"), 0755); err != nil {
		t.Fatal(err)
	}

	var out, errOut bytes.Buffer
	if code := Run(nil, &out, &errOut, []string{"-root", tmp, "-dry-run"}); code != 0 {
		t.Fatalf("expected exit 0 on dry-run, got %d (stderr=%s)", code, errOut.String())
	}
	if _, err := os.Stat(filepath.Join(tmp, "AGENTS.md")); !os.IsNotExist(err) {
		t.Fatalf("expected dry-run not to write AGENTS.md")
	}

	out.Reset()
	errOut.Reset()
	if code := Run(nil, &out, &errOut, []string{"-root", tmp}); code != 0 {
		t.Fatalf("expected exit 0 on sync, got %d (stderr=%s)", code, errOut.String())
	}
	if _, err := os.Stat(filepath.Join(tmp, "AGENTS.md")); err != nil {
		t.Fatalf("expected AGENTS.md to be created: %v", err)
	}

	out.Reset()
	errOut.Reset()
	if code := Run(nil, &out, &errOut, []string{"-unknown-flag"}); code != 2 {
		t.Fatalf("expected exit 2 on invalid flag, got %d", code)
	}

	out.Reset()
	errOut.Reset()
	if code := Run(nil, &out, &errOut, []string{"-root", filepath.Join(tmp, "missing")}); code != 1 {
		t.Fatalf("expected exit 1 on missing root, got %d", code)
	}
	if !strings.Contains(errOut.String(), "missing") {
		t.Fatalf("expected error output mentioning missing root, got %q", errOut.String())
	}
}
