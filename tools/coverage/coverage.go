// key-only: tools/coverage/coverage.go

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/zazzcode/VCX-go/tools/modules"
)

// The two files the coverage reads, from the repository's root.
const (
	catalogFile  = "catalog/catalog.json"
	snapshotFile = "tests/expected-audit.json"
)

// The OWASP Top 10, of 2021 and of 2025 alike, and the OWASP API Security Top 10 of 2023, each in its order.
var (
	top10    = []string{"A01", "A02", "A03", "A04", "A05", "A06", "A07", "A08", "A09", "A10"}
	apiTop10 = []string{"API1", "API2", "API3", "API4", "API5", "API6", "API7", "API8", "API9", "API10"}
)

// The one category the pins carry in each edition of the Top 10, Vulnerable and Outdated Components (ADR-008): a pin is
// a dependency at a version with an advisory, and it is the dependency scanner's alone.
const (
	pinsOf2021 = "A06"
	pinsOf2025 = "A03"
)

// standard is how the snapshot names the standard library's module: its rows are no pin.
const standard = "stdlib"

// minimum is how many modules SC7 asks for, vulnerable in one service and patched in another.
const minimum = 4

// An entry is what the coverage reads of an entry of the catalogue.
type entry struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Owasp  struct {
		Top10      string `json:"top10"`      // the OWASP Top 10 of 2021
		Top10_2025 string `json:"top10_2025"` // the OWASP Top 10 of 2025
		API        string `json:"api"`        // the OWASP API Security Top 10; nothing where the row has none
	} `json:"owasp"`
}

// A row is what the coverage reads of a row of the snapshot.
type row struct {
	Module   string `json:"module"` // the dependency's module path; the standard library is stdlib
	Version  string `json:"version"`
	Advisory string `json:"advisory"`
	Fixed    string `json:"fixed"`
}

// A snapshot is tests/expected-audit.json as the coverage reads it: for each module of the repository, its rows.
type snapshot struct {
	Modules map[string][]row `json:"modules"`
}

// A report is what one reading answers.
type report struct {
	Problems []string // one line each
	Pins     []string // the dependency modules with a row in a service's module, in order
	Controls []string // the modules vulnerable in one service and patched in another, in order
}

// under counts the problem lines of one of the two questions.
func (r *report) under(question string) int {
	n := 0
	for _, problem := range r.Problems {
		if strings.HasPrefix(problem, question+":") {
			n++
		}
	}
	return n
}

// readCatalog is the catalogue under root.
func readCatalog(ctx context.Context, file string) ([]entry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("cannot be read: %w", err)
	}
	var entries []entry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("%s is not a list of entries: %w", catalogFile, err)
	}
	return entries, nil
}

// readSnapshot is the snapshot, and whether the file is there.
func readSnapshot(ctx context.Context, file string) (held *snapshot, there bool, err error) {
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	data, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, true, fmt.Errorf("cannot be read: %w", err)
	}
	held = &snapshot{}
	if err := json.Unmarshal(data, held); err != nil {
		return nil, true, fmt.Errorf("%s is not what audit update writes: %w", snapshotFile, err)
	}
	if held.Modules == nil {
		held.Modules = map[string][]row{}
	}
	return held, true, nil
}

// ask answers the two questions from what is given: the entries of the catalogue, the snapshot, and for each service the
// version its build list selects for each dependency's module.
func ask(entries []entry, held *snapshot, lists map[string]map[string]string) (answer *report) {
	answer = &report{Problems: []string{}, Pins: []string{}, Controls: []string{}}
	answer.Problems = append(answer.Problems, categories(entries, held, answer)...)
	answer.Problems = append(answer.Problems, patched(held, lists, answer)...)
	return answer
}

