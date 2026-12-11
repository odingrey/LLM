// Package impl implements the pipeable JSON action dispatcher for skillmgr.
package impl

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// Execute merges optional JSON overrides from r, runs the requested skillmgr action, and writes JSON to w.
func Execute(r io.Reader, w io.Writer, req Request) error {
	merged, err := mergeRequest(r, req)
	if err != nil {
		return err
	}
	res, err := dispatchAction(merged)
	if err != nil {
		return err
	}
	return encodeJSON(w, res)
}

func mergeRequest(r io.Reader, base Request) (Request, error) {
	if r != nil {
		data, err := io.ReadAll(r)
		if err != nil {
			return Request{}, err
		}
		if len(strings.TrimSpace(string(data))) > 0 {
			if err := json.Unmarshal(data, &base); err != nil {
				return Request{}, err
			}
		}
	}
	if base.Action == "" {
		base.Action = "list"
	}
	if base.RootDir == "" {
		base.RootDir = "."
	}
	return base, nil
}

func dispatchAction(req Request) (any, error) {
	target := Target{Category: req.Category, Subcategory: req.Subcategory, Variant: req.Variant}
	switch req.Action {
	case "list":
		return Scan(req.RootDir)
	case "toggle-always-on":
		return ToggleAlwaysOn(req.RootDir, req.Name, req.Enabled)
	case "toggle-on-demand":
		return ToggleOnDemand(req.RootDir, target, req.Enabled)
	case "toggle":
		return Toggle(req.RootDir, ToggleRequest{
			Scope: req.Scope, Name: req.Name,
			Category: req.Category, Subcategory: req.Subcategory, Variant: req.Variant,
			Enabled: req.Enabled,
		})
	case "promote":
		return Promote(req.RootDir, target, req.ArchiveName)
	case "set-task":
		return SetTask(req.RootDir, target, req.Task)
	case "create-subcategory":
		return CreateSubcategory(req.RootDir, CreateSubcategoryRequest{
			Category: req.Category, Subcategory: req.Subcategory,
			Name: req.Name, Description: req.Description, Task: req.Task,
		})
	case "validate":
		return Validate(req.RootDir)
	case "reconcile":
		return Reconcile(req.RootDir)
	case "read":
		return ReadFile(req.RootDir, req.Path)
	default:
		return nil, fmt.Errorf("unknown action: %q", req.Action)
	}
}

func encodeJSON(w io.Writer, value any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}
