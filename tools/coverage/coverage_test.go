// key-only: tools/coverage/coverage_test.go

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/VCX-go/tools/groundtruth"
	"github.com/zazzcode/VCX-go/tools/modules"
)

// text is a value as JSON: how two that hold slices are compared.
func text(t *testing.T, value any) string {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("encode %T: %v", value, err)
	}
	return string(data)
}

// active makes an active entry carrying a category of the Top 10 in both editions, and one of the API list when named.
func active(id, category, api string) entry {
	one := entry{ID: id, Status: "active"}
	one.Owasp.Top10, one.Owasp.Top10_2025, one.Owasp.API = category, category, api
	return one
}

// covered is a catalogue whose active entries carry every category of the three lists, beside one retired entry.
func covered() []entry {
	entries := []entry{{ID: "PROTO-001", Status: "not-ported"}}
	for _, category := range top10 {
		entries = append(entries, active("SCN-"+category, category, ""))
	}
	for _, category := range apiTop10 {
		entries = append(entries, active("SCN-"+category, "", category))
	}
	return entries
}

// withoutID gives the catalogue without the entry of an ID.
func withoutID(entries []entry, id string) []entry {
	return slices.DeleteFunc(slices.Clone(entries), func(one entry) bool { return one.ID == id })
}

// The four modules of the snapshot the tests build, in order: each is at v1.i.0 in the first service, with an advisory
// that v1.i.1 fixes.
var weakModules = []string{"example.org/four", "example.org/one/v4", "example.org/three", "example.org/two/v2"}

func weakVersion(i int) string  { return fmt.Sprintf("v1.%d.0", i) }
func fixedVersion(i int) string { return fmt.Sprintf("v1.%d.1", i) }

// pinned is a snapshot where the four modules are vulnerable in the first service, and build lists where the second
// holds each at the version that fixes it: four controls. The standard library has a row in the first service, and a
// fifth dependency has one in a module that is no service: neither is a pin.
func pinned() (*snapshot, map[string]map[string]string) {
	first, second, third, fourth := modules.Services[0], modules.Services[1], modules.Services[2], modules.Services[3]
	held := &snapshot{Modules: map[string][]row{}}
	lists := map[string]map[string]string{first: {}, second: {}, third: {}, fourth: {}}
	for i, module := range weakModules {
		held.Modules[first] = append(held.Modules[first], row{Module: module, Version: weakVersion(i), Advisory: fmt.Sprintf("GO-2020-%04d", i+1), Fixed: fixedVersion(i)})
		lists[second][module] = fixedVersion(i)
	}
	library := row{Module: standard, Version: "go1.27.3", Advisory: "GO-2026-6859", Fixed: "go1.27.4"}
	held.Modules[first] = append(held.Modules[first], library)
	held.Modules["."] = []row{library}
	held.Modules["internal/labnet"] = []row{{Module: "example.org/outside/v1", Version: "v1.0.0", Advisory: "GO-2020-0009", Fixed: "v1.0.1"}}
	return held, lists
}

// lastOf is the fourth module of the snapshot the tests build: its index, its row and its fix.
func lastOf() (int, string) {
	i := len(weakModules) - 1
	return i, weakModules[i]
}

func TestWhatSatisfiesTheTwoQuestionsAnswersNothing(t *testing.T) {
	held, lists := pinned()
	answer := ask(covered(), held, lists)
	if len(answer.Problems) > 0 {
		t.Fatalf("the two questions are answered yes, and it names\n%s", strings.Join(answer.Problems, "\n"))
	}
	if text(t, answer.Pins) != text(t, weakModules) || text(t, answer.Controls) != text(t, weakModules) {
		t.Fatalf("the pins are %s and the controls %s", text(t, answer.Pins), text(t, answer.Controls))
	}
}

