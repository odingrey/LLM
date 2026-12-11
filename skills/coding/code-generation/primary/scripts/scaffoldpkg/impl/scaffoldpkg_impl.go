// Package impl implements the enterprise Go package scaffolder.
package impl

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Spec holds configuration for generating a separated Go package.
type Spec struct {
	ScriptsDir string `json:"scripts_dir"`
	ModulePath string `json:"module_path"`
	PkgName    string `json:"pkg_name"`
	FuncName   string `json:"func_name"`
	Summary    string `json:"summary"`
}

// Result contains the file paths created by Scaffold.
type Result struct {
	APIFile  string `json:"api_file"`
	ImplFile string `json:"impl_file"`
	TestFile string `json:"test_file"`
}

// Scaffold merges Spec with optional JSON from r, writes the 3 package files, and encodes Result to w.
func Scaffold(r io.Reader, w io.Writer, spec Spec) (Result, error) {
	merged, err := parseSpec(r, spec)
	if err != nil {
		return Result{}, err
	}
	if err := validateSpec(merged); err != nil {
		return Result{}, err
	}
	res, err := writePackageFiles(merged)
	if err != nil {
		return Result{}, err
	}
	return res, encodeResult(w, res)
}

func parseSpec(r io.Reader, base Spec) (Spec, error) {
	if r == nil {
		return applyDefaults(base), nil
	}
	data, err := io.ReadAll(r)
	if err != nil || len(strings.TrimSpace(string(data))) == 0 {
		return applyDefaults(base), err
	}
	var override Spec
	if err := json.Unmarshal(data, &override); err != nil {
		return Spec{}, err
	}
	return applyDefaults(mergeSpec(base, override)), nil
}

func mergeSpec(base, override Spec) Spec {
	if override.ScriptsDir != "" {
		base.ScriptsDir = override.ScriptsDir
	}
	if override.ModulePath != "" {
		base.ModulePath = override.ModulePath
	}
	if override.PkgName != "" {
		base.PkgName = override.PkgName
	}
	if override.FuncName != "" {
		base.FuncName = override.FuncName
	}
	if override.Summary != "" {
		base.Summary = override.Summary
	}
	return base
}

func applyDefaults(s Spec) Spec {
	if s.FuncName == "" {
		s.FuncName = "Process"
	}
	if s.Summary == "" && s.PkgName != "" {
		s.Summary = fmt.Sprintf("provides the %s workflow", s.PkgName)
	}
	return s
}

func validateSpec(s Spec) error {
	if strings.TrimSpace(s.ScriptsDir) == "" || strings.TrimSpace(s.PkgName) == "" {
		return errors.New("scripts_dir and pkg_name are required")
	}
	if strings.TrimSpace(s.ModulePath) == "" {
		return errors.New("module_path is required")
	}
	return nil
}

func writePackageFiles(s Spec) (Result, error) {
	pkgDir := filepath.Join(s.ScriptsDir, s.PkgName)
	implDir := filepath.Join(pkgDir, "impl")
	if err := os.MkdirAll(implDir, 0755); err != nil {
		return Result{}, err
	}
	res := Result{
		APIFile:  filepath.Join(pkgDir, s.PkgName+".go"),
		ImplFile: filepath.Join(implDir, s.PkgName+"_impl.go"),
		TestFile: filepath.Join(implDir, s.PkgName+"_impl_test.go"),
	}
	if err := os.WriteFile(res.APIFile, []byte(renderAPI(s)), 0644); err != nil {
		return Result{}, err
	}
	if err := os.WriteFile(res.ImplFile, []byte(renderImpl(s)), 0644); err != nil {
		return Result{}, err
	}
	if err := os.WriteFile(res.TestFile, []byte(renderTest(s)), 0644); err != nil {
		return Result{}, err
	}
	return res, nil
}

func renderAPI(s Spec) string {
	return fmt.Sprintf(`// Package %s %s.
package %s

import (
	"io"

	"%s/%s/impl"
)

// %s reads input from r and writes processed output to w.
var %s func(r io.Reader, w io.Writer) error = impl.%s
`, s.PkgName, s.Summary, s.PkgName, s.ModulePath, s.PkgName, s.FuncName, s.FuncName, s.FuncName)
}

func renderImpl(s Spec) string {
	return fmt.Sprintf(`// Package impl contains the concrete implementation for %s.
package impl

import "io"

// %s copies data from r to w as a pipeable operation.
func %s(r io.Reader, w io.Writer) error {
	_, err := io.Copy(w, r)
	return err
}
`, s.PkgName, s.FuncName, s.FuncName)
}

func renderTest(s Spec) string {
	return fmt.Sprintf(`package impl

import (
	"bytes"
	"strings"
	"testing"
)

func Test%s(t *testing.T) {
	var out bytes.Buffer
	if err := %s(strings.NewReader("ok"), &out); err != nil {
		t.Fatalf("unexpected error: %%v", err)
	}
	if out.String() != "ok" {
		t.Fatalf("expected ok, got %%q", out.String())
	}
}
`, s.FuncName, s.FuncName)
}

func encodeResult(w io.Writer, res Result) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(res)
}
