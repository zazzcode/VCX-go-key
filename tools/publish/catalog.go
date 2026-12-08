// key-only: tools/publish/catalog.go

package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// catalogEntry holds the fields of a catalog/catalog.json entry needed to render the published README weakness list.
type catalogEntry struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	CWE    string `json:"cwe"`
	Class  string `json:"class,omitempty"`
}

// weaknessGroup is one aggregated line of the published README list: class name, CWE, and active scenario count.
type weaknessGroup struct {
	Class string
	CWE   string
	Count int
}

const emptyWeaknessesText = "No weaknesses are written in code yet. This version holds the foundation only; deliberate weaknesses follow in later updates."

// readCatalog reads catalog/catalog.json under repoRoot if present. When catalog/catalog.json does not exist, it
// returns nil, nil (treated as an empty catalogue).
func readCatalog(ctx context.Context, repoRoot string) ([]catalogEntry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	p := filepath.Join(repoRoot, "catalog", "catalog.json")
	data, err := os.ReadFile(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("read %s: %w", p, err)
	}
	var entries []catalogEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("parse %s: %w", p, err)
	}
	return entries, nil
}

// groupWeaknesses aggregates active catalogue entries by (class, CWE), skipping retired / non-active entries and
// returning groups sorted deterministically by class then CWE.
func groupWeaknesses(entries []catalogEntry) ([]weaknessGroup, error) {
	type key struct{ class, cwe string }
	counts := map[key]int{}
	for i, e := range entries {
		if e.Status != "active" {
			continue
		}
		cls := strings.TrimSpace(e.Class)
		if cls == "" {
			prefix, _, ok := strings.Cut(e.ID, "-")
			if !ok || prefix == "" {
				return nil, fmt.Errorf("catalog entry %d (%q): cannot determine weakness class from id", i, e.ID)
			}
			var found bool
			cls, found = familyClasses[strings.ToUpper(prefix)]
			if !found {
				cls = strings.ToUpper(prefix)
			}
		}
		cwe := strings.TrimSpace(e.CWE)
		if cwe == "" {
			return nil, fmt.Errorf("catalog entry %d (%q): active entry has empty cwe", i, e.ID)
		}
		counts[key{cls, cwe}]++
	}
	groups := make([]weaknessGroup, 0, len(counts))
	for k, n := range counts {
		groups = append(groups, weaknessGroup{Class: k.class, CWE: k.cwe, Count: n})
	}
	slices.SortFunc(groups, func(a, b weaknessGroup) int {
		if c := cmp.Compare(a.Class, b.Class); c != 0 {
			return c
		}
		return cmp.Compare(a.CWE, b.CWE)
	})
	return groups, nil
}

// renderWeaknessesList produces the Markdown block inserted at ReadmeWeaknessesMarker in application/README.md.
// No scenario ID, file, function, or route is emitted (000a D-18).
func renderWeaknessesList(entries []catalogEntry) (string, error) {
	groups, err := groupWeaknesses(entries)
	if err != nil {
		return "", err
	}
	if len(groups) == 0 {
		return emptyWeaknessesText, nil
	}
	var b strings.Builder
	for i, g := range groups {
		if i > 0 {
			b.WriteByte('\n')
		}
		unit := "scenarios"
		if g.Count == 1 {
			unit = "scenario"
		}
		fmt.Fprintf(&b, "- %s, %s: %d %s", g.Class, g.CWE, g.Count, unit)
	}
	return b.String(), nil
}

// renderReadme replaces ReadmeWeaknessesMarker in template with the list rendered from entries.
func renderReadme(template string, entries []catalogEntry) (string, error) {
	if !strings.Contains(template, ReadmeWeaknessesMarker) {
		return "", fmt.Errorf("application/README.md: missing marker %q", ReadmeWeaknessesMarker)
	}
	rendered, err := renderWeaknessesList(entries)
	if err != nil {
		return "", err
	}
	return strings.Replace(template, ReadmeWeaknessesMarker, rendered, 1), nil
}
