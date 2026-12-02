package install

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/mohammadhprp/stack/internal/harness"
	"github.com/mohammadhprp/stack/internal/models"
)

type Action string

const (
	ActionCreate   Action = "create"
	ActionUpdate   Action = "update"
	ActionMerge    Action = "merge"
	ActionKeep     Action = "keep"
	ActionConflict Action = "conflict"
	ActionRemove   Action = "remove"
)

type Request struct {
	Target   string
	Adapters []harness.Adapter
	Skills   []models.Skill
	MCPs     []models.MCP
	Source   fs.FS
	Force    bool
	DryRun   bool
	Prune    bool
}

type Change struct {
	Action    Action
	Path      string
	Item      string
	Harnesses []string
	Source    string
}

type Report struct {
	Changes  []Change
	Warnings []string
}

type plannedFile struct {
	file      harness.File
	harnesses []string
	unchanged bool
}

type fileOperation struct {
	path    string
	before  []byte
	content []byte
	action  Action
}

func Run(req Request) (*Report, error) {
	if req.Target == "" {
		return nil, errors.New("install: target directory is required")
	}
	if req.Source == nil {
		return nil, errors.New("install: catalog filesystem is required")
	}
	report := &Report{}
	root, err := os.OpenRoot(req.Target)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return report, err
	}
	if root != nil {
		defer root.Close()
	}

	planned := map[string]*plannedFile{}
	var order []string
	add := func(adapter harness.Adapter, files []harness.File, unchanged bool) error {
		for _, file := range files {
			if existing, ok := planned[file.Path]; ok {
				if !bytes.Equal(existing.file.Content, file.Content) {
					return fmt.Errorf("install: conflicting plans for %s", file.Path)
				}
				existing.harnesses = appendUnique(existing.harnesses, adapter.ID())
				continue
			}
			planned[file.Path] = &plannedFile{file, []string{adapter.ID()}, unchanged}
			order = append(order, file.Path)
		}
		return nil
	}

	selected := map[string]harness.Adapter{}
	var adapters []harness.Adapter
	for _, adapter := range req.Adapters {
		selected[adapter.ID()] = adapter
		adapters = append(adapters, adapter)
		if !adapter.SupportsSkills() && len(req.Skills) > 0 {
			report.Warnings = append(report.Warnings,
				fmt.Sprintf("%s does not support skills; skipped %d skill(s)", adapter.Name(), len(req.Skills)))
			continue
		}
		if len(req.Skills) == 0 {
			continue
		}
		files, err := adapter.PlanSkills(req.Target, req.Skills, req.Source)
		if err != nil {
			return report, err
		}
		if err := add(adapter, files, false); err != nil {
			return report, err
		}
	}

	var installed []InstalledItem
	catalogMCPs := map[string]models.MCP{}
	if req.Prune && root != nil {
		cat, err := Load(req.Source)
		if err != nil {
			return report, err
		}
		for _, mcp := range cat.MCPs() {
			catalogMCPs[mcp.Slug] = mcp
		}
		for _, adapter := range harness.All() {
			if selected[adapter.ID()] == nil {
				adapters = append(adapters, adapter)
			}
		}
		installed, err = discover(cat, req.Target, root, adapters)
		if err != nil {
			return report, err
		}
	}

	var removals []Change
	deletions := map[string]fileOperation{}
	remove := func(change Change, before []byte) {
		deletions[change.Path] = fileOperation{path: change.Path, before: before, action: ActionRemove}
		removals = append(removals, change)
	}
	mcpItems := map[string][]InstalledItem{}
	for _, item := range installed {
		if item.Kind == KindMCP {
			mcpItems[item.Harness] = append(mcpItems[item.Harness], item)
			continue
		}
		if selected[item.Harness] != nil && containsSkill(req.Skills, item.ID) {
			continue
		}
		if path := modifiedPath(item); !req.Force && path != "" {
			warnModified(report, item, path)
			continue
		}
		for _, file := range item.Files {
			if planned[file.Path] != nil || file.Status == Missing {
				continue
			}
			remove(Change{ActionRemove, file.Path, item.ID, []string{item.Harness}, "skills/" + item.ID}, file.current)
		}
	}

	var conflicts []string
	configBefore := map[string][]byte{}
	for _, adapter := range adapters {
		var keep []models.MCP
		if selected[adapter.ID()] != nil {
			keep = req.MCPs
		}
		if noted, ok := adapter.(harness.MCPConfigReporter); ok && len(keep) > 0 && noted.MCPConfigNote() != "" {
			report.Warnings = append(report.Warnings, fmt.Sprintf("%s: %s", adapter.Name(), noted.MCPConfigNote()))
			continue
		}
		items := mcpItems[adapter.ID()]
		if !req.Prune {
			items, err = inspectMCPs(req.Target, root, adapter, keep, req.Source)
			if err != nil {
				return report, err
			}
		}
		var drop []models.MCP
		var dropChanges []Change
		matching := 0
		for _, item := range items {
			for _, file := range item.Files {
				configBefore[file.Path] = file.current
			}
			path := modifiedPath(item)
			if containsMCP(keep, item.ID) {
				if path == "" {
					matching++
				} else if !req.Force {
					conflicts = appendUnique(conflicts, path)
					report.Changes = append(report.Changes, Change{ActionConflict, path, item.ID, []string{item.Harness}, "mcps/" + item.ID})
				}
				continue
			}
			if path != "" && !req.Force {
				warnModified(report, item, path)
				continue
			}
			mcp := catalogMCPs[item.ID]
			drop = append(drop, mcp)
			for _, file := range item.Files {
				dropChanges = append(dropChanges, Change{ActionRemove, file.Path, mcp.ID, []string{item.Harness}, mcp.Dir})
			}
		}

		if len(drop) == 0 {
			if len(keep) == 0 {
				continue
			}
			files, err := adapter.PlanMCPs(req.Target, keep, req.Source)
			if err != nil {
				return report, err
			}
			if err := add(adapter, files, matching == len(keep)); err != nil {
				return report, err
			}
			continue
		}

		remover := adapter.(harness.MCPRemover)
		rewrites, deletes, err := remover.PlanMCPRemoval(req.Target, keep, drop, req.Source)
		if err != nil {
			return report, err
		}
		if err := add(adapter, rewrites, false); err != nil {
			return report, err
		}
		blocked := map[string]bool{}
		if !req.Force && len(deletes) > 0 {
			baseline, _, err := remover.PlanMCPRemoval(req.Target, nil, nil, req.Source)
			if err != nil {
				return report, err
			}
			for _, file := range baseline {
				if slices.Contains(deletes, file.Path) && !sameConfig(configBefore[file.Path], file.Content) {
					blocked[file.Path] = true
				}
			}
		}
		for _, change := range dropChanges {
			switch {
			case blocked[change.Path]:
				report.Warnings = append(report.Warnings, fmt.Sprintf("kept modified mcp %s: %s", change.Item, change.Path))
			case slices.Contains(deletes, change.Path):
				remove(change, configBefore[change.Path])
			default:
				removals = append(removals, change)
			}
		}
	}

	var writes []fileOperation
	for _, path := range order {
		plan := planned[path]
		current, err := readProjectFile(root, path)
		if before, ok := configBefore[path]; ok && (err != nil || !bytes.Equal(current, before)) {
			return report, changedDuringInstall(path)
		}
		var action Action
		switch {
		case errors.Is(err, fs.ErrNotExist):
			action = ActionCreate
		case err != nil:
			return report, fmt.Errorf("install: read %s: %w", path, err)
		case slices.Contains(conflicts, path):
			continue
		case plan.unchanged || bytes.Equal(current, plan.file.Content):
			action = ActionKeep
		case plan.file.Merge:
			action = ActionMerge
		case req.Force:
			action = ActionUpdate
		default:
			action = ActionConflict
			conflicts = append(conflicts, path)
		}
		report.Changes = append(report.Changes, Change{
			Action: action, Path: path, Harnesses: plan.harnesses, Source: plan.file.Source,
		})
		if action == ActionCreate || action == ActionMerge || action == ActionUpdate {
			writes = append(writes, fileOperation{path, current, plan.file.Content, action})
		}
	}
	if len(conflicts) > 0 {
		return report, fmt.Errorf("install: refusing to overwrite %d modified file(s) without --force: %s",
			len(conflicts), strings.Join(conflicts, ", "))
	}

	removals = sortedRemovals(removals)
	report.Changes = append(report.Changes, removals...)
	if req.DryRun || len(writes)+len(deletions) == 0 {
		return report, nil
	}
	if root == nil {
		if err := os.MkdirAll(req.Target, 0o755); err != nil {
			return report, err
		}
		root, err = os.OpenRoot(req.Target)
		if err != nil {
			return report, err
		}
		defer root.Close()
	}
	for _, op := range writes {
		if err := applyOperation(root, op); err != nil {
			return report, err
		}
	}
	for _, change := range removals {
		op, ok := deletions[change.Path]
		if !ok {
			continue
		}
		if err := applyOperation(root, op); err != nil {
			return report, err
		}
		delete(deletions, op.path)
	}
	return report, nil
}

