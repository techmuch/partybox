package topics

import (
	"strings"
	"testing"
)

func TestCatalogIntegrity(t *testing.T) {
	all := Catalog()
	if len(all) < 80 {
		t.Fatalf("expected at least 80 original grids, got %d", len(all))
	}

	seenIDs := make(map[string]bool, len(all))
	for _, g := range all {
		if g.ID == "" || g.Category == "" || g.Pack == "" || g.PackLabel == "" {
			t.Fatalf("grid missing metadata: %+v", g)
		}
		if seenIDs[g.ID] {
			t.Fatalf("duplicate grid ID: %s", g.ID)
		}
		seenIDs[g.ID] = true

		seenWords := make(map[string]bool, 16)
		for i, w := range g.Words {
			trimmed := strings.TrimSpace(w)
			if trimmed == "" {
				t.Fatalf("grid %s cell %d is empty", g.ID, i)
			}
			if len(trimmed) > 22 {
				t.Fatalf("grid %s cell %d %q exceeds TV legibility cap (22 chars)", g.ID, i, trimmed)
			}
			key := strings.ToLower(trimmed)
			if seenWords[key] {
				t.Fatalf("grid %s has duplicate word %q", g.ID, trimmed)
			}
			seenWords[key] = true
		}
	}
}

func TestPacksAndFiltering(t *testing.T) {
	packs := Packs()
	if len(packs) != 4 {
		t.Fatalf("expected 4 packs, got %d", len(packs))
	}
	total := 0
	for _, p := range packs {
		if p.Count != 20 {
			t.Fatalf("pack %s expected 20 grids, got %d", p.ID, p.Count)
		}
		total += p.Count
		filtered := FilterByPacks([]string{p.ID})
		if len(filtered) != p.Count {
			t.Fatalf("FilterByPacks(%s) = %d, want %d", p.ID, len(filtered), p.Count)
		}
	}
	if total != len(Catalog()) {
		t.Fatalf("pack count sum %d != catalog %d", total, len(Catalog()))
	}
	if got := len(FilterByPacks(nil)); got != len(Catalog()) {
		t.Fatalf("FilterByPacks(nil) = %d, want %d", got, len(Catalog()))
	}
	if got := len(FilterByPacks([]string{"nonexistent"})); got != len(Catalog()) {
		t.Fatalf("FilterByPacks(unknown) should fallback to full catalog, got %d", got)
	}
}