func TestACategoryWithoutAnEntryOrAPinIsNamedOnce(t *testing.T) {
	held, lists := pinned()
	for name, id := range map[string]string{"the API list": "SCN-API7", "the Top 10": "SCN-A02", "the last ones": "SCN-A10"} {
		category := strings.TrimPrefix(id, "SCN-")
		want := []string{fmt.Sprintf("SC4: %s of the API Security Top 10 has neither an active entry nor a pin", category)}
		if !strings.HasPrefix(category, "API") {
			want = []string{
				fmt.Sprintf("SC4: %s of OWASP 2025 has neither an active entry nor a pin", category),
				fmt.Sprintf("SC4: %s of OWASP 2021 has neither an active entry nor a pin", category),
			}
		}
		if problems := ask(withoutID(covered(), id), held, lists).Problems; text(t, problems) != text(t, want) {
			t.Errorf("%s, without its entry, names\n  %s\nand is to name\n  %s", name, text(t, problems), text(t, want))
		}
	}
	// An entry that carries one edition alone leaves the other wanting.
	one := active("SCN-A05", "A05", "")
	one.Owasp.Top10_2025 = ""
	want := []string{"SC4: A05 of OWASP 2025 has neither an active entry nor a pin"}
	if problems := ask(append(withoutID(covered(), "SCN-A05"), one), held, lists).Problems; text(t, problems) != text(t, want) {
		t.Fatalf("an entry carrying 2021 alone names %s, and is to name %s", text(t, problems), text(t, want))
	}
}

func TestThePinsCarryOneCategoryOfEachEditionAlone(t *testing.T) {
	held, lists := pinned()
	retired := []entry{{ID: "PROTO-001", Status: "not-ported"}, {ID: "PROTO-002", Status: "not-ported"}, {ID: "PROTO-003", Status: "not-ported"}}
	var want []string
	for _, category := range top10 {
		for _, edition := range []string{"2025", "2021"} {
			if carried := (edition == "2025" && category == pinsOf2025) || (edition == "2021" && category == pinsOf2021); !carried {
				want = append(want, fmt.Sprintf("SC4: %s of OWASP %s has neither an active entry nor a pin", category, edition))
			}
		}
	}
	for _, category := range apiTop10 {
		want = append(want, fmt.Sprintf("SC4: %s of the API Security Top 10 has neither an active entry nor a pin", category))
	}
	answer := ask(retired, held, lists)
	if text(t, answer.Problems) != text(t, want) || len(want) != 28 {
		t.Fatalf("with the pins alone and three retired entries, it names %d line(s):\n  %s\nand is to name these %d:\n  %s", len(answer.Problems), text(t, answer.Problems), len(want), text(t, want))
	}
}

func TestOnlyARowOfADependencyInAServiceIsAPin(t *testing.T) {
	held, lists := pinned()
	held.Modules[modules.Services[0]] = slices.DeleteFunc(held.Modules[modules.Services[0]], func(one row) bool { return one.Module != standard })
	answer := ask(nil, held, lists)
	if len(answer.Pins) != 0 || answer.under("SC4") != 30 {
		t.Fatalf("the standard library in a service and a dependency in a module that is no service make %d pin(s) and %d line(s) under SC4, and are to make 0 and 30", len(answer.Pins), answer.under("SC4"))
	}
}

