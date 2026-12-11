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

type badReader struct{}

func (badReader) Read([]byte) (int, error) {
	return 0, errors.New("read failed")
}

func TestLintValidTreeWithRootDir(t *testing.T) {
	rootDir := t.TempDir()
	scriptsDir := filepath.Join(rootDir, "skills", "coding", "sample", "primary", "scripts")

	writeFile(t, filepath.Join(scriptsDir, "foo", "foo.go"), "// Package foo api.\npackage foo\nimport \"example.com/sample/scripts/foo/impl\"\nvar X = impl.X\n")
	writeFile(t, filepath.Join(scriptsDir, "foo", "impl", "foo_impl.go"), "// Package impl code.\npackage impl\nvar X = 1\nfunc Small() {}\n")
	writeFile(t, filepath.Join(scriptsDir, "foo", "impl", "foo_impl_test.go"), "package impl\n")
	writeFile(t, filepath.Join(scriptsDir, "cmd", "foo", "main.go"), "// Package main binary foo.\npackage main\nfunc main() {}\n")

	for _, rel := range []string{
		"skills/coding/sample/primary/scripts/foo/foo.go.md",
		"skills/coding/sample/primary/scripts/foo/impl/foo_impl.go.md",
		"skills/coding/sample/primary/scripts/foo/impl/foo_impl_test.go.md",
		"skills/coding/sample/primary/scripts/cmd/foo/main.go.md",
	} {
		writeFile(t, filepath.Join(rootDir, "docs", filepath.FromSlash(rel)), "# Doc\n")
	}

	var out bytes.Buffer
	cfgJSON := `{"scripts_dir":"` + filepath.ToSlash(scriptsDir) + `","root_dir":"` + filepath.ToSlash(rootDir) + `","max_func_lines":10}`
	rep, err := Lint(strings.NewReader(cfgJSON), &out, Config{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !rep.Valid || rep.CheckedFiles != 4 || len(rep.Violations) != 0 {
		t.Fatalf("expected valid report with 4 checked files, got %+v", rep)
	}

	var decoded Report
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatalf("invalid JSON output: %v", err)
	}
	if !decoded.Valid || decoded.CheckedFiles != 4 {
		t.Fatalf("expected JSON report to match, got %+v", decoded)
	}
}

func TestLintMirroredDocs(t *testing.T) {
	rootDir := t.TempDir()
	scriptsDir := filepath.Join(rootDir, "my-skill", "scripts")
	writeFile(t, filepath.Join(scriptsDir, "cmd", "app", "main.go"), "// Package main app.\npackage main\nfunc main() {}\n")

	var out bytes.Buffer
	// Missing mirrored doc under root_dir is reported.
	cfgJSON := `{"scripts_dir":"` + filepath.ToSlash(scriptsDir) + `","root_dir":"` + filepath.ToSlash(rootDir) + `"}`
	rep, err := Lint(strings.NewReader(cfgJSON), &out, Config{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rep.Valid || len(rep.Violations) != 1 || !strings.Contains(rep.Violations[0], "docs/my-skill/scripts/cmd/app/main.go.md") {
		t.Fatalf("expected missing mirrored doc violation, got %+v", rep)
	}

	// Empty root skips mirrored doc checks.
	repSkip, err := Lint(nil, &out, Config{ScriptsDir: scriptsDir})
	if err != nil || !repSkip.Valid {
		t.Fatalf("expected valid report when root is empty, got %+v, err=%v", repSkip, err)
	}

	// File outside rootDir does not produce a doc violation.
	otherRoot := t.TempDir()
	repOutside, err := Lint(nil, &out, Config{ScriptsDir: scriptsDir, RootDir: otherRoot})
	if err != nil || !repOutside.Valid {
		t.Fatalf("expected no doc violation when scripts are outside root, got %+v, err=%v", repOutside, err)
	}

	// Mixed relative scriptsDir and absolute RootDir resolves mirrored docs accurately.
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	relScripts, err := filepath.Rel(cwd, scriptsDir)
	if err != nil {
		t.Fatal(err)
	}
	repMixedMissing, err := Lint(nil, &out, Config{ScriptsDir: relScripts, RootDir: rootDir})
	if err != nil || repMixedMissing.Valid {
		t.Fatalf("expected missing doc violation for mixed rel/abs paths, got %+v, err=%v", repMixedMissing, err)
	}

	// Creating the mirrored doc makes mixed relative/absolute paths valid.
	writeFile(t, filepath.Join(rootDir, "docs", "my-skill", "scripts", "cmd", "app", "main.go.md"), "# Doc\n")
	repValid, err := Lint(nil, &out, Config{ScriptsDir: relScripts, RootDir: rootDir})
	if err != nil || !repValid.Valid {
		t.Fatalf("expected valid mirrored doc check, got %+v, err=%v", repValid, err)
	}
}

func TestLintStructuralAndASTViolations(t *testing.T) {
	scriptsDir := t.TempDir()

	// Valid baseline package with long test function (tests skip package comment & max lines).
	writeFile(t, filepath.Join(scriptsDir, "foo", "foo.go"), "// Package foo api.\npackage foo\nimport \"example.com/sample/scripts/foo/impl\"\nvar X = impl.X\n")
	writeFile(t, filepath.Join(scriptsDir, "foo", "impl", "foo_impl.go"), "// Package impl code.\npackage impl\nvar X = 1\nfunc Small() {}\n")
	longTestBody := strings.Repeat("\t_ = 1\n", 12)
	writeFile(t, filepath.Join(scriptsDir, "foo", "impl", "foo_impl_test.go"), "package impl\nfunc TestLong() {\n"+longTestBody+"}\n")

	// 1. API file without impl/ and without package doc comment.
	writeFile(t, filepath.Join(scriptsDir, "noimpl", "noimpl.go"), "package noimpl\n")
	// 2. Impl file without test partner, importing foreign impl, missing package comment, and exceeding max_func_lines.
	longBody := strings.Repeat("\t_ = 1\n", 12)
	writeFile(t, filepath.Join(scriptsDir, "foo", "impl", "extra_impl.go"),
		"package impl\nimport \"example.com/other/impl\"\nfunc TooLong() {\n"+longBody+"}\n")
	// 3. Invalid Go syntax.
	writeFile(t, filepath.Join(scriptsDir, "broken", "broken.go"), "not valid go")

	var out bytes.Buffer
	rep, err := Lint(nil, &out, Config{ScriptsDir: scriptsDir, MaxFuncLine: 5})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rep.Valid {
		t.Fatalf("expected invalid lint report, got %+v", rep)
	}

	joined := strings.Join(rep.Violations, "\n")
	for _, want := range []string{
		"missing separated impl/ folder",
		"missing colocated unit test extra_impl_test.go",
		"imports foreign impl package example.com/other/impl",
		"missing package doc comment",
		"function TooLong is",
		"failed to parse",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected violation containing %q, got:\n%s", want, joined)
		}
	}
	if strings.Contains(joined, "TestLong") {
		t.Errorf("test functions should not trigger max-line violations, got:\n%s", joined)
	}
}

func TestLintErrors(t *testing.T) {
	tmp := t.TempDir()
	var out bytes.Buffer

	if _, err := Lint(badReader{}, &out, Config{ScriptsDir: tmp}); err == nil {
		t.Fatalf("expected reader error")
	}
	if _, err := Lint(strings.NewReader("{bad"), &out, Config{ScriptsDir: tmp}); err == nil {
		t.Fatalf("expected JSON parse error")
	}
	if _, err := Lint(nil, &out, Config{ScriptsDir: filepath.Join(tmp, "missing")}); err == nil {
		t.Fatalf("expected walk error on missing dir")
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}
