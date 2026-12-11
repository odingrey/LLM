package impl

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

type errReader struct{}

func (errReader) Read([]byte) (int, error) {
	return 0, errors.New("read failed")
}

func TestExtractExportedSymbolsToTwoColumnTable(t *testing.T) {
	src := `package sample

import "io"

// Config holds settings | options.
type Config struct{}

type hiddenType struct{}

// Run executes the pipeline.
var Run func(r io.Reader) error

// GroupDoc describes grouped values.
const (
	// FirstConst has its own comment.
	FirstConst = "a"
	SecondConst = "b"
	hiddenConst = "c"
)

// HelperFunc performs one clear task.
func HelperFunc() {}

func privateFunc() {}

func Undocumented() {}
`
	var out bytes.Buffer
	entries, err := Extract("sample.go", strings.NewReader(src), &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantEntries := []Entry{
		{Call: "Config", Description: "Config holds settings / options."},
		{Call: "Run", Description: "Run executes the pipeline."},
		{Call: "FirstConst", Description: "FirstConst has its own comment."},
		{Call: "SecondConst", Description: "GroupDoc describes grouped values."},
		{Call: "HelperFunc", Description: "HelperFunc performs one clear task."},
		{Call: "Undocumented", Description: "Exported Undocumented symbol."},
	}
	if len(entries) != len(wantEntries) {
		t.Fatalf("expected %d entries, got %d: %+v", len(wantEntries), len(entries), entries)
	}
	for i, want := range wantEntries {
		if entries[i] != want {
			t.Errorf("entry[%d] = %+v, want %+v", i, entries[i], want)
		}
	}
	wantTable := strings.Join([]string{
		"| API Call | Description |",
		"| --- | --- |",
		"| Config | Config holds settings / options. |",
		"| Run | Run executes the pipeline. |",
		"| FirstConst | FirstConst has its own comment. |",
		"| SecondConst | GroupDoc describes grouped values. |",
		"| HelperFunc | HelperFunc performs one clear task. |",
		"| Undocumented | Exported Undocumented symbol. |",
		"",
	}, "\n")
	if out.String() != wantTable {
		t.Fatalf("table mismatch:\ngot:\n%s\nwant:\n%s", out.String(), wantTable)
	}
}

func TestExtractNoExportedSymbolsProducesEmptyOutput(t *testing.T) {
	var out bytes.Buffer
	entries, err := Extract("empty.go", strings.NewReader("package sample\nfunc privateOnly() {}\n"), &out)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 0 || out.String() != "" {
		t.Fatalf("expected empty output, got entries=%+v out=%q", entries, out.String())
	}
}

func TestExtractReturnsErrorsForBadInput(t *testing.T) {
	var out bytes.Buffer
	if _, err := Extract("bad.go", errReader{}, &out); err == nil {
		t.Fatalf("expected error on unreadable source")
	}
	if _, err := Extract("bad.go", strings.NewReader("not valid go source"), &out); err == nil {
		t.Fatalf("expected error on invalid Go syntax")
	}
}
