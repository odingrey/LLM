package impl

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/llm/skill-manager/scripts/skillmgr"
)

func setupWebFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"skills.json": `{
  "always_on": [],
  "tasks": {
    "coding/planning: Designing architecture": "skills/coding/planning/primary/SKILL.md"
  }
}
`,
		"skills/concise/SKILL.md":                 "---\nname: concise\nactivation: always-on\ndescription: Concise output.\n---\n# Concise\n",
		"skills/coding/planning/primary/SKILL.md": "---\nname: designbot\nactivation: on-demand\ncategory: coding\nsubcategory: planning\ndescription: Primary planner.\n---\n# Designbot\n",
		"skills/coding/planning/fast-alt/SKILL.md": "---\nname: fast-planner\nactivation: on-demand\ncategory: coding\nsubcategory: planning\ndescription: Fast planner.\n---\n# Fast\n",
		".scratch/secret.md":                      "internal",
	}
	for rel, content := range files {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestDashboardRootRoute(t *testing.T) {
	h := NewHandler(setupWebFixture(t))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("expected text/html content type, got %q", rec.Header().Get("Content-Type"))
	}
	htmlBody := rec.Body.String()
	if !strings.Contains(htmlBody, "LLM2 Skill Manager") {
		t.Fatalf("expected dashboard title in HTML")
	}
	if !strings.Contains(htmlBody, "skills/<name>/SKILL.md") || !strings.Contains(htmlBody, "skills/<category>/<subcategory>/") {
		t.Fatalf("expected flattened path helper copy in dashboard HTML")
	}
	if strings.Contains(htmlBody, "skills/always-on/") || strings.Contains(htmlBody, "skills/on-demand/") {
		t.Fatalf("dashboard HTML must not mention legacy skills/always-on/ or skills/on-demand/ paths")
	}

	rec404 := httptest.NewRecorder()
	h.ServeHTTP(rec404, httptest.NewRequest(http.MethodGet, "/unknown", nil))
	if rec404.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown path, got %d", rec404.Code)
	}

	rec405 := httptest.NewRecorder()
	h.ServeHTTP(rec405, httptest.NewRequest(http.MethodPost, "/", nil))
	if rec405.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for POST /, got %d", rec405.Code)
	}
}

func TestStateEndpoint(t *testing.T) {
	h := NewHandler(setupWebFixture(t))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/state", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	var st skillmgr.State
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
		t.Fatalf("decode state: %v", err)
	}
	if len(st.AlwaysOn) != 1 || st.AlwaysOn[0].Path != "skills/concise/SKILL.md" || len(st.Categories) != 1 || st.Categories[0].Subcategories[0].Variants[0].Path != "skills/coding/planning/primary/SKILL.md" {
		t.Fatalf("unexpected state: %+v", st)
	}

	rec405 := httptest.NewRecorder()
	h.ServeHTTP(rec405, httptest.NewRequest(http.MethodPost, "/api/state", nil))
	if rec405.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rec405.Code)
	}

	broken := NewHandler(t.TempDir())
	rec500 := httptest.NewRecorder()
	broken.ServeHTTP(rec500, httptest.NewRequest(http.MethodGet, "/api/state", nil))
	if rec500.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 on missing manifest, got %d", rec500.Code)
	}
}

func TestToggleEndpoint(t *testing.T) {
	h := NewHandler(setupWebFixture(t))

	// Toggle always-on ON.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/toggle", strings.NewReader(`{"scope":"always-on","name":"concise","enabled":true}`))
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"enabled":true`) {
		t.Fatalf("expected concise enabled, code=%d body=%s", rec.Code, rec.Body.String())
	}

	// Toggle on-demand alternative ON.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/toggle", strings.NewReader(`{"scope":"on-demand","category":"coding","subcategory":"planning","variant":"fast-alt","enabled":true}`))
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"active_variant":"fast-alt"`) {
		t.Fatalf("expected fast-alt active, code=%d body=%s", rec.Code, rec.Body.String())
	}

	// Toggle on-demand alternative OFF snaps back to primary.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/toggle", strings.NewReader(`{"scope":"on-demand","category":"coding","subcategory":"planning","variant":"fast-alt","enabled":false}`))
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"active_variant":"primary"`) {
		t.Fatalf("expected snap back to primary, code=%d body=%s", rec.Code, rec.Body.String())
	}

	// Disabling primary directly returns 400.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/toggle", strings.NewReader(`{"scope":"on-demand","category":"coding","subcategory":"planning","variant":"primary","enabled":false}`))
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 disabling primary, got %d", rec.Code)
	}

	// Invalid scope, malformed JSON, wrong method.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/toggle", strings.NewReader(`{"scope":"other"}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 invalid scope, got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/toggle", strings.NewReader(`{bad`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 bad JSON, got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/toggle", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for GET /api/toggle, got %d", rec.Code)
	}
}

func TestFileEndpoint(t *testing.T) {
	h := NewHandler(setupWebFixture(t))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/file?path=skills.json", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"path":"skills.json"`) {
		t.Fatalf("expected skills.json preview, code=%d body=%s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/file?path=.scratch/secret.md", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for hidden .scratch file, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/file?path=../escape.md", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for traversal, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/file?path=skills.json", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for POST /api/file, got %d", rec.Code)
	}
}

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.String()
}

func TestServeListensHandlesRequestsAndShutsDownCleanly(t *testing.T) {
	root := setupWebFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	var out syncBuffer
	errCh := make(chan error, 1)
	go func() {
		errCh <- Serve(ctx, Config{RootDir: root, Addr: "127.0.0.1:0", Out: &out})
	}()

	var url string
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if line := strings.TrimSpace(out.String()); strings.Contains(line, "http://") {
			url = line[strings.Index(line, "http://"):]
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if url == "" {
		cancel()
		t.Fatalf("server did not print listening URL, out=%q", out.String())
	}

	resp, err := http.Get(url + "/api/state")
	if err != nil {
		cancel()
		t.Fatalf("GET /api/state failed: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		cancel()
		t.Fatalf("expected 200 from live server, got %d", resp.StatusCode)
	}

	cancel()
	if err := <-errCh; err != nil {
		t.Fatalf("Serve returned error on shutdown: %v", err)
	}

	// Default Addr/RootDir via already-cancelled context, localhost, and loopback-only enforcement.
	doneCtx, doneCancel := context.WithCancel(context.Background())
	doneCancel()
	if err := Serve(doneCtx, Config{}); err != nil {
		t.Fatalf("expected clean immediate shutdown with default config, got: %v", err)
	}
	if err := Serve(doneCtx, Config{RootDir: root, Addr: "localhost:0"}); err != nil {
		t.Fatalf("expected localhost:0 to be allowed, got: %v", err)
	}
	if err := validateLoopbackAddr("[::1]:8787"); err != nil {
		t.Fatalf("expected [::1]:8787 to be allowed, got: %v", err)
	}
	for _, forbidden := range []string{
		"0.0.0.0:8787",
		":8787",
		"[::]:8787",
		"192.168.1.5:8787",
		"example.com:8787",
		"127.0.0.1:",
		"invalid:addr:99999",
		"127.0.0.1:99999",
	} {
		if err := Serve(context.Background(), Config{RootDir: root, Addr: forbidden}); err == nil {
			t.Fatalf("expected error for listen address %q", forbidden)
		}
	}
}
