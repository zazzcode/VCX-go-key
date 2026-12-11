// key-only: tools/audit/command_test.go

package main

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/VCX-go/tools/groundtruth"
)

func TestTheCommandsAnswerZeroOneAndTwo(t *testing.T) {
	var out, errout bytes.Buffer
	for _, line := range [][]string{{"lab"}, {"check", "extra"}, {"check", "-retire", "GO-2024-0001"}, {"update", "-other"}, {"update", "GO-2024-0001"}} {
		before := errout.Len()
		if _, _, exit := parse(line, &out, &errout); exit != 2 || errout.Len() == before {
			t.Errorf("%v: exit %d with %d byte(s) on the error output, and is to exit 2 saying why", line, exit, errout.Len()-before)
		}
	}
	for _, line := range [][]string{{"help"}, {"-h"}, {"--help"}} {
		before := out.Len()
		if _, _, exit := parse(line, &out, &errout); exit != 0 || out.Len() == before {
			t.Errorf("%v: exit %d, and is to print the usage and exit 0", line, exit)
		}
	}
	if _, _, exit := parse(nil, &out, &errout); exit != 2 {
		t.Errorf("no subcommand: exit %d, and not 2", exit)
	}
	update, retire, exit := parse([]string{"update", "-retire", "GO-2024-0001", "--retire", "GO-2025-0002"}, &out, &errout)
	if !update || text(t, retire) != text(t, []string{"GO-2024-0001", "GO-2025-0002"}) || exit != -1 {
		t.Fatalf("update with two IDs: %t, %s and exit %d", update, text(t, retire), exit)
	}
	if update, retire, exit := parse([]string{"check"}, &out, &errout); update || retire != nil || exit != -1 {
		t.Fatalf("check: %t, %s and exit %d", update, text(t, retire), exit)
	}

	l := newLab(t, "accounts")
	l.answers["accounts"] = answerThree
	tool := l.tool()
	out.Reset()
	errout.Reset()
	if exit := command(t.Context(), false, nil, tool, &out, &errout); exit != 1 || !strings.Contains(errout.String(), snapshotFile+" is not there: write it with go tool audit update") {
		t.Fatalf("check without a snapshot: exit %d and\n%s", exit, errout.String())
	}
	if want := "audit check: FAIL (1 problem(s), each a line above)\n" + under("audit check"); !strings.HasSuffix(errout.String(), want) {
		t.Fatalf("check without a snapshot ends with %q, and is to end with %q", errout.String(), want)
	}
	if exit := command(t.Context(), true, nil, tool, &out, &errout); exit != 0 {
		t.Fatalf("update: exit %d and\n%s%s", exit, out.String(), errout.String())
	}
	if line := "audit update: WRITTEN " + snapshotFile + " (1 module(s) read; 3 row(s); 0 let go and kept)\n" + under("audit update"); out.String() != line {
		t.Fatalf("update prints %q, and is to print %q", out.String(), line)
	}
	out.Reset()
	if exit := command(t.Context(), false, nil, tool, &out, &errout); exit != 0 {
		t.Fatalf("check after it: exit %d and\n%s", exit, errout.String())
	}
	if line := "audit check: OK (1 module(s) read; 3 row(s) as the snapshot holds them, a reachability on each)\n" + under("audit check"); out.String() != line {
		t.Fatalf("check prints %q, and is to print %q", out.String(), line)
	}

	l.answers["accounts"] = answerChanged
	kept := l.file(t)
	out.Reset()
	errout.Reset()
	if exit := command(t.Context(), false, nil, tool, &out, &errout); exit != 1 || out.Len() != 0 {
		t.Fatalf("check over a tree that moved on: exit %d, %d byte(s) on the output", exit, out.Len())
	}
	if lines := strings.Split(strings.TrimSuffix(errout.String(), "\n"), "\n"); text(t, lines[len(lines)-1]) != text(t, strings.TrimSuffix(under("audit check"), "\n")) ||
		text(t, lines[len(lines)-2]) != text(t, "audit check: FAIL (3 problem(s), each a line above)") {
		t.Fatalf("check ends with\n%s", errout.String())
	}
	errout.Reset()
	if exit := command(t.Context(), true, nil, tool, &out, &errout); exit != 1 || !strings.Contains(errout.String(), "audit update: FAIL: nothing was written (1 problem(s))") {
		t.Fatalf("update over a tree where one is gone and not named: exit %d and\n%s%s", exit, out.String(), errout.String())
	}
	if want := "audit update: FAIL: nothing was written (1 problem(s))\n" + under("audit update"); !strings.HasSuffix(errout.String(), want) {
		t.Fatalf("the refused update ends with %q, and is to end with %q", errout.String(), want)
	}
	if !bytes.Equal(l.file(t), kept) {
		t.Fatal("the refused update wrote the snapshot")
	}
	if exit := command(t.Context(), true, []string{"GO-2025-0002"}, tool, &out, &errout); exit != 0 {
		t.Fatalf("update naming the advisory that is gone: exit %d and\n%s%s", exit, out.String(), errout.String())
	}
	if line := "audit update: WRITTEN " + snapshotFile + " (1 module(s) read; 3 row(s); 1 let go and kept)\n" + under("audit update"); !strings.HasSuffix(out.String(), line) {
		t.Fatalf("update prints %q, and is to end with %q", out.String(), line)
	}
}