func TestAModuleVulnerableInAServiceAndPatchedInNoOtherIsNamedOnce(t *testing.T) {
	first, second, third := modules.Services[0], modules.Services[1], modules.Services[2]
	i, last := lastOf()
	named := fmt.Sprintf("SC7: 3 of at least 4 modules are vulnerable in one service and patched in another; without a control: %s (%s in %s, fixed in %s)", last, weakVersion(i), first, fixedVersion(i))
	for name, change := range map[string]func(held *snapshot, lists map[string]map[string]string){
		"another service holds it at the version just before the fix": func(_ *snapshot, lists map[string]map[string]string) {
			lists[second][last] = weakVersion(i)
		},
		"another service holds a pre-release of the fix": func(_ *snapshot, lists map[string]map[string]string) {
			lists[second][last] = fixedVersion(i) + "-rc1"
		},
		"no other service holds the module": func(_ *snapshot, lists map[string]map[string]string) {
			delete(lists[second], last)
		},
		"the service where it is vulnerable holds a version that fixes it": func(_ *snapshot, lists map[string]map[string]string) {
			lists[first][last] = fixedVersion(i)
			delete(lists[second], last)
		},
	} {
		held, lists := pinned()
		change(held, lists)
		if problems := ask(covered(), held, lists).Problems; text(t, problems) != text(t, []string{named}) {
			t.Errorf("%s: names %s\nand is to name once\n  %s", name, text(t, problems), text(t, []string{named}))
		}
	}

	// What is a control: the version that fixes the advisory, a later one, a later major.
	for name, version := range map[string]string{"the fix": fixedVersion(i), "a later one": "v1.4.0", "a later major": "v2.0.0"} {
		held, lists := pinned()
		lists[second][last] = version
		if problems := ask(covered(), held, lists).Problems; len(problems) != 0 {
			t.Errorf("patched in %s: names %q, and is to name nothing", name, problems)
		}
	}

	// Vulnerable in two services: the second's list is not read for it, and a third one is the control.
	held, lists := pinned()
	held.Modules[second] = append(held.Modules[second], row{Module: last, Version: weakVersion(i), Advisory: "GO-2020-0004", Fixed: fixedVersion(i)})
	lists[second][last] = "v9.0.0"
	lists[third][last] = fixedVersion(i)
	if problems := ask(covered(), held, lists).Problems; len(problems) != 0 {
		t.Fatalf("vulnerable in two services and patched in a third: names %q, and is to name nothing", problems)
	}
	delete(lists[third], last)
	twice := fmt.Sprintf("SC7: 3 of at least 4 modules are vulnerable in one service and patched in another; without a control: %s (%s in %s, %s, fixed in %s)", last, weakVersion(i), first, second, fixedVersion(i))
	if problems := ask(covered(), held, lists).Problems; text(t, problems) != text(t, []string{twice}) {
		t.Fatalf("vulnerable in two services and patched in none: names %s\nand is to name\n  %s", text(t, problems), text(t, []string{twice}))
	}

	// A row nothing fixes is no candidate: it is neither a control nor named, and the count says three.
	held, lists = pinned()
	for at, one := range held.Modules[first] {
		if one.Module == last {
			held.Modules[first][at].Fixed = ""
		}
	}
	all := "SC7: 3 of at least 4 modules are vulnerable in one service and patched in another; every module with a row in a service has a control"
	if problems := ask(covered(), held, lists).Problems; text(t, problems) != text(t, []string{all}) {
		t.Fatalf("a row nothing fixes: names %s\nand is to name\n  %s", text(t, problems), text(t, []string{all}))
	}

	// Two advisories of one module: the other service is a control when its version patches the later fix of the two.
	held, lists = pinned()
	held.Modules[first] = append(held.Modules[first], row{Module: last, Version: weakVersion(i), Advisory: "GO-2020-0010", Fixed: "v1.3.2"})
	late := fmt.Sprintf("SC7: 3 of at least 4 modules are vulnerable in one service and patched in another; without a control: %s (%s in %s, fixed in v1.3.2)", last, weakVersion(i), first)
	if problems := ask(covered(), held, lists).Problems; text(t, problems) != text(t, []string{late}) {
		t.Fatalf("a second advisory fixed later: names %s\nand is to name\n  %s", text(t, problems), text(t, []string{late}))
	}
	lists[second][last] = "v1.3.2"
	if problems := ask(covered(), held, lists).Problems; len(problems) != 0 {
		t.Fatalf("a second advisory fixed later, and the other service at its fix: names %q, and is to name nothing", problems)
	}
}

func TestARetiredEntryCarriesNothing(t *testing.T) {
	one := active("PROTO-001", "A01", "API1")
	one.Status = "not-ported"
	held, lists := pinned()
	answer := ask([]entry{one}, held, lists)
	if answer.under("SC4") != 28 || len(answer.Pins) != 4 {
		t.Fatalf("one retired entry carrying categories: %d line(s) under SC4 and %d pin(s), and 28 and 4 are wanted (the pins carry two)", answer.under("SC4"), len(answer.Pins))
	}
	held, lists = pinned()
	for i := range weakModules {
		dropIndex(held, lists, i)
	}
	answer = ask([]entry{one}, held, lists)
	if answer.under("SC4") != 30 || len(answer.Pins) != 0 {
		t.Fatalf("one retired entry carrying categories and no pin: %d line(s) under SC4 and %d pin(s), and 30 and 0 are wanted", answer.under("SC4"), len(answer.Pins))
	}
}

// dropIndex takes the i-th module's row out of the first service and its version out of the second's list.
func dropIndex(held *snapshot, lists map[string]map[string]string, i int) {
	first, second := modules.Services[0], modules.Services[1]
	module := weakModules[i]
	held.Modules[first] = slices.DeleteFunc(held.Modules[first], func(one row) bool { return one.Module == module })
	delete(lists[second], module)
}