// categories answers SC4: every category of each list has an active entry or a pin. It names each one that has neither.
// The pins of the snapshot are listed on the way.
func categories(entries []entry, held *snapshot, answer *report) (problems []string) {
	has := map[string]bool{} // "2025 A01", "2021 A06", "API3": a category an active entry carries
	for _, one := range entries {
		switch one.Status {
		case "active":
			has["2025 "+one.Owasp.Top10_2025] = true
			has["2021 "+one.Owasp.Top10] = true
			if one.Owasp.API != "" {
				has["API "+one.Owasp.API] = true
			}
		case "not-ported":
		default:
			problems = append(problems, fmt.Sprintf("%s: status %q is neither active nor not-ported", one.ID, one.Status))
		}
	}
	pins := map[string]bool{}
	for _, service := range modules.Services {
		for _, one := range held.Modules[service] {
			if one.Module != "" && one.Module != standard {
				pins[one.Module] = true
			}
		}
	}
	answer.Pins = slices.Sorted(maps.Keys(pins))
	byPins := len(answer.Pins) > 0
	for _, category := range top10 {
		if !has["2025 "+category] && !(byPins && category == pinsOf2025) {
			problems = append(problems, fmt.Sprintf("SC4: %s of OWASP 2025 has neither an active entry nor a pin", category))
		}
		if !has["2021 "+category] && !(byPins && category == pinsOf2021) {
			problems = append(problems, fmt.Sprintf("SC4: %s of OWASP 2021 has neither an active entry nor a pin", category))
		}
	}
	for _, category := range apiTop10 {
		if !has["API "+category] {
			problems = append(problems, fmt.Sprintf("SC4: %s of the API Security Top 10 has neither an active entry nor a pin", category))
		}
	}
	return problems
}

// modulesOfPins lists the dependency modules a row of a service's module names, the standard library aside: the ones
// SC7 asks the build lists for.
func modulesOfPins(held *snapshot) []string {
	wanted := map[string]bool{}
	for _, service := range modules.Services {
		for _, one := range held.Modules[service] {
			if one.Module != "" && one.Module != standard && one.Fixed != "" {
				wanted[one.Module] = true
			}
		}
	}
	return slices.Sorted(maps.Keys(wanted))
}

// A weak module is a dependency at a version with an advisory, in the services named.
type weak struct {
	services []string
	version  string
	fixed    string
}

// patched answers SC7: four modules at least are vulnerable in one service, where the snapshot holds a row of the module
// in that service's module, and patched in another, where the build list of the other service holds the module at the
// version that fixes the advisory or a later one. One line names the count and each module without a control.
func patched(held *snapshot, lists map[string]map[string]string, answer *report) (problems []string) {
	vulnerable := map[string]*weak{} // by dependency's module
	for _, service := range modules.Services {
		for _, one := range held.Modules[service] {
			if one.Module == "" || one.Module == standard || one.Version == "" || one.Fixed == "" {
				continue // a row without a version that fixes it can be patched by no service
			}
			w := vulnerable[one.Module]
			if w == nil {
				w = &weak{version: one.Version, fixed: one.Fixed}
				vulnerable[one.Module] = w
			}
			if before(w.fixed, one.Fixed) {
				w.fixed = one.Fixed // several advisories: the version that patches the module patches the last of them
			}
			if !slices.Contains(w.services, service) {
				w.services = append(w.services, service)
			}
		}
	}
	var without []string
	for _, module := range slices.Sorted(maps.Keys(vulnerable)) {
		w := vulnerable[module]
		control := false
		for _, other := range modules.Services {
			if selected, is := lists[other][module]; is && !slices.Contains(w.services, other) && !before(selected, w.fixed) {
				control = true
			}
		}
		if control {
			answer.Controls = append(answer.Controls, module)
			continue
		}
		without = append(without, fmt.Sprintf("%s (%s in %s, fixed in %s)", module, w.version, strings.Join(w.services, ", "), w.fixed))
	}
	if len(answer.Controls) < minimum {
		last := "every module with a row in a service has a control"
		switch {
		case len(without) > 0:
			last = "without a control: " + strings.Join(without, ", ")
		case len(vulnerable) == 0:
			last = "no dependency of a service has a row in the snapshot"
		}
		problems = append(problems, fmt.Sprintf("SC7: %d of at least %d modules are vulnerable in one service and patched in another; %s", len(answer.Controls), minimum, last))
	}
	return problems
}

// orNone names a list that is empty.
func orNone(list string) string {
	if list == "" {
		return "none"
	}
	return list
}
