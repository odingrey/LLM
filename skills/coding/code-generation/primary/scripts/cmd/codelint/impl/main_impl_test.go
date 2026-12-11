package impl

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunBasicExitCodes(t *testing.T) {
	tmp := t.TempDir()
	var out, errOut bytes.Buffer

	if code := Run(nil, &out, &errOut, []string{"-bad-flag"}); code != 2 {
		t.Fatalf("expected exit 2 on bad flag, got %d", code)
	}
	if errOut.Len() == 0 {
		t.Fatalf("expected flag error on stderr")
	}

	errOut.Reset()
	if code := Run(nil, &out, &errOut, []string{"-scripts", filepath.Join(tmp, "missing")}); code != 1 {
		t.Fatalf("expected exit 1 on missing dir, got %d", code)
	}
	if errOut.Len() == 0 {
		t.Fatalf("expected error message on stderr for missing dir")
	}

	out.Reset()
	if code := Run(nil, &out, &errOut, []string{"-scripts", tmp}); code != 0 {
		t.Fatalf("expected exit 0 on valid dir, got %d", code)
	}
	var payload map[string]any
	if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
		t.Fatalf("expected valid JSON stdout, got %q: %v", out.String(), err)
	}
	if valid, ok := payload["valid"].(bool); !ok || !valid {
		t.Fatalf("expected valid=true in JSON report, got %v", payload)
	}
}

func TestRunRootFlagsAndViolations(t *testing.T) {
	root := t.TempDir()
	scriptsDir := filepath.Join(root, "skills", "coding", "sample", "primary", "scripts")
	mainFile := filepath.Join(scriptsDir, "cmd", "app", "main.go")
	if err := os.MkdirAll(filepath.Dir(mainFile), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mainFile, []byte("// Package main app.\npackage main\nfunc main() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}

	var out, errOut bytes.Buffer
	// Missing mirrored doc under -root returns exit 1.
	if code := Run(nil, &out, &errOut, []string{"-scripts", scriptsDir, "-root", root, "-max-lines", "20"}); code != 1 {
		t.Fatalf("expected exit 1 on missing doc via -root, got %d (out=%s err=%s)", code, out.String(), errOut.String())
	}
	if !strings.Contains(out.String(), "missing mirrored human doc") {
		t.Fatalf("expected mirrored doc violation in stdout, got %s", out.String())
	}

	// Legacy -skills-root flag is not supported and returns exit 2.
	out.Reset()
	errOut.Reset()
	if code := Run(nil, &out, &errOut, []string{"-scripts", scriptsDir, "-skills-root", root}); code != 2 {
		t.Fatalf("expected exit 2 on unsupported -skills-root flag, got %d", code)
	}

	// Adding the mirrored doc makes -root pass with exit 0.
	docFile := filepath.Join(root, "docs", "skills", "coding", "sample", "primary", "scripts", "cmd", "app", "main.go.md")
	if err := os.MkdirAll(filepath.Dir(docFile), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(docFile, []byte("# Doc\n"), 0644); err != nil {
		t.Fatal(err)
	}

	out.Reset()
	if code := Run(nil, &out, &errOut, []string{"-scripts", scriptsDir, "-root", root}); code != 0 {
		t.Fatalf("expected exit 0 with mirrored doc via -root, got %d (%s)", code, out.String())
	}
}
