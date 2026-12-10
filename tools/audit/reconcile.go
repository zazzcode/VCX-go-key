// key-only: tools/audit/reconcile.go

package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// A LetGo is a row that was let go by name, with the module of the repository it was in.
type LetGo struct {
	In string `json:"in"` // the module of the repository, by its path from the root
	Row
}

// reconcile decides whether an update may go ahead. It names, as a refusal, each advisory that is gone and was not
// named with -retire, and each ID named that is not gone. It gives the rows let go to keep with the snapshot: those let
// go before that are not reported again, and those let go now. A row is gone when the reduction no longer holds it, for
// its dependency and its advisory, in the module of the repository it was in.
func reconcile(previous, fresh *Snapshot, retire []string) (refused []string, kept []LetGo) {
	reported := map[string]bool{}
	for module, rows := range fresh.Modules {
		for _, row := range rows {
			reported[module+"\x00"+rowKey(row)] = true
		}
	}
	var gone []LetGo
	in := map[string][]string{} // for each advisory that is gone: the modules of the repository it was in
	for _, module := range modulesOf(previous, fresh) {
		for _, row := range previous.Modules[module] {
			if !reported[module+"\x00"+rowKey(row)] {
				gone = append(gone, LetGo{In: module, Row: row})
				in[row.Advisory] = append(in[row.Advisory], module)
			}
		}
	}
	named := map[string]bool{}
	for _, id := range retire {
		named[id] = true
	}
	for _, id := range slices.Sorted(maps.Keys(in)) {
		if !named[id] {
			refused = append(refused, fmt.Sprintf("%s is no longer reported in %s; if that is intended, name it with -retire %s", id, strings.Join(in[id], ", "), id))
		}
	}
	for _, id := range slices.Sorted(maps.Keys(named)) {
		if len(in[id]) == 0 {
			refused = append(refused, fmt.Sprintf("%s is named with -retire and is not gone: there is nothing to retire", id))
		}
	}
	kept = []LetGo{}
	for _, one := range previous.Retired {
		if !reported[one.In+"\x00"+rowKey(one.Row)] {
			kept = append(kept, one)
		}
	}
	for _, one := range gone {
		if named[one.Advisory] {
			kept = append(kept, one)
		}
	}
	slices.SortFunc(kept, func(a, b LetGo) int {
		return strings.Compare(a.In+"\x00"+rowKey(a.Row), b.In+"\x00"+rowKey(b.Row))
	})
	return refused, kept
}

// compare names each row that differs between the snapshot and the reduction: one reported and not in the snapshot, one
// in the snapshot and no longer reported, and one that says another version, another fix or another reachability; a
// module one of them holds and the other does not; and each row of the snapshot that has no reachability.
func compare(previous, fresh *Snapshot) (problems []string) {
	for _, module := range modulesOf(previous, fresh) {
		before, was := previous.Modules[module]
		now, is := fresh.Modules[module]
		if !is {
			problems = append(problems, fmt.Sprintf("%s: a module of the snapshot that govulncheck did not read", module))
			continue
		}
		if !was {
			problems = append(problems, fmt.Sprintf("%s: a module govulncheck read and the snapshot does not hold", module))
		}
		actual := map[string]Row{} // what the reduction holds in this module
		for _, row := range now {
			actual[rowKey(row)] = row
		}
		held := map[string]bool{} // what the snapshot holds in this module
		for _, row := range before {
			held[rowKey(row)] = true
			place := fmt.Sprintf("%s: %s %s: %s", module, row.Module, row.Version, row.Advisory)
			read, is := actual[rowKey(row)]
			switch {
			case !is:
				problems = append(problems, place+" is in the snapshot and is no longer reported")
			case read != row:
				problems = append(problems, fmt.Sprintf("%s differs: the snapshot says fixed %s, %s; govulncheck says fixed %s, %s", place, orNone(row.Fixed), orLevel(row.Reachability), orNone(read.Fixed), orLevel(read.Reachability)))
			}
			if rank(row.Reachability) == 0 {
				problems = append(problems, fmt.Sprintf("%s has no reachability: it says %q, and a row says %s, %s or %s", place, row.Reachability, called, imported, required))
			}
		}
		for _, row := range now {
			if !held[rowKey(row)] {
				problems = append(problems, fmt.Sprintf("%s: %s %s: %s is reported and is not in the snapshot", module, row.Module, row.Version, row.Advisory))
			}
		}
	}
	return problems
}

// orNone names a version that fixes an advisory when none is known.
func orNone(fixed string) string {
	if fixed == "" {
		return "nothing"
	}
	return fixed
}

// orLevel names the reachability of a row that has none.
func orLevel(level string) string {
	if level == "" {
		return "nothing"
	}
	return level
}
