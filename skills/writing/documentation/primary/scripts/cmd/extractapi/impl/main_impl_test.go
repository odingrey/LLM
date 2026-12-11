package impl

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunExtractAPI(t *testing.T) {
	var out, errOut bytes.Buffer

	if code := Run(nil, &out, &errOut, []string{"-unknown"}); code != 2 {
		t.Fatalf("expected exit 2 on invalid flag, got %d", code)
	}
	if code := Run(nil, &out, &errOut, nil); code != 1 {
		t.Fatalf("expected exit 1 when neither -file nor stdin is provided, got %d", code)
	}

	out.Reset()
	errOut.Reset()
	src := "package sample\n// DoWork runs a job.\nfunc DoWork() {}\n"
	if code := Run(strings.NewReader(src), &out, &errOut, nil); code != 0 {
		t.Fatalf("expected exit 0 from stdin, got %d (stderr=%s)", code, errOut.String())
	}
	if !strings.Contains(out.String(), "| DoWork | DoWork runs a job. |") {
		t.Fatalf("expected extracted table on stdout, got:\n%s", out.String())
	}

	if code := Run(strings.NewReader("not valid go"), &out, &errOut, nil); code != 1 {
		t.Fatalf("expected exit 1 on invalid Go source, got %d", code)
	}

	tmp := t.TempDir()
	apiPath := filepath.Join(tmp, "api.go")
	if err := os.WriteFile(apiPath, []byte("package p\n// Call invokes the API.\nfunc Call() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errOut.Reset()
	if code := Run(nil, &out, &errOut, []string{"-file", apiPath}); code != 0 {
		t.Fatalf("expected exit 0 from -file, got %d (stderr=%s)", code, errOut.String())
	}
	if !strings.Contains(out.String(), "| Call | Call invokes the API. |") {
		t.Fatalf("expected Call entry from -file, got:\n%s", out.String())
	}
	if code := Run(nil, &out, &errOut, []string{"-file", filepath.Join(tmp, "missing.go")}); code != 1 {
		t.Fatalf("expected exit 1 on missing file, got %d", code)
	}
}
