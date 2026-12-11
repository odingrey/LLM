package impl

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupCLIFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"skills.json":                       `{"always_on":[],"tasks":{"coding/planning: Plan":"skills/coding/planning/primary/SKILL.md"}}`,
		"skills/style/SKILL.md":             "---\nname: style\nactivation: always-on\ndescription: Style.\n---\n",
		"skills/coding/planning/primary/SKILL.md": "---\nname: designbot\nactivation: on-demand\ncategory: coding\nsubcategory: planning\ndescription: Plan.\n---\n",
		"skills/coding/planning/alt/SKILL.md":     "---\nname: alt-plan\nactivation: on-demand\ncategory: coding\nsubcategory: planning\ndescription: Alt.\n---\n",
	}
	for rel, body := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestRunSkillmgrCLIWorkflows(t *testing.T) {
	root := setupCLIFixture(t)
	var out, errOut bytes.Buffer

	if code := Run(nil, &out, &errOut, []string{"-root", root, "-action", "list"}); code != 0 {
		t.Fatalf("expected exit 0, got %d stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), `"active_variant": "primary"`) || !strings.Contains(out.String(), `"skills/style/SKILL.md"`) {
		t.Fatalf("expected primary active and flattened always-on path in output:\n%s", out.String())
	}

	out.Reset()
	errOut.Reset()
	if code := Run(nil, &out, &errOut, []string{"-root", root, "-action", "toggle", "-scope", "always-on", "-name", "style", "-enabled=true"}); code != 0 {
		t.Fatalf("always-on toggle failed: %d stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), `"enabled": true`) {
		t.Fatalf("expected style enabled:\n%s", out.String())
	}

	out.Reset()
	errOut.Reset()
	if code := Run(nil, &out, &errOut, []string{"-root", root, "-action", "toggle", "-scope", "on-demand", "-category", "coding", "-subcategory", "planning", "-variant", "alt", "-enabled=true"}); code != 0 {
		t.Fatalf("toggle failed: %d stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), `"active_variant": "alt"`) {
		t.Fatalf("expected alt active:\n%s", out.String())
	}

	out.Reset()
	errOut.Reset()
	if code := Run(nil, &out, &errOut, []string{"-unknown-flag"}); code != 2 {
		t.Fatalf("expected exit 2 on flag error, got %d", code)
	}

	out.Reset()
	errOut.Reset()
	if code := Run(nil, &out, &errOut, []string{"-root", root, "-action", "bogus"}); code != 1 {
		t.Fatalf("expected exit 1 on action error, got %d", code)
	}
}