func applyOperation(root *os.Root, op fileOperation) error {
	current, err := readProjectFile(root, op.path)
	missing := errors.Is(err, fs.ErrNotExist)
	if err != nil && !missing {
		return fmt.Errorf("install: read %s: %w", op.path, err)
	}
	if op.action == ActionRemove && missing {
		return nil
	}
	if (op.action == ActionCreate && !missing) ||
		(op.action != ActionCreate && (missing || !bytes.Equal(current, op.before))) {
		return changedDuringInstall(op.path)
	}
	path := filepath.FromSlash(op.path)
	if op.action == ActionRemove {
		if err := root.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("install: remove %s: %w", op.path, err)
		}
		for dir := filepath.Dir(path); dir != "."; dir = filepath.Dir(dir) {
			if err := root.Remove(dir); err != nil {
				break
			}
		}
		return nil
	}
	if err := root.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("install: create directory for %s: %w", op.path, err)
	}
	if err := root.WriteFile(path, op.content, 0o644); err != nil {
		return fmt.Errorf("install: write %s: %w", op.path, err)
	}
	return nil
}

func changedDuringInstall(path string) error {
	return fmt.Errorf("install: %s changed while applying the plan; retry the command", path)
}

func modifiedPath(item InstalledItem) string {
	for _, file := range item.Files {
		if file.Status == Modified {
			return file.Path
		}
	}
	return ""
}

func warnModified(report *Report, item InstalledItem, path string) {
	report.Warnings = append(report.Warnings, fmt.Sprintf("kept modified %s %s: %s", item.Kind, item.ID, path))
}

func containsSkill(skills []models.Skill, id string) bool {
	for _, skill := range skills {
		if skill.ID == id {
			return true
		}
	}
	return false
}

func containsMCP(mcps []models.MCP, id string) bool {
	for _, mcp := range mcps {
		if mcp.Slug == id {
			return true
		}
	}
	return false
}

func sortedRemovals(changes []Change) []Change {
	sort.SliceStable(changes, func(i, j int) bool {
		if changes[i].Path != changes[j].Path {
			return changes[i].Path < changes[j].Path
		}
		return changes[i].Item < changes[j].Item
	})
	unique := changes[:0]
	for _, change := range changes {
		if last := len(unique) - 1; last >= 0 && unique[last].Path == change.Path && unique[last].Item == change.Item {
			unique[last].Harnesses = appendUnique(unique[last].Harnesses, change.Harnesses[0])
			continue
		}
		unique = append(unique, change)
	}
	return unique
}

func appendUnique(values []string, value string) []string {
	if slices.Contains(values, value) {
		return values
	}
	return append(values, value)
}
