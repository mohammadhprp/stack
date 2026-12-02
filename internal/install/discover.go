package install

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"

	"github.com/mohammadhprp/stack/internal/harness"
	"github.com/mohammadhprp/stack/internal/models"
)

type Status string

const (
	OK       Status = "ok"
	Modified Status = "modified"
	Missing  Status = "missing"

	KindSkill = "skill"
	KindMCP   = "mcp"
)

type InstalledItem struct {
	Harness string
	Kind    string
	ID      string
	Files   []InstalledFile
}

type InstalledFile struct {
	Path    string
	Status  Status
	current []byte
}

func Discover(cat *Catalog, target string) ([]InstalledItem, error) {
	root, err := os.OpenRoot(target)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return discover(cat, target, root, harness.All())
}

func discover(cat *Catalog, target string, root *os.Root, adapters []harness.Adapter) ([]InstalledItem, error) {
	if root == nil {
		return nil, nil
	}
	var items []InstalledItem
	var problems []error
	for _, adapter := range adapters {
		if adapter.SupportsSkills() {
			for _, skill := range cat.Skills() {
				files, err := adapter.PlanSkills(target, []models.Skill{skill}, cat.FS())
				if err != nil {
					problems = append(problems, err)
					continue
				}
				item := InstalledItem{Harness: adapter.ID(), Kind: KindSkill, ID: skill.ID}
				present := false
				for _, file := range files {
					current, err := readProjectFile(root, file.Path)
					status := OK
					switch {
					case errors.Is(err, fs.ErrNotExist):
						status = Missing
					case err != nil:
						problems = append(problems, err)
						continue
					case !bytes.Equal(current, file.Content):
						status = Modified
					}
					present = present || status != Missing
					item.Files = append(item.Files, InstalledFile{file.Path, status, current})
				}
				if present {
					items = append(items, item)
				}
			}
		}
		mcps, err := inspectMCPs(target, root, adapter, cat.MCPs(), cat.FS())
		items = append(items, mcps...)
		if err != nil {
			problems = append(problems, err)
		}
	}
	return items, errors.Join(problems...)
}

func inspectMCPs(target string, root *os.Root, adapter harness.Adapter, mcps []models.MCP, source fs.FS) ([]InstalledItem, error) {
	remover, ok := adapter.(harness.MCPRemover)
	if !ok || root == nil || len(mcps) == 0 {
		return nil, nil
	}
	// A no-op reconciliation normalizes the current config using the same
	// encoder as the install and removal plans.
	baseline, _, err := remover.PlanMCPRemoval(target, nil, nil, source)
	if err != nil || len(baseline) == 0 {
		return nil, err
	}
	before := make(map[string][]byte, len(baseline))
	for _, file := range baseline {
		current, err := readProjectFile(root, file.Path)
		if err != nil {
			return nil, err
		}
		before[file.Path] = current
	}

	var items []InstalledItem
	for _, mcp := range mcps {
		single := []models.MCP{mcp}
		without, _, err := remover.PlanMCPRemoval(target, nil, single, source)
		if err != nil {
			return nil, err
		}
		if sameConfigPlan(baseline, without) {
			continue
		}
		with, err := adapter.PlanMCPs(target, single, source)
		if err != nil {
			return nil, err
		}
		item := InstalledItem{Harness: adapter.ID(), Kind: KindMCP, ID: mcp.Slug}
		for _, file := range baseline {
			status := Modified
			if slices.ContainsFunc(with, func(f harness.File) bool {
				return f.Path == file.Path && sameConfig(f.Content, file.Content)
			}) {
				status = OK
			}
			item.Files = append(item.Files, InstalledFile{file.Path, status, before[file.Path]})
		}
		items = append(items, item)
	}
	return items, nil
}

func sameConfigPlan(a, b []harness.File) bool {
	return slices.EqualFunc(a, b, func(a, b harness.File) bool {
		return a.Path == b.Path && sameConfig(a.Content, b.Content)
	})
}

func sameConfig(a, b []byte) bool {
	if bytes.Equal(a, b) {
		return true
	}
	var left, right any
	// JSON raw messages can retain object key order; TOML plans already have
	// stable ordering from the encoder.
	return json.Unmarshal(a, &left) == nil && json.Unmarshal(b, &right) == nil && reflect.DeepEqual(left, right)
}

func readProjectFile(root *os.Root, name string) ([]byte, error) {
	path := filepath.FromSlash(name)
	if !filepath.IsLocal(path) || filepath.Clean(path) == "." {
		return nil, fmt.Errorf("invalid project path %q", name)
	}
	if root == nil {
		return nil, fs.ErrNotExist
	}
	info, err := root.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", name)
	}
	return root.ReadFile(path)
}