func TestAnEntryNeitherActiveNorNotPortedIsNamed(t *testing.T) {
	held, lists := pinned()
	want := []string{
		`SCN-A01: status "retired" is neither active nor not-ported`,
		"SC4: A01 of OWASP 2025 has neither an active entry nor a pin",
		"SC4: A01 of OWASP 2021 has neither an active entry nor a pin",
	}
	if problems := ask(append(withoutID(covered(), "SCN-A01"), entry{ID: "SCN-A01", Status: "retired"}), held, lists).Problems; text(t, problems) != text(t, want) {
		t.Fatalf("names %s\nand is to name\n  %s", text(t, problems), text(t, want))
	}
}

func TestTheCommittedCatalogueAndSnapshotAnswerThatTheLabIsNotCovered(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", ".."))
	entries, err := readCatalog(t.Context(), filepath.Join(root, catalogFile))
	if err != nil || len(entries) != 3 {
		t.Fatalf("the committed catalogue: %d entr(ies), %v", len(entries), err)
	}
	held, there, err := groundtruth.ReadSnapshot(t.Context(), filepath.Join(root, snapshotFile))
	if err != nil || !there {
		t.Fatalf("the committed snapshot: there %t, %v", there, err)
	}
	answer := ask(entries, held, nil)
	if len(answer.Problems) != 29 || answer.under("SC4") != 28 || answer.under("SC7") != 1 || len(answer.Pins) != 1 {
		t.Fatalf("over the committed entries: %d line(s), %d under SC4, %d under SC7, %d pin(s); and 29, 28, 1, 1 are wanted", len(answer.Problems), answer.under("SC4"), answer.under("SC7"), len(answer.Pins))
	}
	last := "SC7: 0 of at least 4 modules are vulnerable in one service and patched in another; without a control: golang.org/x/net (v0.63.0 in gateway, accounts, trading, notifications, fixed in v0.64.0)"
	if got := answer.Problems[len(answer.Problems)-1]; got != last {
		t.Fatalf("the line under SC7 is %q", got)
	}
	var out, errout bytes.Buffer
	if exit := start(t.Context(), []string{"check"}, &out, &errout); exit != 1 || out.Len() != 0 {
		t.Fatalf("the command over the committed tree: exit %d, %d byte(s) on the output; and 1, 0 are wanted", exit, out.Len())
	}
	if !strings.HasSuffix(errout.String(), "coverage check: FAIL (29 line(s): 28 under SC4 and 1 under SC7)\n") {
		t.Fatalf("the command ends with\n%s", errout.String())
	}
}

func TestTheCommandsAnswerTwoForWhatIsNotTheOne(t *testing.T) {
	var out, errout bytes.Buffer
	for _, args := range [][]string{{"lab"}, {"update"}, {"check", "extra"}, {"check", "-flag"}} {
		before := errout.Len()
		if exit := start(t.Context(), args, &out, &errout); exit != 2 || errout.Len() == before {
			t.Errorf("%v: exit %d with %d byte(s) on the error output, and is to exit 2 saying why", args, exit, errout.Len()-before)
		}
	}
	if exit := start(t.Context(), nil, &out, &errout); exit != 2 {
		t.Errorf("no subcommand: exit %d, and not 2", exit)
	}
	for _, args := range [][]string{{"help"}, {"-h"}, {"--help"}} {
		before := out.Len()
		if exit := start(t.Context(), args, &out, &errout); exit != 0 || out.Len() == before {
			t.Errorf("%v: exit %d, and is to print the usage and exit 0", args, exit)
		}
	}
}

func TestTheBuildListsOfTheServicesHoldWhatTheyRequireOrLater(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", ".."))
	lists, err := buildLists(t.Context(), root)
	if err != nil {
		t.Fatalf("buildLists: %v", err)
	}
	for _, service := range modules.Services {
		mod, err := modules.Read(t.Context(), filepath.Join(root, service))
		if err != nil {
			t.Fatalf("the go.mod of %s: %v", service, err)
		}
		folders := map[string]bool{}
		for _, replace := range mod.Replace {
			if replace.New.Version == "" {
				folders[replace.Old.Path] = true // replaced by a folder of the repository: no version to select
			}
		}
		read := 0
		for _, require := range mod.Require {
			if folders[require.Path] {
				continue
			}
			read++
			if selected, is := lists[service][require.Path]; !is || before(selected, require.Version) {
				t.Errorf("%s: %s is selected at %q, and is to be at %s or later (in the list: %t)", service, require.Path, selected, require.Version, is)
			}
		}
		if read == 0 {
			t.Errorf("%s: no requirement read, and its go.mod has %d", service, len(mod.Require))
		}
	}
}
