package install_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mohammadhprp/stack/internal/harness"
	"github.com/mohammadhprp/stack/internal/install"
	"github.com/mohammadhprp/stack/internal/models"
)

func runInstall(t *testing.T, dir string, harnessIDs, skillIDs, mcpSlugs []string, prune, force, dryRun bool) *install.Report {
	t.Helper()
	cat := loadCatalog(t)

	var adapters []harness.Adapter
	for _, id := range harnessIDs {
		adapter, ok := harness.Get(id)
		if !ok {
			t.Fatalf("harness %q not registered", id)
		}
		adapters = append(adapters, adapter)
	}
	var skills []models.Skill
	for _, id := range skillIDs {
		skill, ok := cat.Skill(id)
		if !ok {
			t.Fatalf("skill %q not found", id)
		}
		skills = append(skills, skill)
	}
	var mcps []models.MCP
	for _, slug := range mcpSlugs {
		mcp, ok := cat.MCP(slug)
		if !ok {
			t.Fatalf("mcp %q not found", slug)
		}
		mcps = append(mcps, mcp)
	}

	report, err := install.Run(install.Request{
		Target:   dir,
		Adapters: adapters,
		Skills:   skills,
		MCPs:     mcps,
		Source:   cat.FS(),
		Prune:    prune,
		Force:    force,
		DryRun:   dryRun,
	})
	if err != nil {
		t.Fatalf("install.Run: %v", err)
	}
	return report
}

func hasRemove(report *install.Report) bool {
	for _, c := range report.Changes {
		if c.Action == install.ActionRemove {
			return true
		}
	}
	return false
}

func hasRemovePath(report *install.Report, path string) bool {
	for _, c := range report.Changes {
		if c.Action == install.ActionRemove && c.Path == path {
			return true
		}
	}
	return false
}

func hasWarning(report *install.Report, substr string) bool {
	for _, w := range report.Warnings {
		if strings.Contains(w, substr) {
			return true
		}
	}
	return false
}

func mustExist(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); err != nil {
		t.Errorf("%s should exist: %v", path, err)
	}
}

func mustNotExist(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("%s should be removed", path)
	}
}

func TestRunPruneRemovesDeselectedItems(t *testing.T) {
	dir := t.TempDir()
	runInstall(t, dir, []string{"claude", "codex"}, []string{"commit", "adhd"}, []string{"playwright-mcp"}, false, false, false)

	report := runInstall(t, dir, []string{"claude"}, []string{"commit"}, nil, true, false, false)
	if !hasRemove(report) {
		t.Error("prune reported no removals")
	}

	for _, rel := range []string{".codex/config.toml", ".mcp.json", ".agents/skills", ".claude/skills/adhd"} {
		mustNotExist(t, filepath.Join(dir, filepath.FromSlash(rel)))
	}
	mustExist(t, filepath.Join(dir, ".claude", "skills", "commit", "SKILL.md"))
	mustExist(t, filepath.Join(dir, ".claude", "skills", "commit", "examples.md"))

	mustNotExist(t, filepath.Join(dir, ".stack-lock.json"))
}

func TestRunWithoutPruneKeepsDeselectedItems(t *testing.T) {
	dir := t.TempDir()
	runInstall(t, dir, []string{"claude", "codex"}, []string{"commit"}, nil, false, false, false)

	report := runInstall(t, dir, []string{"claude"}, []string{"commit"}, nil, false, false, false)
	if hasRemove(report) {
		t.Error("without --prune nothing may be removed")
	}
	mustExist(t, filepath.Join(dir, ".agents", "skills", "commit", "SKILL.md"))

}

