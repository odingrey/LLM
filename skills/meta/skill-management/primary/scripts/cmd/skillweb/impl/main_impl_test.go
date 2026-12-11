package impl

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestRunSkillwebCLI(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var out, errOut bytes.Buffer
	code := RunContext(ctx, nil, &out, &errOut, []string{"-root", t.TempDir(), "-addr", "127.0.0.1:0"})
	if code != 0 {
		t.Fatalf("expected exit 0 on clean shutdown, got %d stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "http://127.0.0.1:") {
		t.Fatalf("expected listening URL in stdout, got %q", out.String())
	}

	out.Reset()
	errOut.Reset()
	code = RunContext(ctx, nil, &out, &errOut, []string{"-root", t.TempDir(), "-port", "0"})
	if code != 0 || !strings.Contains(out.String(), "http://127.0.0.1:") {
		t.Fatalf("expected exit 0 with -port 0, got code=%d out=%q err=%q", code, out.String(), errOut.String())
	}

	out.Reset()
	errOut.Reset()
	if code := Run(nil, &out, &errOut, []string{"-unknown-flag"}); code != 2 {
		t.Fatalf("expected exit 2 on invalid flag, got %d", code)
	}

	out.Reset()
	errOut.Reset()
	if code := Run(nil, &out, &errOut, []string{"-addr", "0.0.0.0:8787"}); code != 1 {
		t.Fatalf("expected exit 1 on non-loopback addr, got %d stderr=%s", code, errOut.String())
	}
	if !strings.Contains(errOut.String(), "loopback") {
		t.Fatalf("expected loopback error on stderr, got %q", errOut.String())
	}
}

func findFrameworkRoot(t *testing.T, marker string) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, marker)); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("could not locate %s above working directory", marker)
		}
		dir = parent
	}
}

func TestRunSkillManagerShellWrapperEndToEnd(t *testing.T) {
	repoRoot := findFrameworkRoot(t, "skills.json")
	tmpRoot := t.TempDir()

	// Create an isolated framework copy with the real wrapper script and symlinked scripts module.
	scriptBytes, err := os.ReadFile(filepath.Join(repoRoot, "run_skill_manager.sh"))
	if err != nil {
		t.Fatal(err)
	}
	wrapperPath := filepath.Join(tmpRoot, "run_skill_manager.sh")
	if err := os.WriteFile(wrapperPath, scriptBytes, 0755); err != nil {
		t.Fatal(err)
	}
	manifest := `{"always_on":["skills/concise/SKILL.md"],"tasks":{"coding/sample: Sample task":"skills/coding/sample/primary/SKILL.md"}}`
	if err := os.WriteFile(filepath.Join(tmpRoot, "skills.json"), []byte(manifest), 0644); err != nil {
		t.Fatal(err)
	}
	alwaysSkill := filepath.Join(tmpRoot, "skills", "concise", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(alwaysSkill), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(alwaysSkill, []byte("---\nname: concise\nactivation: always-on\ndescription: Concise.\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}
	sampleSkill := filepath.Join(tmpRoot, "skills", "coding", "sample", "primary", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(sampleSkill), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sampleSkill, []byte("---\nname: sample-skill\nactivation: on-demand\ncategory: coding\nsubcategory: sample\ndescription: Sample.\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}
	scriptsLinkParent := filepath.Join(tmpRoot, "skills", "meta", "skill-management", "primary")
	if err := os.MkdirAll(scriptsLinkParent, 0755); err != nil {
		t.Fatal(err)
	}
	realScripts := filepath.Join(repoRoot, "skills", "meta", "skill-management", "primary", "scripts")
	if err := os.Symlink(realScripts, filepath.Join(scriptsLinkParent, "scripts")); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", wrapperPath, "-addr", "127.0.0.1:0")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("start run_skill_manager.sh: %v", err)
	}
	t.Cleanup(func() {
		if cmd.Process != nil {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
	})

	urlCh := make(chan string, 1)
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if idx := strings.Index(line, "http://"); idx >= 0 {
				urlCh <- line[idx:]
				return
			}
		}
		urlCh <- ""
	}()

	var baseURL string
	select {
	case baseURL = <-urlCh:
	case <-time.After(15 * time.Second):
		t.Fatalf("timed out waiting for run_skill_manager.sh to listen; stderr=%s", stderr.String())
	}
	if baseURL == "" {
		t.Fatalf("run_skill_manager.sh exited without listening URL; stderr=%s", stderr.String())
	}

	respRoot, err := http.Get(baseURL + "/")
	if err != nil {
		t.Fatalf("GET / failed: %v", err)
	}
	rootBody, _ := io.ReadAll(respRoot.Body)
	_ = respRoot.Body.Close()
	if respRoot.StatusCode != http.StatusOK || !strings.Contains(string(rootBody), "LLM2 Skill Manager") {
		t.Fatalf("unexpected GET / response: status=%d", respRoot.StatusCode)
	}

	respState, err := http.Get(baseURL + "/api/state")
	if err != nil {
		t.Fatalf("GET /api/state failed: %v", err)
	}
	stateBody, _ := io.ReadAll(respState.Body)
	_ = respState.Body.Close()
	if respState.StatusCode != http.StatusOK || !strings.Contains(string(stateBody), "skills/concise/SKILL.md") || !strings.Contains(string(stateBody), "skills/coding/sample/primary/SKILL.md") {
		t.Fatalf("unexpected GET /api/state response: status=%d body=%s", respState.StatusCode, string(stateBody))
	}

	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
	doneCh := make(chan error, 1)
	go func() { doneCh <- cmd.Wait() }()
	select {
	case <-doneCh:
	case <-time.After(5 * time.Second):
		t.Fatalf("run_skill_manager.sh did not exit cleanly after SIGTERM")
	}
}
