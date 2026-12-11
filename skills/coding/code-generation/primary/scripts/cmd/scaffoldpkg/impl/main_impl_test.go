package impl

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tmp := t.TempDir()
	var out, errOut bytes.Buffer

	if code := Run(nil, &out, &errOut, []string{"-bad-flag"}); code != 2 {
		t.Fatalf("expected exit 2 on bad flag, got %d", code)
	}
	if errOut.Len() == 0 {
		t.Fatalf("expected flag error on stderr")
	}

	errOut.Reset()
	if code := Run(nil, &out, &errOut, []string{"-scripts", tmp}); code != 1 {
		t.Fatalf("expected exit 1 on missing module/pkg, got %d", code)
	}
	if errOut.Len() == 0 {
		t.Fatalf("expected error on stderr for missing module/pkg")
	}

	out.Reset()
	errOut.Reset()
	args := []string{
		"-scripts", tmp,
		"-module", "example.com/llm/demo/scripts",
		"-pkg", "foo",
		"-func", "Handle",
		"-summary", "handles foo requests",
	}
	if code := Run(nil, &out, &errOut, args); code != 0 {
		t.Fatalf("expected exit 0, got %d (%s)", code, errOut.String())
	}

	var res map[string]string
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		t.Fatalf("expected valid JSON stdout: %v", err)
	}
	for _, key := range []string{"api_file", "impl_file", "test_file"} {
		if _, err := os.Stat(res[key]); err != nil {
			t.Fatalf("expected generated file for %s (%s): %v", key, res[key], err)
		}
	}

	// Piped JSON on stdin overrides flags cleanly.
	out.Reset()
	stdin := `{"pkg_name":"bar"}`
	if code := Run(strings.NewReader(stdin), &out, &errOut, []string{"-scripts", tmp, "-module", "example.com/llm/demo/scripts"}); code != 0 {
		t.Fatalf("expected exit 0 with piped stdin, got %d (%s)", code, errOut.String())
	}
	if _, err := os.Stat(filepath.Join(tmp, "bar", "bar.go")); err != nil {
		t.Fatalf("expected bar/bar.go from piped stdin: %v", err)
	}
}
