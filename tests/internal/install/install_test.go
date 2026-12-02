package install_test

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/mohammadhprp/stack/internal/harness"
	"github.com/mohammadhprp/stack/internal/install"
	"github.com/mohammadhprp/stack/internal/models"
)

func loadCatalog(t *testing.T) *install.Catalog {
	t.Helper()
	cat, err := install.Load(os.DirFS("../../../framework"))
	if err != nil {
		t.Fatalf("install.Load: %v", err)
	}
	return cat
}

func opencodeAdapter(t *testing.T) harness.Adapter {
	t.Helper()
	adapter, ok := harness.Get("opencode")
	if !ok {
		t.Fatal("opencode adapter not registered")
	}
	return adapter
}

func readJSON(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	return out
}

func TestRunInstallsOpenCode(t *testing.T) {
	cat := loadCatalog(t)
	skill, _ := cat.Skill("commit")
	mcp, _ := cat.MCP("playwright-mcp")
	dir := t.TempDir()

	if _, err := install.Run(install.Request{
		Target:   dir,
		Adapters: []harness.Adapter{opencodeAdapter(t)},
		Skills:   []models.Skill{skill},
		MCPs:     []models.MCP{mcp},
		Source:   cat.FS(),
	}); err != nil {
		t.Fatalf("Run: %v", err)
	}

	for _, rel := range []string{
		".opencode/skills/commit/SKILL.md",
		".opencode/skills/commit/examples.md",
		"opencode.json",
	} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel))); err != nil {
			t.Errorf("expected %s: %v", rel, err)
		}
	}

	config := readJSON(t, filepath.Join(dir, "opencode.json"))
	mcpSection, ok := config["mcp"].(map[string]any)
	if !ok {
		t.Fatalf("opencode.json has no mcp section: %v", config)
	}
	if _, ok := mcpSection["playwright"]; !ok {
		t.Errorf("mcp section missing the canonical server key: %v", mcpSection)
	}

	mustNotExist(t, filepath.Join(dir, ".stack-lock.json"))

	second, err := install.Run(install.Request{
		Target:   dir,
		Adapters: []harness.Adapter{opencodeAdapter(t)},
		Skills:   []models.Skill{skill},
		MCPs:     []models.MCP{mcp},
		Source:   cat.FS(),
	})
	if err != nil {
		t.Fatalf("second Run: %v", err)
	}
	for _, change := range second.Changes {
		if change.Action != install.ActionKeep {
			t.Errorf("re-run changed %s: %s", change.Path, change.Action)
		}
	}
}

