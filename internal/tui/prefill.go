package tui

import "github.com/mohammadhprp/stack/internal/install"

type selection struct {
	harnesses map[string]bool
	skills    map[string]bool
	mcps      map[string]bool
}

func prefill(cat *install.Catalog, target string) selection {
	sel := selection{
		harnesses: map[string]bool{},
		skills:    map[string]bool{},
		mcps:      map[string]bool{},
	}
	items, _ := install.Discover(cat, target)
	for _, item := range items {
		sel.harnesses[item.Harness] = true
		switch item.Kind {
		case install.KindSkill:
			sel.skills[item.ID] = true
		case install.KindMCP:
			sel.mcps[item.ID] = true
		}
	}
	return sel
}
