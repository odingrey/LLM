// Package impl implements the standalone drop-in rule installer for Antigravity, Claude Code, and Cursor.
package impl

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Config configures the multi-flavor drop-in rule installer.
type Config struct {
	RootDir   string `json:"root_dir"`
	HomeDir   string `json:"home_dir"`
	Target    string `json:"target"`
	Uninstall bool   `json:"uninstall"`
}

// ActionResult reports the outcome for a single agent flavor.
type ActionResult struct {
	Flavor string `json:"flavor"`
	Path   string `json:"path"`
	Status string `json:"status"`
}

// Report summarizes all drop-in rule files installed or removed.
type Report struct {
	RootDir   string         `json:"root_dir"`
	Target    string         `json:"target"`
	Uninstall bool           `json:"uninstall"`
	Results   []ActionResult `json:"results"`
}

type flavorSpec struct {
	name      string
	detectRel string
	ruleRel   string
	isMDC     bool
}

var supportedFlavors = []flavorSpec{
	{name: "antigravity", detectRel: ".gemini/config", ruleRel: ".gemini/config/rules/llm-bridge.md"},
	{name: "claude", detectRel: ".claude", ruleRel: ".claude/rules/llm-bridge.md"},
	{name: "cursor", detectRel: ".cursor", ruleRel: ".cursor/rules/llm-bridge.mdc", isMDC: true},
}

// Install writes or removes standalone drop-in bridge rules and encodes Report to w.
func Install(r io.Reader, w io.Writer, cfg Config) (Report, error) {
	merged, err := resolveConfig(r, cfg)
	if err != nil {
		return Report{}, err
	}
	flavors, err := selectFlavors(merged.HomeDir, merged.Target)
	if err != nil {
		return Report{}, err
	}
	results, err := applyFlavors(merged, flavors)
	if err != nil {
		return Report{}, err
	}
	rep := Report{
		RootDir:   merged.RootDir,
		Target:    merged.Target,
		Uninstall: merged.Uninstall,
		Results:   results,
	}
	return rep, encodeReport(w, rep)
}

func resolveConfig(r io.Reader, base Config) (Config, error) {
	merged, err := mergeJSONConfig(r, base)
	if err != nil {
		return Config{}, err
	}
	if merged.Target == "" {
		merged.Target = "auto"
	}
	if merged.RootDir == "" {
		merged.RootDir = "."
	}
	absRoot, _ := filepath.Abs(merged.RootDir)
	merged.RootDir = absRoot
	if !merged.Uninstall {
		if _, err := os.Stat(filepath.Join(absRoot, "SKILL.md")); err != nil {
			return Config{}, fmt.Errorf("hub SKILL.md not found under %s", absRoot)
		}
	}
	if merged.HomeDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return Config{}, err
		}
		merged.HomeDir = home
	}
	return merged, nil
}

func mergeJSONConfig(r io.Reader, base Config) (Config, error) {
	if r == nil {
		return base, nil
	}
	data, err := io.ReadAll(r)
	if err != nil {
		return Config{}, err
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return base, nil
	}
	var ov struct {
		RootDir   string `json:"root_dir"`
		HomeDir   string `json:"home_dir"`
		Target    string `json:"target"`
		Uninstall *bool  `json:"uninstall"`
	}
	if err := json.Unmarshal(data, &ov); err != nil {
		return Config{}, err
	}
	if ov.RootDir != "" {
		base.RootDir = ov.RootDir
	}
	if ov.HomeDir != "" {
		base.HomeDir = ov.HomeDir
	}
	if ov.Target != "" {
		base.Target = ov.Target
	}
	if ov.Uninstall != nil {
		base.Uninstall = *ov.Uninstall
	}
	return base, nil
}

func selectFlavors(homeDir, target string) ([]flavorSpec, error) {
	switch target {
	case "all":
		return supportedFlavors, nil
	case "auto":
		var out []flavorSpec
		for _, f := range supportedFlavors {
			info, err := os.Stat(filepath.Join(homeDir, filepath.FromSlash(f.detectRel)))
			if err == nil && info.IsDir() {
				out = append(out, f)
			}
		}
		return out, nil
	default:
		for _, f := range supportedFlavors {
			if f.name == target {
				return []flavorSpec{f}, nil
			}
		}
		return nil, fmt.Errorf("unsupported target %q (use auto, all, antigravity, claude, or cursor)", target)
	}
}

func applyFlavors(cfg Config, flavors []flavorSpec) ([]ActionResult, error) {
	results := make([]ActionResult, 0, len(flavors))
	for _, f := range flavors {
		rulePath := filepath.Join(cfg.HomeDir, filepath.FromSlash(f.ruleRel))
		res, err := applySingleFlavor(cfg, f, rulePath)
		if err != nil {
			return nil, err
		}
		results = append(results, res)
	}
	return results, nil
}

func applySingleFlavor(cfg Config, f flavorSpec, rulePath string) (ActionResult, error) {
	if cfg.Uninstall {
		return uninstallFlavor(f, rulePath)
	}
	return installFlavor(cfg.RootDir, f, rulePath)
}

func uninstallFlavor(f flavorSpec, rulePath string) (ActionResult, error) {
	err := os.Remove(rulePath)
	if os.IsNotExist(err) {
		return ActionResult{Flavor: f.name, Path: rulePath, Status: "already-absent"}, nil
	}
	if err != nil {
		return ActionResult{}, err
	}
	return ActionResult{Flavor: f.name, Path: rulePath, Status: "removed"}, nil
}

func installFlavor(rootDir string, f flavorSpec, rulePath string) (ActionResult, error) {
	if err := os.MkdirAll(filepath.Dir(rulePath), 0755); err != nil {
		return ActionResult{}, err
	}
	content := renderBridgeRule(rootDir, f.isMDC)
	if err := os.WriteFile(rulePath, []byte(content), 0644); err != nil {
		return ActionResult{}, err
	}
	return ActionResult{Flavor: f.name, Path: rulePath, Status: "installed"}, nil
}

func renderBridgeRule(rootDir string, withFrontmatter bool) string {
	hubPath := filepath.Join(rootDir, "SKILL.md")
	body := fmt.Sprintf("# Local LLM Skill Framework Bridge\n\n"+
		"Read `%s` at the start of every session.\n\n"+
		"1. Load `skills.json` beside that hub skill.\n"+
		"2. Read and follow every `SKILL.md` listed in `always_on`.\n"+
		"3. Match the user's current task against keys in `tasks` and read the active `SKILL.md` pointed to by its value.\n",
		hubPath)
	if !withFrontmatter {
		return body
	}
	return "---\ndescription: Bridge to the local LLM2 skill framework hub\nalwaysApply: true\n---\n\n" + body
}

func encodeReport(w io.Writer, rep Report) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(rep)
}
