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

	"github.com/zazzcode/VCX-go/internal/launcher/marks"
)

// catalogFile is the catalogue, from the root of the key.
const catalogFile = "catalog/catalog.json"

// A catalogEntry holds the fields of a catalog/catalog.json entry the publication reads: those the published README's
// list of weaknesses is rendered from, and those that name where a weakness is and what stands beside it, which the
// check reads (000a D-13, rules 6 to 8).
type catalogEntry struct {
	ID           string   `json:"id"`
	Status       string   `json:"status"`
	CWE          string   `json:"cwe"`
	Class        string   `json:"class,omitempty"`
	Source       string   `json:"source"`
	SafeControl  string   `json:"safeControl"`
	SafeControls []string `json:"safeControls"`
}

// weaknessGroup is one line of the published README's list: a class, the CWEs its active entries carry, and how many
// active entries carry the class. No scenario ID, file, function or route is in it (000a D-18).
type weaknessGroup struct {
	Class string
	CWEs  []string
	Count int
}

// active says whether a catalogue entry demonstrates a weakness in this version. Only "active" does: an ID that is
// "not-ported", or retired in any other way, is left out of the list.
func (e catalogEntry) active() bool { return e.Status == "active" }

const emptyWeaknessesText = "No weaknesses are written in code yet. This version holds the foundation only; deliberate weaknesses follow in later updates."

// readCatalog reads catalog/catalog.json under repoRoot if present. When catalog/catalog.json does not exist, it
// returns nil, nil (treated as an empty catalogue).
func readCatalog(ctx context.Context, repoRoot string) ([]catalogEntry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	p := filepath.Join(repoRoot, filepath.FromSlash(catalogFile))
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

// groupWeaknesses aggregates the active catalogue entries by class: the CWEs they carry and their count, one group a
// class, sorted by class. The class is the entry's `class` when it has one, and otherwise the name of its family, which
// the entry's ID begins with and marks.FamilyClass gives.
func groupWeaknesses(entries []catalogEntry) ([]weaknessGroup, error) {
	cwes, counts := map[string][]string{}, map[string]int{}
	for i, e := range entries {
		if !e.active() {
			continue
		}
		cls := strings.TrimSpace(e.Class)
		if cls == "" {
			prefix, _, ok := strings.Cut(e.ID, "-")
			if !ok || prefix == "" {
				return nil, fmt.Errorf("catalog entry %d (%q): neither a class nor an ID with a family", i, e.ID)
			}
			name, known := marks.FamilyClass(prefix)
			if !known {
				name = strings.ToUpper(prefix)
			}
			cls = name
		}
		cwe := strings.TrimSpace(e.CWE)
		if cwe == "" {
			return nil, fmt.Errorf("catalog entry %d (%q): an active entry with no cwe", i, e.ID)
		}
		if !slices.Contains(cwes[cls], cwe) {
			cwes[cls] = append(cwes[cls], cwe)
		}
		counts[cls]++
	}
	groups := make([]weaknessGroup, 0, len(counts))
	for cls, n := range counts {
		list := append([]string(nil), cwes[cls]...)
		slices.Sort(list)
		groups = append(groups, weaknessGroup{Class: cls, CWEs: list, Count: n})
	}
	slices.SortFunc(groups, func(a, b weaknessGroup) int { return cmp.Compare(a.Class, b.Class) })
	return groups, nil
}

// renderWeaknessesList produces the Markdown block make writes in place of ReadmeWeaknessesMarker: one line for each
// class the active entries hold, with its CWEs and the count of the entries that carry it, and no ID.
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
			b.WriteString("\n")
		}
		unit := "scenarios"
		if g.Count == 1 {
			unit = "scenario"
		}
		fmt.Fprintf(&b, "- %s, %s: %d %s", g.Class, strings.Join(g.CWEs, ", "), g.Count, unit)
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