// under is the last line of each command of the audit, on the stream its own last line went to: it names the Go the
// command ran under, which is the toolchain that built the test and the tool alike.
func under(name string) string {
	return name + ": ran under " + runtime.Version() + "\n"
}

// TestTheLastLineNamesTheGoTheCommandsRanUnder: the version the last line names is the Go version the toolchain gives,
// and the usage text says of the line.
func TestTheLastLineNamesTheGoTheCommandsRanUnder(t *testing.T) {
	version := runtime.Version()
	if !strings.HasPrefix(version, "go1.") || !strings.HasSuffix(under("audit check"), "ran under "+version+"\n") {
		t.Errorf("the last line names %q; the Go the command ran under, %q, was expected", under("audit check"), version)
	}
	if !strings.Contains(usageText, "The last line of each command names the Go it ran under") {
		t.Errorf("the usage text does not say of the last line:\n%s", usageText)
	}
}

func TestTheCommittedSnapshotIsWhatTheToolWrites(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", ".."))
	snapshot, there, err := readSnapshot(t.Context(), root)
	if err != nil || !there {
		t.Fatalf("the committed snapshot: there %t, %v", there, err)
	}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(snapshotFile)))
	if err != nil {
		t.Fatalf("read the committed snapshot: %v", err)
	}
	if !bytes.Equal(data, groundtruth.Written(snapshot)) {
		t.Fatal("the committed file is not byte for byte what update writes of what it holds: it was written another way")
	}
	for _, module := range slices.Sorted(maps.Keys(snapshot.Modules)) {
		if module != "." {
			if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(module), "go.mod")); err != nil {
				t.Errorf("%s: a module the snapshot holds and the tree does not", module)
			}
		}
		for _, row := range snapshot.Modules[module] {
			if rank(row.Reachability) == 0 {
				t.Errorf("%s: %s %s: %s has no reachability", module, row.Module, row.Version, row.Advisory)
			}
			if row.Module == standard && (!strings.HasPrefix(row.Version, "go") || (row.Fixed != "" && !strings.HasPrefix(row.Fixed, "go"))) {
				t.Errorf("%s: a row of the standard library names another version than the Go version: %s", module, text(t, row))
			}
		}
	}
	tool, err := New(t.Context(), root)
	if err != nil {
		t.Fatalf("the modules of the repository: %v", err)
	}
	for _, module := range tool.modules {
		if _, is := snapshot.Modules[module]; !is {
			t.Errorf("%s: a module of the tree the snapshot does not hold", module)
		}
	}
}
