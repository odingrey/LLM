// Package impl implements the localhost HTTP server and embedded dashboard for Skill Manager.
package impl

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"example.com/llm/skill-manager/scripts/skillmgr"
)

//go:embed ui.html
var dashboardHTML []byte

// NewHandler constructs an http.Handler serving the dashboard UI and read/toggle API routes.
func NewHandler(rootDir string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", serveDashboard)
	mux.HandleFunc("/api/state", handleState(rootDir))
	mux.HandleFunc("/api/toggle", handleToggle(rootDir))
	mux.HandleFunc("/api/file", handleFile(rootDir))
	return mux
}

func serveDashboard(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(dashboardHTML)
}

func handleState(rootDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		state, err := skillmgr.Scan(rootDir)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, state)
	}
}

func writeJSON(w http.ResponseWriter, code int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func handleToggle(rootDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req skillmgr.ToggleRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON payload")
			return
		}
		state, err := skillmgr.Toggle(rootDir, req)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, state)
	}
}

func handleFile(rootDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		file, err := skillmgr.ReadFile(rootDir, r.URL.Query().Get("path"))
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, file)
	}
}

// Config configures the localhost Skill Manager web server.
type Config struct {
	RootDir string
	Addr    string
	Out     io.Writer
}

// Serve binds a loopback-only HTTP listener, serves the Skill Manager UI, and shuts down when ctx cancels.
func Serve(ctx context.Context, cfg Config) error {
	cfg = applyDefaults(cfg)
	if err := validateLoopbackAddr(cfg.Addr); err != nil {
		return err
	}
	ln, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return err
	}
	if cfg.Out != nil {
		_, _ = fmt.Fprintf(cfg.Out, "Skill Manager listening on http://%s\n", ln.Addr().String())
	}
	srv := &http.Server{Handler: NewHandler(cfg.RootDir)}
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = srv.Serve(ln)
	}()
	<-ctx.Done()
	shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err = srv.Shutdown(shutCtx)
	<-done
	return err
}

func validateLoopbackAddr(addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil || port == "" {
		return fmt.Errorf("invalid listen address %q: must use loopback host:port", addr)
	}
	switch strings.ToLower(host) {
	case "127.0.0.1", "localhost", "::1":
		return nil
	default:
		return fmt.Errorf("non-loopback listen host %q is forbidden; use 127.0.0.1, localhost, or ::1", host)
	}
}

func applyDefaults(cfg Config) Config {
	if cfg.Addr == "" {
		cfg.Addr = "127.0.0.1:8787"
	}
	if cfg.RootDir == "" {
		cfg.RootDir = "."
	}
	return cfg
}