func TestRunDryRunWritesNothing(t *testing.T) {
	cat := loadCatalog(t)
	skill, _ := cat.Skill("commit")
	dir := t.TempDir()

	report, err := install.Run(install.Request{
		Target:   dir,
		Adapters: []harness.Adapter{opencodeAdapter(t)},
		Skills:   []models.Skill{skill},
		Source:   cat.FS(),
		DryRun:   true,
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(report.Changes) == 0 {
		t.Fatal("dry run produced no plan")
	}
	assertEmptyDir(t, dir)
}

func TestRunRefusesUserModifiedFileThenForce(t *testing.T) {
	cat := loadCatalog(t)
	skill, _ := cat.Skill("commit")
	dir := t.TempDir()
	req := install.Request{
		Target:   dir,
		Adapters: []harness.Adapter{opencodeAdapter(t)},
		Skills:   []models.Skill{skill},
		Source:   cat.FS(),
	}
	if _, err := install.Run(req); err != nil {
		t.Fatalf("first Run: %v", err)
	}

	dest := filepath.Join(dir, ".opencode", "skills", "commit", "SKILL.md")
	original, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dest, []byte("user edit\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	report, err := install.Run(req)
	if err == nil {
		t.Fatal("expected a refusal for a user-modified file")
	}
	var sawConflict bool
	for _, change := range report.Changes {
		if change.Action == install.ActionConflict && change.Path == ".opencode/skills/commit/SKILL.md" {
			sawConflict = true
		}
	}
	if !sawConflict {
		t.Error("report did not include a conflict change")
	}
	if got, err := os.ReadFile(dest); err != nil || string(got) != "user edit\n" {
		t.Fatalf("refused install changed %s: %q, %v", dest, got, err)
	}
	mustNotExist(t, filepath.Join(dir, ".stack-lock.json"))

	req.Force = true
	if _, err := install.Run(req); err != nil {
		t.Fatalf("forced Run: %v", err)
	}
	restored, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if string(restored) != string(original) {
		t.Error("forced run did not restore the managed content")
	}
}

func TestRunMergesExistingConfigPreservingKeys(t *testing.T) {
	cat := loadCatalog(t)
	mcp, _ := cat.MCP("playwright-mcp")
	dir := t.TempDir()
	existing := `{
  "$schema": "https://opencode.ai/config.json",
  "theme": "opencode",
  "mcp": {
    "existing": { "type": "remote", "url": "https://example.com/mcp" }
  }
}`
	if err := os.WriteFile(filepath.Join(dir, "opencode.json"), []byte(existing), 0o644); err != nil {
		t.Fatal(err)
	}

	report, err := install.Run(install.Request{
		Target:   dir,
		Adapters: []harness.Adapter{opencodeAdapter(t)},
		MCPs:     []models.MCP{mcp},
		Source:   cat.FS(),
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if report.Changes[0].Action != install.ActionMerge {
		t.Errorf("first install into an existing config: got %s, want merge", report.Changes[0].Action)
	}

	config := readJSON(t, filepath.Join(dir, "opencode.json"))
	if config["theme"] != "opencode" {
		t.Errorf("unrelated key theme was dropped: %v", config["theme"])
	}
	if config["$schema"] != "https://opencode.ai/config.json" {
		t.Errorf("unrelated key $schema was dropped: %v", config["$schema"])
	}
	mcpSection := config["mcp"].(map[string]any)
	if _, ok := mcpSection["existing"]; !ok {
		t.Error("existing MCP entry was dropped")
	}
	if _, ok := mcpSection["playwright"]; !ok {
		t.Error("playwright MCP was not added")
	}
}

func TestRunProtectsModifiedMCPAndIgnoresLegacyLock(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "opencode.json")
	config := `{"theme":"dark","mcp":{"playwright":{"enabled":false}}}`
	legacy := filepath.Join(dir, ".stack-lock.json")
	for path, content := range map[string]string{path: config, legacy: "legacy data"} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	cat := loadCatalog(t)
	mcp, _ := cat.MCP("playwright-mcp")
	req := install.Request{
		Target: dir, Adapters: []harness.Adapter{opencodeAdapter(t)}, MCPs: []models.MCP{mcp}, Source: cat.FS(),
	}
	report, err := install.Run(req)
	if err == nil || len(report.Changes) != 1 || report.Changes[0].Action != install.ActionConflict {
		t.Fatalf("expected a conflict for the existing MCP: %+v, %v", report, err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != config {
		t.Fatalf("refused install changed config: %q, %v", got, err)
	}

	req.Force = true
	if _, err := install.Run(req); err != nil {
		t.Fatal(err)
	}
	root := readJSON(t, path)
	entry := root["mcp"].(map[string]any)["playwright"].(map[string]any)
	if root["theme"] != "dark" || entry["enabled"] != true {
		t.Errorf("forced install must update the MCP and preserve unrelated keys: %v", root)
	}
	if got, err := os.ReadFile(legacy); err != nil || string(got) != "legacy data" {
		t.Errorf("install changed the old lockfile: %q, %v", got, err)
	}
}

// testAdapter exercises engine behaviour without a real harness format.
type testAdapter struct {
	supportsSkills bool
	skillPlans     *int
}

func (a testAdapter) ID() string           { return "test" }
func (a testAdapter) Name() string         { return "Test Harness" }
func (a testAdapter) SupportsSkills() bool { return a.supportsSkills }

func (a testAdapter) PlanSkills(string, []models.Skill, fs.FS) ([]harness.File, error) {
	if a.skillPlans != nil {
		*a.skillPlans++
	}
	return nil, nil
}

func (a testAdapter) PlanMCPs(string, []models.MCP, fs.FS) ([]harness.File, error) {
	return []harness.File{{Path: "test.json", Content: []byte("{}\n"), Merge: true, Source: "mcps"}}, nil
}

func TestRunWarnsAndSkipsSkillsForUnsupportedHarness(t *testing.T) {
	cat := loadCatalog(t)
	skill, _ := cat.Skill("commit")
	mcp, _ := cat.MCP("playwright-mcp")
	dir := t.TempDir()
	skillPlans := 0

	report, err := install.Run(install.Request{
		Target:   dir,
		Adapters: []harness.Adapter{testAdapter{supportsSkills: false, skillPlans: &skillPlans}},
		Skills:   []models.Skill{skill},
		MCPs:     []models.MCP{mcp},
		Source:   cat.FS(),
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(report.Warnings) != 1 {
		t.Fatalf("warnings: got %d, want 1", len(report.Warnings))
	}
	if skillPlans != 0 {
		t.Errorf("PlanSkills called %d times for an unsupported harness", skillPlans)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "test.json")); err != nil || string(got) != "{}\n" {
		t.Errorf("MCP config: got %q, err %v", got, err)
	}
}

func TestRunWarnsForGlobalOnlyMCPHarness(t *testing.T) {
	cat := loadCatalog(t)
	mcp, _ := cat.MCP("playwright-mcp")
	adapter, ok := harness.Get("windsurf")
	if !ok {
		t.Fatal("windsurf adapter not registered")
	}
	dir := t.TempDir()

	report, err := install.Run(install.Request{
		Target:   dir,
		Adapters: []harness.Adapter{adapter},
		MCPs:     []models.MCP{mcp},
		Source:   cat.FS(),
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(report.Warnings) != 1 {
		t.Fatalf("warnings: got %d, want 1 (%v)", len(report.Warnings), report.Warnings)
	}
	if len(report.Changes) != 0 {
		t.Fatalf("windsurf planned files for a user-level-only MCP config: %v", report.Changes)
	}
	if _, err := os.Stat(filepath.Join(dir, ".devin")); !os.IsNotExist(err) {
		t.Error(".devin must not be written for windsurf")
	}
	if _, err := os.Stat(filepath.Join(dir, ".windsurf")); !os.IsNotExist(err) {
		t.Error("windsurf must not write a project-level MCP file")
	}
}

func TestRunSharesAgentsSkillsAcrossCodexCursorAmp(t *testing.T) {
	cat := loadCatalog(t)
	skill, _ := cat.Skill("commit")
	dir := t.TempDir()

	var adapters []harness.Adapter
	for _, id := range []string{"codex", "cursor", "amp"} {
		adapter, ok := harness.Get(id)
		if !ok {
			t.Fatalf("harness %q not registered", id)
		}
		adapters = append(adapters, adapter)
	}

	report, err := install.Run(install.Request{
		Target:   dir,
		Adapters: adapters,
		Skills:   []models.Skill{skill},
		Source:   cat.FS(),
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(report.Changes) != 2 {
		t.Fatalf("shared .agents/skills should plan one copy (2 files): got %d changes: %+v", len(report.Changes), report.Changes)
	}
	for _, change := range report.Changes {
		if len(change.Harnesses) != 3 {
			t.Errorf("%s is shared by %v, want three harnesses", change.Path, change.Harnesses)
		}
	}
}

func assertEmptyDir(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		names := make([]string, 0, len(entries))
		for _, entry := range entries {
			names = append(names, entry.Name())
		}
		t.Fatalf("dry run wrote files: %v", names)
	}
}
