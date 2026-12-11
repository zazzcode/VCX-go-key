// key-only: internal/labtest/swapped_run_test.go
//go:build swapped

package labtest

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// insideCopy is set on every command the test below starts, to the path of the copy: in the copy the tests of this
// package are built with the tag again, and the one that runs the suites is to know that it is already inside a copy,
// and not make another.
const insideCopy = "LABTEST_SWAPPED_COPY"

// TestEverySuitePassesInACopyWithEverySwitchLineSwapped makes a copy of the repository with its switch lines swapped, in
// a folder of the test's own under the temporary folder, and runs in the copy, from each module with GOWORK=off and the
// build tag swapped, what the lab's verification runs: every module builds, the unit tests of every module, with the race
// detector too, the integration suite of each module that holds one under test/, and, from the root, the end-to-end suite
// and the suite of the API collections, which runs Newman through npx and needs Node on the machine. Each exit status is
// read, and each command that fails is named with the last of what it wrote; the copy is never linted. At the end no
// engine of the lab is left behind, and the test's folder holds nothing.
//
// No ordinary run starts it. The suites take minutes, so it is run with a timeout of its own, from this directory:
// GOWORK=off go test -tags swapped -count=1 -timeout 90m -run TestEverySuitePasses -v .
func TestEverySuitePassesInACopyWithEverySwitchLineSwapped(t *testing.T) {
	if copy := os.Getenv(insideCopy); copy != "" {
		t.Skipf("these tests already run in the copy %s, and a copy of a copy is not made", copy)
	}
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	// The copy is made in a folder of the test's own, and the temporary folder is left as it is: the suites the test
	// starts make the folders of their runs there, as they always do, and a run's directory is to be short enough for the
	// path of a socket.
	folder, err := os.MkdirTemp("", "lab-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(folder) })
	before := enginesLeft()
	dest := filepath.Join(folder, "tree")
	if err := SwappedCopy(t.Context(), root, dest); err != nil {
		t.Fatalf("the copy of %s: %v", root, err)
	}
	modules, err := modulesOf(dest)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("the copy of %s is at %s; its modules: %s", root, dest, strings.Join(modules, " "))
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	// in runs the go tool in one module of the copy, under the test's context. Its exit status is read, its last line is
	// logged, and a command that fails is named with the last of what it wrote.
	in := func(module string, args ...string) {
		t.Helper()
		began := time.Now()
		cmd := exec.CommandContext(t.Context(), goBin, args...)
		cmd.Dir = filepath.Join(dest, filepath.FromSlash(module))
		cmd.Env = append(without(os.Environ(), "GOWORK="), "GOWORK=off", insideCopy+"="+dest)
		out, err := cmd.CombinedOutput()
		code := "0"
		if err != nil {
			code = err.Error()
			var exit *exec.ExitError
			if errors.As(err, &exit) {
				code = strconv.Itoa(exit.ExitCode())
			}
		}
		t.Logf("== %s: go %s: exit %v, in %s; last line: %s", module, strings.Join(args, " "), code, time.Since(began).Round(time.Second), lastLine(out))
		if err != nil {
			t.Errorf("%s: go %s: exit %v; the last of what it wrote:\n%s", module, strings.Join(args, " "), code, tail(out, 40))
		}
	}
	for _, module := range modules {
		in(module, "build", "-tags", "swapped", "./...")
		in(module, "test", "-count=1", "-tags", "swapped", "./...")
		in(module, "test", "-race", "-count=1", "-tags", "swapped", "./...")
		if holdsIntegrationSuite(filepath.Join(dest, filepath.FromSlash(module))) {
			in(module, "test", "-race", "-count=1", "-tags", "integration,swapped", "./...")
		}
	}
	in(".", "test", "-race", "-count=1", "-tags", "e2e,swapped", "./tests/e2e/...")
	in(".", "test", "-race", "-count=1", "-tags", "collections,swapped", "./tests/collections/...")
	// The stop check: no engine is left behind that was not there before; the copy is removed, and the folder holds nothing.
	left := slices.DeleteFunc(slices.Clone(enginesLeft()), func(one string) bool { return slices.Contains(before, one) })
	if len(left) > 0 {
		t.Errorf("%d engine(s) left behind after the suites, by their data directory and their parent:\n%s", len(left), strings.Join(left, "\n"))
	}
	if err := os.RemoveAll(dest); err != nil {
		t.Error(err)
	}
	HoldsNothing(t, folder, "after the suites")
}

// modulesOf lists the modules of the tree at root, the root first and the others by path: a directory that holds a
// go.mod, outside a directory whose name begins with a dot and outside another module.
func modulesOf(root string) ([]string, error) {
	var list []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case !entry.IsDir():
			return nil
		case path != root && strings.HasPrefix(entry.Name(), "."):
			return filepath.SkipDir
		}
		if _, err := os.Stat(filepath.Join(path, "go.mod")); err != nil {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		list = append(list, filepath.ToSlash(rel))
		if path != root {
			return filepath.SkipDir // a module nests in no other
		}
		return nil
	})
	slices.Sort(list)
	return list, err
}

// holdsIntegrationSuite says whether the module holds Go files under test/, which is where an integration suite stands.
func holdsIntegrationSuite(module string) bool {
	files, err := os.ReadDir(filepath.Join(module, "test"))
	return err == nil && slices.ContainsFunc(files, func(f fs.DirEntry) bool { return !f.IsDir() && strings.HasSuffix(f.Name(), ".go") })
}

// without gives the environment without the one variable named.
func without(env []string, name string) []string {
	return slices.DeleteFunc(slices.Clone(env), func(one string) bool { return strings.HasPrefix(one, name) })
}

// lastLine is the last line of what a command wrote.
func lastLine(out []byte) string {
	lines := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	if len(lines) > 0 {
		return cut(lines[len(lines)-1], 200)
	}
	return ""
}

// tail is the last n lines of what a command wrote, each cut.
func tail(out []byte, n int) string {
	lines := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	for i, line := range lines {
		lines[i] = cut(line, 240)
	}
	return strings.Join(lines, "\n")
}

// cut shortens a line, naming that it did.
func cut(line string, n int) string {
	if len(line) <= n {
		return line
	}
	return line[:n] + "..."
}

// enginesLeft lists the engines of a lab left behind: an engine names its data directory, with --dbpath or --datadir=,
// in a folder of a lab's, and one left behind has outlived the process that started it, so that its parent is the first
// process. They are read by that directory and by their parent, and never by their name.
func enginesLeft() []string {
	out, err := exec.Command("ps", "-axo", "pid=,ppid=,command=").Output()
	if err != nil {
		return []string{"the processes cannot be read: " + err.Error()}
	}
	var engines []string
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 || fields[1] != "1" {
			continue
		}
		for _, flag := range []string{"--dbpath ", "--datadir="} {
			if at := strings.Index(line, flag); at >= 0 {
				if dir, _, _ := strings.Cut(line[at+len(flag):], " "); strings.Contains(dir, "/vcx-") || strings.Contains(dir, "/lab-") {
					engines = append(engines, fields[0]+" "+cut(strings.TrimSpace(line), 200))
				}
			}
		}
	}
	slices.Sort(engines)
	return engines
}
