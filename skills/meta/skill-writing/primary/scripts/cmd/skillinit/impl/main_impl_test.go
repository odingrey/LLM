package impl

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunOnDemandAlwaysOnAndErrors(t *testing.T) {
	tmp := t.TempDir()
	manifestPath := filepath.Join(tmp, "skills.json")
	if err := os.WriteFile(manifestPath, []byte(`{"always_on": [], "tasks": {}}`+"\n"), 0644); err != nil {
		t.Fatal(err)
	}

	var out, errOut bytes.Buffer
	code := Run(nil, &out, &errOut, []string{
		"-root", tmp,
		"-name", "perf-audit",
		"-activation", "on-demand",
		"-category", "coding",
		"-subcategory", "performance",
		"-variant", "primary",
		"-desc", "Profiles CPU and memory hotspots.",
		"-task", "Profiling Go performance bottlenecks",
	})
	if code != 0 {
		t.Fatalf("expected exit 0 for on-demand primary, got %d (stderr=%s)", code, errOut.String())
	}
	if _, err := os.Stat(filepath.Join(tmp, "skills", "coding", "performance", "primary", "scripts", "go.mod")); err != nil {
		t.Fatalf("expected scripts/go.mod by default: %v", err)
	}

	out.Reset()
	errOut.Reset()
	code = Run(nil, &out, &errOut, []string{
		"-root", tmp,
		"-name", "concise-voice",
		"-activation", "always-on",
		"-desc", "Keeps prose concise across every turn.",
		"-with-scripts=false",
	})
	if code != 0 {
		t.Fatalf("expected exit 0 for always-on without scripts, got %d (stderr=%s)", code, errOut.String())
	}
	if _, err := os.Stat(filepath.Join(tmp, "skills", "concise-voice", "SKILL.md")); err != nil {
		t.Fatalf("expected always-on SKILL.md at flattened skills/<name>/SKILL.md: %v", err)
	}
	if _, err := os.Stat(filepath.Join(tmp, "skills", "concise-voice", "scripts")); !os.IsNotExist(err) {
		t.Fatalf("expected no scripts/ when -with-scripts=false")
	}

	out.Reset()
	errOut.Reset()
	if code := Run(nil, &out, &errOut, []string{"-bad-flag"}); code != 2 {
		t.Fatalf("expected exit 2 on invalid flag, got %d", code)
	}

	out.Reset()
	errOut.Reset()
	if code := Run(nil, &out, &errOut, []string{"-root", tmp}); code != 1 {
		t.Fatalf("expected exit 1 on validation failure, got %d", code)
	}
	if !strings.Contains(errOut.String(), "required") {
		t.Fatalf("expected validation message on stderr, got %q", errOut.String())
	}
}
