// key-only: tools/scenario/switches_test.go

package main

import (
	"bytes"
	"fmt"
	"maps"
	"strings"
	"testing"

	"github.com/zazzcode/VCX-go/internal/launcher/marks"
)

// with is the change that sets fields of the active entry of the fixture and writes the catalogue again.
func with(fields map[string]any) change {
	return func(f *fixture) {
		maps.Copy(f.want, fields)
		f.catalogue(f.want, retiredEntry())
	}
}

// TestEachFaultOfASwitchLineOrASiteIsNamedOnce: on the fixture, each fault of the count of the switch lines and of the
// sites the check is asked to fail on, once, naming the file and the line (001a AC3, AC10).
func TestEachFaultOfASwitchLineOrASiteIsNamedOnce(t *testing.T) {
	for _, c := range []struct {
		name  string
		fault func(*fixture)
		want  []string
	}{
		{"a start of the lab holds no switch line", func(f *fixture) {
			f.replace("accounts/cmd/accounts/main.go", "\toptions = withPaths(options) //switch\n", "")
		}, []string{"accounts/cmd/accounts/main.go: is a start of the lab and holds no switch line, where exactly one was expected"}},
		{"a start of the lab holds two switch lines", func(f *fixture) {
			f.replace("accounts/cmd/accounts/main.go", "\t_ = options\n", "\toptions = 1 //switch\n\t_ = options\n")
		}, []string{"accounts/cmd/accounts/main.go:6: is a start of the lab and holds 2 switch lines, on lines 5, 6, where exactly one was expected"}},
		{"a start of the lab is not tracked", func(f *fixture) { f.write("trading/cmd/trading/main.go", "") },
			[]string{"trading/cmd/trading/main.go: is a start of the lab and is not a file git tracks"}},
		{"a start of the lab is a file only the key keeps", func(f *fixture) {
			f.write("trading/cmd/trading/main.go", "// key-only: trading/cmd/trading/main.go\n"+startGo)
		}, []string{"trading/cmd/trading/main.go: is a start of the lab and is not a file the publication keeps"}},
		{"a switch line in a file that is not a start of the lab", func(f *fixture) {
			f.replace("gateway/rest/continue.go", "{ return 1 }", "{\n\t\tx := 1 //switch\n\t\t_ = x\n\t\treturn 1\n\t}")
		}, []string{"gateway/rest/continue.go:5: holds a switch line and is not a start of the lab"}},
		{"a switch line inside a string of a kept Go file is one", func(f *fixture) {
			f.write("gateway/rest/text.go", "package rest\n\nconst text = `\n\tx := 1 //switch\n`\n")
		}, []string{"gateway/rest/text.go:4: holds a switch line and is not a start of the lab"}},
		{"a switch line in a kept file that is not Go", func(f *fixture) {
			f.write("docs/notes.txt", "a note\nx = 1 //switch\n")
		}, []string{"docs/notes.txt:2: holds a switch line and is not a start of the lab"}},
		{"a site is not there", with(map[string]any{"sites": []string{"gateway/rest/none.go"}}),
			[]string{"REDIR-001: gateway/rest/none.go: sites names a file that is not there"}},
		{"a site is a file the publication keeps", with(map[string]any{"sites": []string{"gateway/rest/continue.go"}}),
			[]string{"REDIR-001: gateway/rest/continue.go: is a site of the entry and is not a file only the key keeps: its first line is not the key-only marker"}},
		{"the marker of a site names another path", func(f *fixture) {
			f.replace("gateway/rest/redirect_safe.go", "// key-only: gateway/rest/redirect_safe.go", "// key-only: gateway/rest/continue.go")
		}, []string{`REDIR-001: gateway/rest/redirect_safe.go: is a site of the entry and its key-only marker names "gateway/rest/continue.go", and not the file`}},
		{"a site holds the ID nowhere", func(f *fixture) {
			f.want["sites"] = []string{"gateway/rest/redirect_safe.go", "gateway/rest/second.go"}
			f.write("gateway/rest/second.go", "// key-only: gateway/rest/second.go\n\npackage rest\n\n// second is a safe path, of no row.\nfunc second() int { return 1 }\n")
			f.catalogue(f.want, retiredEntry())
		}, []string{"REDIR-001: gateway/rest/second.go: is a site of the entry and holds its ID nowhere as a whole word"}},
		{"a site holds the ID as part of a longer token", func(f *fixture) {
			f.replace("gateway/rest/redirect_safe.go", "the safe path of REDIR-001:", "the safe path of REDIR-0010:")
		}, []string{"REDIR-001: gateway/rest/redirect_safe.go: is a site of the entry and holds its ID nowhere as a whole word"}},
		{"the commented line of Step 1's pattern, with its ID, in a kept file", func(f *fixture) {
			f.replace("gateway/rest/redirect.go", "\t_ = x\n", "\t_ = x\n\t//switch REDIR-001: x = 42\n")
		}, []string{"REDIR-001: gateway/rest/redirect.go:9: the ID is written in a file the publication keeps"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t)
			c.fault(f)
			f.track()
			wantEach(t, f.check(), c.want...)
		})
	}
}