func TestRunPruneKeepsModifiedItemWholeThenForce(t *testing.T) {
	dir := t.TempDir()
	runInstall(t, dir, []string{"claude"}, []string{"commit"}, nil, false, false, false)
	skillDir := filepath.Join(dir, ".claude", "skills", "commit")
	skillFile := filepath.Join(skillDir, "SKILL.md")
	if err := os.WriteFile(skillFile, []byte("user edit\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	report := runInstall(t, dir, []string{"claude"}, nil, []string{"playwright-mcp"}, true, false, false)
	if !hasWarning(report, "kept modified skill commit") {
		t.Errorf("expected a warning naming the item and file, got %v", report.Warnings)
	}
	if hasRemovePath(report, ".claude/skills/commit/SKILL.md") || hasRemovePath(report, ".claude/skills/commit/examples.md") {
		t.Error("a modified item must be kept whole; no file may be planned for removal")
	}
	mustExist(t, skillFile)
	mustExist(t, filepath.Join(skillDir, "examples.md"))

	runInstall(t, dir, []string{"claude"}, nil, []string{"playwright-mcp"}, true, true, false)
	mustNotExist(t, skillDir)
}

func TestRunPruneRemovesUnchangedButKeepsModifiedItem(t *testing.T) {
	dir := t.TempDir()
	runInstall(t, dir, []string{"claude"}, []string{"commit", "adhd"}, nil, false, false, false)
	whySkill := filepath.Join(dir, ".claude", "skills", "adhd", "SKILL.md")
	if err := os.WriteFile(whySkill, []byte("user edit\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	runInstall(t, dir, []string{"claude"}, nil, []string{"playwright-mcp"}, true, false, false)

	mustNotExist(t, filepath.Join(dir, ".claude", "skills", "commit"))
	mustExist(t, whySkill)
	mustExist(t, filepath.Join(dir, ".claude", "skills", "adhd", "examples.md"))

}

func TestRunPruneKeepsModifiedEmptiedConfig(t *testing.T) {
	dir := t.TempDir()
	runInstall(t, dir, []string{"codex"}, nil, []string{"playwright-mcp"}, false, false, false)
	configPath := filepath.Join(dir, ".codex", "config.toml")
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configPath, append(data, []byte("# user note\n")...), 0o644); err != nil {
		t.Fatal(err)
	}

	report := runInstall(t, dir, []string{"codex"}, []string{"commit"}, nil, true, false, false)
	mustExist(t, configPath)
	if !hasWarning(report, "kept modified mcp") {
		t.Errorf("expected an mcp kept-modified warning, got %v", report.Warnings)
	}
	if got, err := os.ReadFile(configPath); err != nil || string(got) != string(data)+"# user note\n" {
		t.Errorf("prune changed the edited config: %q, %v", got, err)
	}
}

func TestRunPruneMCPPreservesOtherKeysAndServers(t *testing.T) {
	dir := t.TempDir()
	runInstall(t, dir, []string{"claude"}, nil, []string{"playwright-mcp"}, false, false, false)

	seeded := `{
  "theme": "dark",
  "mcpServers": {
    "keepme": { "command": "echo" },
    "playwright": { "command": "npx", "args": ["@playwright/mcp@latest"] }
  }
}`
	configPath := filepath.Join(dir, ".mcp.json")
	if err := os.WriteFile(configPath, []byte(seeded), 0o644); err != nil {
		t.Fatal(err)
	}

	runInstall(t, dir, []string{"claude"}, nil, []string{"supabase-mcp"}, true, false, false)

	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	var root map[string]any
	if err := json.Unmarshal(data, &root); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if root["theme"] != "dark" {
		t.Errorf("unrelated key theme was dropped: %v", root["theme"])
	}
	server := root["mcpServers"].(map[string]any)
	if _, ok := server["keepme"]; !ok {
		t.Error("unrelated mcp entry keepme was dropped")
	}
	if _, ok := server["playwright"]; ok {
		t.Error("playwright should have been removed")
	}
	if _, ok := server["supabase"]; !ok {
		t.Error("selected supabase entry was dropped")
	}
}

func TestRunPruneMCPEmptiedConfigDeleted(t *testing.T) {
	dir := t.TempDir()
	runInstall(t, dir, []string{"codex"}, nil, []string{"playwright-mcp"}, false, false, false)

	runInstall(t, dir, []string{"codex"}, []string{"commit"}, nil, true, false, false)

	mustNotExist(t, filepath.Join(dir, ".codex", "config.toml"))
	mustNotExist(t, filepath.Join(dir, ".codex"))
	mustExist(t, filepath.Join(dir, ".agents", "skills", "commit", "SKILL.md"))
}

func TestRunPruneKeepsModifiedMCPAlongsideRemovedEntry(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".mcp.json")
	data := `{"mcpServers":{
		"playwright":{"args":["@playwright/mcp@latest"],"command":"npx"},
		"supabase":{"type":"http","url":"https://example.com/custom"},
		"custom":{"command":"echo"}
	}}`
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}

	report := runInstall(t, dir, []string{"claude"}, []string{"commit"}, nil, true, false, false)
	if !hasWarning(report, "kept modified mcp supabase-mcp") {
		t.Errorf("expected a warning for the modified entry: %v", report.Warnings)
	}
	servers := readJSON(t, path)["mcpServers"].(map[string]any)
	if _, ok := servers["playwright"]; ok || len(servers) != 2 {
		t.Fatalf("unexpected servers after prune: %v", servers)
	}
	if got := servers["supabase"].(map[string]any)["url"]; got != "https://example.com/custom" {
		t.Errorf("modified server URL was changed: %v", got)
	}

	runInstall(t, dir, []string{"claude"}, []string{"commit"}, nil, true, true, false)
	servers = readJSON(t, path)["mcpServers"].(map[string]any)
	if len(servers) != 1 || servers["custom"] == nil {
		t.Errorf("forced prune should leave only the non-catalog entry: %v", servers)
	}
}

func TestRunPruneSharedAgentsSkillsKeepsNeeded(t *testing.T) {
	dir := t.TempDir()
	runInstall(t, dir, []string{"codex", "amp"}, []string{"commit", "adhd"}, nil, false, false, false)

	runInstall(t, dir, []string{"codex"}, []string{"commit"}, nil, true, false, false)

	mustExist(t, filepath.Join(dir, ".agents", "skills", "commit", "SKILL.md"))
	mustNotExist(t, filepath.Join(dir, ".agents", "skills", "adhd"))
}

func TestRunPruneNeverDeletesOutsideTarget(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "project")
	if err := os.MkdirAll(filepath.Join(dir, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(base, "outside")
	runInstall(t, outside, []string{"claude"}, []string{"commit"}, nil, false, false, false)
	if err := os.Symlink(filepath.Join(outside, ".claude", "skills"), filepath.Join(dir, ".claude", "skills")); err != nil {
		t.Fatal(err)
	}
	cat := loadCatalog(t)
	if _, err := install.Run(install.Request{Target: dir, Source: cat.FS(), Prune: true, Force: true}); err == nil {
		t.Fatal("expected prune to refuse a path outside the target")
	}
	mustExist(t, filepath.Join(outside, ".claude", "skills", "commit", "SKILL.md"))
}

func TestRunPruneThenReinstallRecreates(t *testing.T) {
	dir := t.TempDir()
	runInstall(t, dir, []string{"claude"}, []string{"commit", "adhd"}, nil, false, false, false)
	runInstall(t, dir, []string{"claude"}, []string{"commit"}, nil, true, false, false)
	runInstall(t, dir, []string{"claude"}, []string{"commit", "adhd"}, nil, true, false, false)

	mustExist(t, filepath.Join(dir, ".claude", "skills", "adhd", "SKILL.md"))
	mustExist(t, filepath.Join(dir, ".claude", "skills", "commit", "SKILL.md"))
}

func TestRunPruneDryRunWritesNothing(t *testing.T) {
	dir := t.TempDir()
	runInstall(t, dir, []string{"claude"}, []string{"commit"}, nil, false, false, false)

	report := runInstall(t, dir, []string{"claude"}, nil, []string{"playwright-mcp"}, true, false, true)
	if !hasRemove(report) {
		t.Error("dry-run prune should still report removals")
	}
	mustExist(t, filepath.Join(dir, ".claude", "skills", "commit", "SKILL.md"))
	mustNotExist(t, filepath.Join(dir, ".mcp.json"))
	mustNotExist(t, filepath.Join(dir, ".stack-lock.json"))
}
