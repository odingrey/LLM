package impl

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.com/llm/skill-creator/scripts/agentstree"
)

func TestRunAuditValidInvalidAndErrors(t *testing.T) {
	tmp := t.TempDir()
	skillDir := filepath.Join(tmp, "skills", "meta", "skill-writing", "primary")
	if err := os.MkdirAll(filepath.Join(skillDir, "scripts"), 0755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(tmp, "SKILL.md"), []byte("---\nname: llm-hub\nactivation: always-on\ndescription: Root hub.\n---\nRead skills.json.\n"), 0644)
	_ = os.WriteFile(filepath.Join(tmp, "skills.json"), []byte(`{"always_on": [], "tasks": {"meta/skill-writing: Create skills": "skills/meta/skill-writing/primary/SKILL.md"}}`+"\n"), 0644)
	_ = os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("---\nname: skill-creator\nactivation: on-demand\ncategory: meta\nsubcategory: skill-writing\ndescription: Creates skills.\n---\n"), 0644)
	_ = os.WriteFile(filepath.Join(skillDir, "scripts", "go.mod"), []byte("module example.com/llm/skill-creator/scripts\n\ngo 1.23.2\n"), 0644)

	var syncOut bytes.Buffer
	if _, err := agentstree.Sync(nil, &syncOut, agentstree.Config{RootDir: tmp}); err != nil {
		t.Fatal(err)
	}

	var out, errOut bytes.Buffer
	if code := Run(nil, &out, &errOut, []string{"-root", tmp, "-skills", "skill-creator, "}); code != 0 {
		t.Fatalf("expected exit 0 on valid tree, got %d (out=%s err=%s)", code, out.String(), errOut.String())
	}

	out.Reset()
	errOut.Reset()
	if code := Run(nil, &out, &errOut, []string{"-root", tmp, "-skills", "nonexistent-skill"}); code != 1 {
		t.Fatalf("expected exit 1 on violation report, got %d", code)
	}
	if !strings.Contains(out.String(), "required skill nonexistent-skill not found") {
		t.Fatalf("expected violation JSON on stdout, got %s", out.String())
	}

	out.Reset()
	errOut.Reset()
	if code := Run(nil, &out, &errOut, []string{"-bad-flag"}); code != 2 {
		t.Fatalf("expected exit 2 on invalid flag, got %d", code)
	}

	out.Reset()
	errOut.Reset()
	if code := Run(nil, &out, &errOut, []string{"-root", filepath.Join(tmp, "missing")}); code != 1 {
		t.Fatalf("expected exit 1 on missing root, got %d", code)
	}
	if errOut.Len() == 0 {
		t.Fatalf("expected diagnostic error on stderr")
	}
}
