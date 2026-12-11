// Package impl implements the AST and structural linter for enterprise Go scripts.
package impl

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Config configures the code linter.
type Config struct {
	ScriptsDir  string `json:"scripts_dir"`
	RootDir     string `json:"root_dir"`
	MaxFuncLine int    `json:"max_func_lines"`
}

// Report summarizes all checked Go files and any rule violations.
type Report struct {
	Valid        bool     `json:"valid"`
	CheckedFiles int      `json:"checked_files"`
	Violations   []string `json:"violations"`
}

// Lint merges Config with optional JSON from r, audits ScriptsDir, and writes Report to w.
func Lint(r io.Reader, w io.Writer, cfg Config) (Report, error) {
	merged, err := mergeConfig(r, cfg)
	if err != nil {
		return Report{}, err
	}
	files, err := collectGoFiles(merged.ScriptsDir)
	if err != nil {
		return Report{}, err
	}
	violations := inspectFiles(merged, files)
	rep := Report{
		Valid:        len(violations) == 0,
		CheckedFiles: len(files),
		Violations:   violations,
	}
	return rep, encodeReport(w, rep)
}

func mergeConfig(r io.Reader, base Config) (Config, error) {
	if r != nil {
		data, err := io.ReadAll(r)
		if err != nil {
			return Config{}, err
		}
		if len(strings.TrimSpace(string(data))) > 0 {
			var override Config
			if err := json.Unmarshal(data, &override); err != nil {
				return Config{}, err
			}
			base = applyOverrides(base, override)
		}
	}
	if base.MaxFuncLine <= 0 {
		base.MaxFuncLine = 35
	}
	return base, nil
}

func applyOverrides(base, override Config) Config {
	if override.ScriptsDir != "" {
		base.ScriptsDir = override.ScriptsDir
	}
	if override.RootDir != "" {
		base.RootDir = override.RootDir
	}
	if override.MaxFuncLine > 0 {
		base.MaxFuncLine = override.MaxFuncLine
	}
	return base
}

func collectGoFiles(scriptsDir string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(scriptsDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".go") {
			files = append(files, path)
		}
		return nil
	})
	sort.Strings(files)
	return files, err
}

func inspectFiles(cfg Config, files []string) []string {
	var v []string
	for _, path := range files {
		rel, _ := filepath.Rel(cfg.ScriptsDir, path)
		rel = filepath.ToSlash(rel)
		v = append(v, checkFileLayout(path, rel)...)
		v = append(v, checkAST(path, rel, cfg.MaxFuncLine)...)
		v = append(v, checkMirroredDoc(cfg.RootDir, path)...)
	}
	return v
}

func checkFileLayout(absPath, rel string) []string {
	base := filepath.Base(rel)
	dir := filepath.Base(filepath.Dir(rel))
	if dir == "impl" {
		if strings.HasSuffix(base, "_impl.go") {
			testPartner := strings.TrimSuffix(absPath, "_impl.go") + "_impl_test.go"
			if _, err := os.Stat(testPartner); err != nil {
				return []string{fmt.Sprintf("%s missing colocated unit test %s", rel, filepath.Base(testPartner))}
			}
		}
		return nil
	}
	if base == "main.go" {
		return nil
	}
	implDir := filepath.Join(filepath.Dir(absPath), "impl")
	if _, err := os.Stat(implDir); err != nil {
		return []string{fmt.Sprintf("API file %s missing separated impl/ folder", rel)}
	}
	return nil
}

func checkAST(absPath, rel string, maxLines int) []string {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, absPath, nil, parser.ParseComments)
	if err != nil {
		return []string{fmt.Sprintf("%s failed to parse: %v", rel, err)}
	}
	var v []string
	v = append(v, checkImports(file, rel)...)
	if !strings.HasSuffix(rel, "_test.go") {
		v = append(v, checkPackageComment(file, rel)...)
		v = append(v, checkFunctions(fset, file, rel, maxLines)...)
	}
	return v
}

func checkImports(file *ast.File, rel string) []string {
	var v []string
	pkgDir := filepath.ToSlash(filepath.Dir(rel))
	for _, imp := range file.Imports {
		impPath := strings.Trim(imp.Path.Value, `"`)
		if strings.HasSuffix(impPath, "/impl") && !strings.HasSuffix(impPath, "/"+pkgDir+"/impl") {
			v = append(v, fmt.Sprintf("%s imports foreign impl package %s (violates Rule 6)", rel, impPath))
		}
	}
	return v
}

func checkPackageComment(file *ast.File, rel string) []string {
	if file.Doc == nil || strings.TrimSpace(file.Doc.Text()) == "" {
		return []string{fmt.Sprintf("%s missing package doc comment (violates Rule 7)", rel)}
	}
	return nil
}

func checkFunctions(fset *token.FileSet, file *ast.File, rel string, maxLines int) []string {
	var v []string
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		start := fset.Position(fn.Pos()).Line
		end := fset.Position(fn.End()).Line
		if end-start+1 > maxLines {
			v = append(v, fmt.Sprintf("%s function %s is %d lines (exceeds SOLID max %d)", rel, fn.Name.Name, end-start+1, maxLines))
		}
	}
	return v
}

func checkMirroredDoc(rootDir, absPath string) []string {
	if strings.TrimSpace(rootDir) == "" {
		return nil
	}
	rel, ok := resolveRelPath(rootDir, absPath)
	if !ok {
		return nil
	}
	docPath := filepath.Join(rootDir, "docs", rel+".md")
	if _, err := os.Stat(docPath); err != nil {
		slashRel := filepath.ToSlash(rel)
		return []string{fmt.Sprintf("missing mirrored human doc for %s at docs/%s.md", slashRel, slashRel)}
	}
	return nil
}

func resolveRelPath(rootDir, filePath string) (string, bool) {
	rel, err := filepath.Rel(rootDir, filePath)
	if err != nil {
		absRoot, _ := filepath.Abs(rootDir)
		absFile, _ := filepath.Abs(filePath)
		rel, err = filepath.Rel(absRoot, absFile)
	}
	if err != nil || rel == ".." || strings.HasPrefix(filepath.ToSlash(rel), "../") {
		return "", false
	}
	return rel, true
}

func encodeReport(w io.Writer, rep Report) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(rep)
}
