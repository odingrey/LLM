// Package impl implements AST-based extraction of exported Go API calls and descriptions.
package impl

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"strings"
)

// Entry holds the name of an exported API symbol and its single-line description.
type Entry struct {
	Call        string `json:"call"`
	Description string `json:"description"`
}

// Extract parses Go source from src, collects exported symbols and doc comments,
// writes a two-column Markdown table to w, and returns the extracted entries.
func Extract(filename string, src io.Reader, w io.Writer) ([]Entry, error) {
	data, err := io.ReadAll(src)
	if err != nil {
		return nil, err
	}
	file, err := parseAST(filename, data)
	if err != nil {
		return nil, err
	}
	entries := collectEntries(file)
	_, err = io.WriteString(w, RenderTable(entries))
	return entries, err
}

func parseAST(filename string, data []byte) (*ast.File, error) {
	fset := token.NewFileSet()
	return parser.ParseFile(fset, filename, data, parser.ParseComments)
}

func collectEntries(file *ast.File) []Entry {
	var entries []Entry
	for _, decl := range file.Decls {
		entries = append(entries, extractFromDecl(decl)...)
	}
	return entries
}

func extractFromDecl(decl ast.Decl) []Entry {
	if fn, ok := decl.(*ast.FuncDecl); ok {
		return extractFuncDecl(fn)
	}
	return extractGenDecl(decl.(*ast.GenDecl))
}

func extractFuncDecl(fn *ast.FuncDecl) []Entry {
	if !fn.Name.IsExported() {
		return nil
	}
	return []Entry{{
		Call:        fn.Name.Name,
		Description: cleanComment(fn.Doc.Text(), fn.Name.Name),
	}}
}

func extractGenDecl(gen *ast.GenDecl) []Entry {
	var out []Entry
	groupDoc := gen.Doc.Text()
	for _, spec := range gen.Specs {
		out = append(out, extractSpec(spec, groupDoc)...)
	}
	return out
}

func extractSpec(spec ast.Spec, groupDoc string) []Entry {
	switch s := spec.(type) {
	case *ast.TypeSpec:
		return extractTypeSpec(s, groupDoc)
	case *ast.ValueSpec:
		return extractValueSpec(s, groupDoc)
	default:
		return nil
	}
}

func extractTypeSpec(ts *ast.TypeSpec, groupDoc string) []Entry {
	if !ts.Name.IsExported() {
		return nil
	}
	doc := firstNonEmpty(ts.Doc.Text(), groupDoc)
	return []Entry{{
		Call:        ts.Name.Name,
		Description: cleanComment(doc, ts.Name.Name),
	}}
}

func extractValueSpec(vs *ast.ValueSpec, groupDoc string) []Entry {
	var out []Entry
	doc := firstNonEmpty(vs.Doc.Text(), groupDoc)
	for _, ident := range vs.Names {
		if ident.IsExported() {
			out = append(out, Entry{
				Call:        ident.Name,
				Description: cleanComment(doc, ident.Name),
			})
		}
	}
	return out
}

func firstNonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

func cleanComment(raw, name string) string {
	joined := strings.Join(strings.Fields(raw), " ")
	if joined == "" {
		return fmt.Sprintf("Exported %s symbol.", name)
	}
	return strings.ReplaceAll(joined, "|", "/")
}

// RenderTable formats entries into a two-column Markdown table (API Call | Description).
func RenderTable(entries []Entry) string {
	if len(entries) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("| API Call | Description |\n")
	b.WriteString("| --- | --- |\n")
	for _, e := range entries {
		b.WriteString(fmt.Sprintf("| %s | %s |\n", e.Call, e.Description))
	}
	return b.String()
}
