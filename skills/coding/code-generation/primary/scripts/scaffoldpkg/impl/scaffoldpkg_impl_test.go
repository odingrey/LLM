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

type errReader struct{}

func (errReader) Read([]byte) (int, error) {
	return 0, errors.New("read error")
}

func TestScaffoldSuccess(t *testing.T) {
	tmp := t.TempDir()
	var out bytes.Buffer
	input := `{"scripts_dir":"` + filepath.ToSlash(tmp) + `","module_path":"example.com/llm/demo/scripts","pkg_name":"greeter","func_name":"Greet","summary":"greets users"}`

	res, err := Scaffold(strings.NewReader(input), &out, Spec{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, p := range []string{res.APIFile, res.ImplFile, res.TestFile} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("expected generated file %s: %v", p, err)
		}
	}

	var decoded Result
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatalf("expected valid JSON output: %v", err)
	}
	if decoded != res {
		t.Fatalf("expected JSON result %+v, got %+v", res, decoded)
	}

	apiBytes, err := os.ReadFile(res.APIFile)
	if err != nil {
		t.Fatal(err)
	}
	apiText := string(apiBytes)
	if !strings.Contains(apiText, "// Package greeter greets users.") ||
		!strings.Contains(apiText, `"example.com/llm/demo/scripts/greeter/impl"`) ||
		!strings.Contains(apiText, "var Greet func(r io.Reader, w io.Writer) error = impl.Greet") {
		t.Fatalf("unexpected generated API file:\n%s", apiText)
	}

	out.Reset()
	res2, err := Scaffold(nil, &out, Spec{
		ScriptsDir: tmp,
		ModulePath: "example.com/llm/demo/scripts",
		PkgName:    "worker",
	})
	if err != nil || res2.APIFile == "" {
		t.Fatalf("expected success with defaults, got %+v, err=%v", res2, err)
	}
	workerAPI, err := os.ReadFile(res2.APIFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(workerAPI), "// Package worker provides the worker workflow.") ||
		!strings.Contains(string(workerAPI), "var Process func(r io.Reader, w io.Writer) error = impl.Process") {
		t.Fatalf("expected default summary and func name in generated API:\n%s", string(workerAPI))
	}
}

func TestScaffoldErrors(t *testing.T) {
	tmp := t.TempDir()
	var out bytes.Buffer

	if _, err := Scaffold(errReader{}, &out, Spec{}); err == nil {
		t.Fatalf("expected reader error")
	}
	if _, err := Scaffold(strings.NewReader("{bad"), &out, Spec{}); err == nil {
		t.Fatalf("expected JSON parse error")
	}
	if _, err := Scaffold(nil, &out, Spec{ScriptsDir: tmp}); err == nil {
		t.Fatalf("expected missing pkg_name error")
	}
	if _, err := Scaffold(nil, &out, Spec{ScriptsDir: tmp, PkgName: "p"}); err == nil {
		t.Fatalf("expected missing module_path error")
	}

	// Cause MkdirAll error by making ScriptsDir a regular file.
	blocker := filepath.Join(tmp, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Scaffold(nil, &out, Spec{ScriptsDir: blocker, PkgName: "p", ModulePath: "example.com/m"}); err == nil {
		t.Fatalf("expected mkdir error")
	}

	// Cause APIFile write error by pre-creating a directory at the APIFile path.
	badAPI := filepath.Join(tmp, "badapi")
	if err := os.MkdirAll(filepath.Join(badAPI, "badapi.go"), 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := Scaffold(nil, &out, Spec{ScriptsDir: tmp, PkgName: "badapi", ModulePath: "example.com/m"}); err == nil {
		t.Fatalf("expected APIFile write error")
	}

	// Cause ImplFile write error by pre-creating a directory at the ImplFile path.
	badImpl := filepath.Join(tmp, "badimpl")
	if err := os.MkdirAll(filepath.Join(badImpl, "impl", "badimpl_impl.go"), 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := Scaffold(nil, &out, Spec{ScriptsDir: tmp, PkgName: "badimpl", ModulePath: "example.com/m"}); err == nil {
		t.Fatalf("expected ImplFile write error")
	}

	// Cause TestFile write error by pre-creating a directory at the TestFile path.
	badTest := filepath.Join(tmp, "badtest")
	if err := os.MkdirAll(filepath.Join(badTest, "impl", "badtest_impl_test.go"), 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := Scaffold(nil, &out, Spec{ScriptsDir: tmp, PkgName: "badtest", ModulePath: "example.com/m"}); err == nil {
		t.Fatalf("expected TestFile write error")
	}
}