// TestWhatPassesOfASwitchLineOrASite: what the count and the sites are asked to pass, on the fixture.
func TestWhatPassesOfASwitchLineOrASite(t *testing.T) {
	for _, c := range []struct {
		name   string
		change change
	}{
		{"two sites, the ID in each", func(f *fixture) {
			f.want["sites"] = []string{"gateway/rest/redirect_safe.go", "gateway/rest/second.go"}
			f.write("gateway/rest/second.go", "// key-only: gateway/rest/second.go\n\npackage rest\n\n// second is the other safe path of REDIR-001.\nfunc second() int { return 1 }\n")
			f.catalogue(f.want, retiredEntry())
		}},
		{"a site holds the ID in another case", func(f *fixture) {
			f.replace("gateway/rest/redirect_safe.go", "the safe path of REDIR-001:", "the safe path of redir-001:")
		}},
		{"a switch line in a file only the key keeps is not counted", func(f *fixture) {
			f.write("gateway/rest/notes_test.go", "// key-only: gateway/rest/notes_test.go\n\npackage rest\n\nfunc withPaths(o int) int {\n\to = 1 //switch\n\treturn o\n}\n")
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t)
			c.change(f)
			f.track()
			if !f.update() {
				t.Fatal("Update refused the fixture")
			}
			wantNone(t, f.check())
		})
	}
}

// TestTheCountOnAStartOfTheLab: the count reads one switch line in each start; a start without its line is named by its
// file alone, and the other starts are not.
func TestTheCountOnAStartOfTheLab(t *testing.T) {
	f := newFixture(t)
	report, err := Check(t.Context(), f.dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Findings) > 0 || report.Switches != len(marks.Roots) {
		t.Fatalf("the count reads %d switch line(s) on the fixture as written, where %d were expected:%s", report.Switches, len(marks.Roots), lines(report.Findings))
	}
	f.replace("notifications/cmd/notifications/main.go", "\toptions = withPaths(options) //switch\n", "")
	findings := f.check()
	wantEach(t, findings, "notifications/cmd/notifications/main.go: is a start of the lab and holds no switch line, where exactly one was expected")
	if len(findings) != 1 {
		t.Errorf("the other starts are named too:%s", lines(findings))
	}
}

// TestTheCommandCountsTheSwitchLinesOfTheRepository: on the repository as it is, the command exits 0 and its words count
// the switch lines, one to a file.
func TestTheCommandCountsTheSwitchLinesOfTheRepository(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run(t.Context(), []string{"check"}, &out, &errOut); code != 0 {
		t.Fatalf("the command exited %d on the repository as it is:\n%s%s", code, out.String(), errOut.String())
	}
	want := fmt.Sprintf("%d switch line(s) counted, one to a file", len(marks.Roots))
	if !strings.Contains(out.String(), want) {
		t.Errorf("the command does not say %q; it wrote:\n%s", want, out.String())
	}
}
