// key-only: internal/labtest/swapped_copy_test.go

package labtest

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// A copyTree is a repository of the test's own, in the test's temporary folder, that a copy is made of: the tree, the
// directory the copy is made into, and what git is told to track there.
type copyTree struct {
	t      *testing.T
	folder string // the test's own temporary folder
	tree   string // the repository that is copied
	dest   string // where the copy is made, under the same folder
}

// newCopyTree makes an empty git repository in the test's temporary folder, and beside it the destination of its copy.
func newCopyTree(t *testing.T) *copyTree {
	t.Helper()
	folder := OwnFolder(t)
	tree := filepath.Join(folder, "tree")
	if err := os.MkdirAll(tree, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := gitIn(tree, "init", "-q"); err != nil {
		t.Fatal(err)
	}
	return &copyTree{t: t, folder: folder, tree: tree, dest: filepath.Join(folder, "copy")}
}

// write puts a file into the tree with the mode given, making the directories on its way. The mode bits are set after
// the writing, as the copy sets them, so that the file has them whatever the umask of the process: a mode the umask
// would cut is then the file's own, and the copy is asked for it.
func (c *copyTree) write(name string, mode fs.FileMode, text string) {
	c.t.Helper()
	path := filepath.Join(c.tree, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		c.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), mode); err != nil {
		c.t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		c.t.Fatal(err)
	}
}

// git runs a command of git in the tree.
func (c *copyTree) git(args ...string) {
	c.t.Helper()
	if _, err := gitIn(c.tree, args...); err != nil {
		c.t.Fatal(err)
	}
}

// track makes git track every file of the tree that is not ignored.
func (c *copyTree) track() {
	c.t.Helper()
	c.git("add", "-A")
}

// copy makes the copy of the tree.
func (c *copyTree) copy() error {
	c.t.Helper()
	return SwappedCopy(c.t.Context(), c.tree, c.dest)
}

// holds fails the test unless the copy's file holds exactly the text given, and says line for line how they differ.
func (c *copyTree) holds(name, want string) {
	c.t.Helper()
	data, err := os.ReadFile(filepath.Join(c.dest, filepath.FromSlash(name)))
	if err != nil {
		c.t.Errorf("the copy does not hold %s: %v", name, err)
		return
	}
	if string(data) != want {
		c.t.Errorf("the copy's %s holds\n%s\nand is to hold\n%s", name, numbered(string(data)), numbered(want))
	}
}

// isGone fails the test unless nothing is left of the copy.
func (c *copyTree) isGone() {
	c.t.Helper()
	if _, err := os.Stat(c.dest); !errors.Is(err, os.ErrNotExist) {
		c.t.Errorf("something is left of the copy at %s", c.dest)
	}
}

// end is the stop check of every test here: the copy and the tree it was made of are removed, and the test's temporary
// folder holds nothing else, so the copy was written nowhere but where it was asked to be.
func (c *copyTree) end() {
	c.t.Helper()
	if err := errors.Join(os.RemoveAll(c.dest), os.RemoveAll(c.tree)); err != nil {
		c.t.Error(err)
	}
	HoldsNothing(c.t, c.folder, "at the end of the test")
}

// refused makes a tree whose one file holds the text given, and reads that its copy is refused naming what it must, and
// that nothing is left of the copy.
func refused(t *testing.T, file, text, want string) {
	t.Helper()
	c := newCopyTree(t)
	c.write(file, 0o644, text)
	c.track()
	if err := c.copy(); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("SwappedCopy answered %v, and is to refuse naming %q", err, want)
	}
	c.isGone()
	c.end()
}

// gitIn runs a command of git in a directory, and names what it wrote when it fails.
func gitIn(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return out, fmt.Errorf("git %s in %s: %w: %s", strings.Join(args, " "), dir, err, strings.TrimSpace(string(out)))
	}
	return out, nil
}

// numbered gives a text one line a row, each with its number, for two to be compared by eye.
func numbered(text string) string {
	var rows []string
	for i, line := range strings.Split(text, "\n") {
		rows = append(rows, strconv.Itoa(i+1)+"\t"+line)
	}
	return strings.Join(rows, "\n")
}

// One handler as a tree holds it, and as the copy does: its switch line takes the place of the line above it.
const (
	handlerCommitted = "package api\n\nfunc name(ctx context.Context) string {\n\treturn \"as committed\"\n\t//switch: return \"as swapped\"\n}\n"
	handlerSwapped   = "package api\n\nfunc name(ctx context.Context) string {\n\t// return \"as committed\"\n\treturn \"as swapped\"\n}\n"
)

// TestASwitchLineTakesThePlaceOfTheLineAboveIt: the line above a switch line is commented and the statement takes its
// place at that line's indentation; every other line of the file is as it was.
func TestASwitchLineTakesThePlaceOfTheLineAboveIt(t *testing.T) {
	c := newCopyTree(t)
	c.write("api/handlers.go", 0o644, handlerCommitted)
	c.track()
	if err := c.copy(); err != nil {
		t.Fatalf("SwappedCopy: %v", err)
	}
	c.holds("api/handlers.go", handlerSwapped)
	c.end()
}

// TestAnEmptyStatementCommentsTheImportAndPutsNothingInItsPlace: a switch line with nothing after its colon comments the
// line above it, an import, and puts no line in its place.
func TestAnEmptyStatementCommentsTheImportAndPutsNothingInItsPlace(t *testing.T) {
	c := newCopyTree(t)
	c.write("api/server.go", 0o644, "package api\n\nimport (\n\t\"net/http/pprof\"\n\t//switch CONFIG-004:\n)\n\nvar _ = pprof.Handler\n")
	c.track()
	if err := c.copy(); err != nil {
		t.Fatalf("SwappedCopy: %v", err)
	}
	c.holds("api/server.go", "package api\n\nimport (\n\t// \"net/http/pprof\"\n)\n\nvar _ = pprof.Handler\n")
	c.end()
}

// TestASwitchLineWhoseLineAboveIsBlankIsRefusedByName: the error names the file and the line of a switch line that
// stands under a blank line.
func TestASwitchLineWhoseLineAboveIsBlankIsRefusedByName(t *testing.T) {
	refused(t, "api/handlers.go", "package api\n\nvar answer = 1\n\n//switch: answer = 2\n",
		"api/handlers.go:5: a switch line whose line above is blank")
}

// TestASwitchLineWhoseLineAboveIsACommentIsRefusedByName: the error names the file and the line of a switch line that
// stands under a comment, indented or not.
func TestASwitchLineWhoseLineAboveIsACommentIsRefusedByName(t *testing.T) {
	refused(t, "api/handlers.go", "package api\n\nvar answer = 1\n// the answer as committed\n\t//switch: answer = 2\n",
		"api/handlers.go:5: a switch line whose line above is a comment")
}

// TestASwitchLineOnTheFirstLineOfItsFileIsRefusedByName: a switch line with no line above it is refused by its file and
// its line.
func TestASwitchLineOnTheFirstLineOfItsFileIsRefusedByName(t *testing.T) {
	refused(t, "docs/notes.txt", "//switch: answer = 2\nan answer as committed\n",
		"docs/notes.txt:1: a switch line on the first line of its file")
}

// TestASwitchLineWhoseStatementCannotBeReadIsRefusedByName: a line the patterns read as a switch line, and whose statement
// they cannot read, is refused by its file and its line, and is not passed over.
func TestASwitchLineWhoseStatementCannotBeReadIsRefusedByName(t *testing.T) {
	refused(t, "api/handlers.go", "package api\n\nvar answer = 1\n//switch-other: answer = 2\n",
		"api/handlers.go:4: a switch line whose statement cannot be read")
}

// TestARefusalLeavesNothingOfTheDestination: the files are copied in the order of their paths, so a refusal comes after
// a file of the copy was written and its directory made; nothing is then left of the destination.
func TestARefusalLeavesNothingOfTheDestination(t *testing.T) {
	c := newCopyTree(t)
	c.write("api/a.go", 0o644, "package api\n")
	c.write("api/b.go", 0o644, "package api\n\nvar answer = 1\n\n//switch: answer = 2\n")
	c.track()
	if err := c.copy(); err == nil || !strings.Contains(err.Error(), "api/b.go:5: a switch line whose line above is blank") {
		t.Fatalf("SwappedCopy answered %v, and is to refuse naming api/b.go:5", err)
	}
	c.isGone()
	c.end()
}

// TestTheLineOfThePatternAndTheLineOfARowAreBothRead: a switch line that names no ID and one that names the ID of its row
// are swapped alike.
func TestTheLineOfThePatternAndTheLineOfARowAreBothRead(t *testing.T) {
	c := newCopyTree(t)
	c.write("api/pattern.go", 0o644, "package api\n\nfunc a() int {\n\tanswer := 1\n\t//switch: answer = 2\n\treturn answer\n}\n")
	c.write("api/row.go", 0o644, "package api\n\nfunc b() int {\n\tanswer := 1\n\t//switch AUTH-001: answer = 3\n\treturn answer\n}\n")
	c.track()
	if err := c.copy(); err != nil {
		t.Fatalf("SwappedCopy: %v", err)
	}
	c.holds("api/pattern.go", "package api\n\nfunc a() int {\n\t// answer := 1\n\tanswer = 2\n\treturn answer\n}\n")
	c.holds("api/row.go", "package api\n\nfunc b() int {\n\t// answer := 1\n\tanswer = 3\n\treturn answer\n}\n")
	c.end()
}

// TestASwitchPrefixAfterCodeIsLeftAsItIs: the prefix after code on a line, and a longer word that begins with it, are not
// switch lines, and the file is copied as it is.
func TestASwitchPrefixAfterCodeIsLeftAsItIs(t *testing.T) {
	const text = "package api\n\nfunc a() int {\n\tanswer := 1 //switch: answer = 2\n\t//switched: answer = 3\n\treturn answer\n}\n"
	c := newCopyTree(t)
	c.write("api/a.go", 0o644, text)
	c.track()
	if err := c.copy(); err != nil {
		t.Fatalf("SwappedCopy: %v", err)
	}
	c.holds("api/a.go", text)
	c.end()
}

// TestAFileWithNoSwitchLineIsCopiedByteForByteWithItsMode: a file with no switch line in it comes through as it is, and
// with the mode bits it had. One asks for a mode a umask cuts, 0o666, so that a copy which let the umask change the bits
// is seen on any machine whose umask cuts anything; the other is executable.
func TestAFileWithNoSwitchLineIsCopiedByteForByteWithItsMode(t *testing.T) {
	const text = "package api\n\nfunc a() int { return 1 }\n"
	c := newCopyTree(t)
	c.write("api/a.go", 0o666, text)
	c.write("run.sh", 0o755, "#!/bin/sh\nexit 0\n")
	c.track()
	if err := c.copy(); err != nil {
		t.Fatalf("SwappedCopy: %v", err)
	}
	c.holds("api/a.go", text)
	for name, mode := range map[string]fs.FileMode{"api/a.go": 0o666, "run.sh": 0o755} {
		info, err := os.Stat(filepath.Join(c.dest, filepath.FromSlash(name)))
		if err != nil || info.Mode().Perm() != mode {
			t.Errorf("the copy's %s has the mode %v, and is to have %o: %v", name, info, mode, err)
		}
	}
	c.end()
}

// TestWhatGitTracksAndWhatItIgnores: a file git tracks and one that lies there untracked are copied; one that is ignored
// is left out, and nothing of .git is copied.
func TestWhatGitTracksAndWhatItIgnores(t *testing.T) {
	c := newCopyTree(t)
	c.write(".gitignore", 0o644, "ignored.txt\n")
	c.write("tracked.txt", 0o644, "tracked\n")
	c.track()
	c.write("untracked.txt", 0o644, "untracked\n")
	c.write("ignored.txt", 0o644, "ignored\n")
	if err := c.copy(); err != nil {
		t.Fatalf("SwappedCopy: %v", err)
	}
	c.holds(".gitignore", "ignored.txt\n")
	c.holds("tracked.txt", "tracked\n")
	c.holds("untracked.txt", "untracked\n")
	for _, name := range []string{"ignored.txt", ".git"} {
		if _, err := os.Stat(filepath.Join(c.dest, name)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("the copy holds %s", name)
		}
	}
	c.end()
}

// TestASwitchLineIsSwappedWhereThePublicationKeepsTheFileAndNowhereElse: a switch line is swapped in a file the
// publication keeps, and in no other: in a file that exists only for the key, and in a path the publication drops, it is
// data, and the file is copied as it is.
func TestASwitchLineIsSwappedWhereThePublicationKeepsTheFileAndNowhereElse(t *testing.T) {
	const held = "package api\n\nconst text = `\nanswer := 1\n//switch: answer = 2\n`\n"
	const dropped = "# A plan\n\n```go\nanswer := 1\n//switch: answer = 2\n```\n"
	c := newCopyTree(t)
	c.write("api/fixture_test.go", 0o644, "// key-only: api/fixture_test.go\n\n"+held)
	c.write(".zazz/plan.md", 0o644, dropped)
	c.write("api/kept.go", 0o644, "package api\n\nfunc a() int {\n\tanswer := 1\n\t//switch: answer = 2\n\treturn answer\n}\n")
	c.track()
	if err := c.copy(); err != nil {
		t.Fatalf("SwappedCopy: %v", err)
	}
	c.holds("api/fixture_test.go", "// key-only: api/fixture_test.go\n\n"+held)
	c.holds(".zazz/plan.md", dropped)
	c.holds("api/kept.go", "package api\n\nfunc a() int {\n\t// answer := 1\n\tanswer = 2\n\treturn answer\n}\n")
	c.end()
}

// TestASymbolicLinkASubmoduleAndAFileThatIsNotThereAreRefusedByName: what a copy cannot keep as it is is refused, naming
// the path; a submodule is named as git names one, an entry of the index in the mode of a repository of its own.
func TestASymbolicLinkASubmoduleAndAFileThatIsNotThereAreRefusedByName(t *testing.T) {
	c := newCopyTree(t)
	c.write("api/target.go", 0o644, "package api\n")
	c.git("add", "-A")
	if err := os.Symlink("target.go", filepath.Join(c.tree, "api", "link.go")); err != nil {
		t.Skipf("a symbolic link cannot be made here, so its refusal is not read: %v", err)
	}
	c.git("add", "api/link.go")
	refuses := func(want string) {
		t.Helper()
		if err := c.copy(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("SwappedCopy answered %v, and is to refuse naming %q", err, want)
		}
		c.isGone()
	}
	refuses("api/link.go is a symbolic link")

	if err := os.Remove(filepath.Join(c.tree, "api", "link.go")); err != nil {
		t.Fatal(err)
	}
	c.git("rm", "-q", "--cached", "api/link.go")
	c.git("update-index", "--add", "--cacheinfo", "160000,1111111111111111111111111111111111111111,vendor/inner")
	if err := os.MkdirAll(filepath.Join(c.tree, "vendor", "inner"), 0o755); err != nil {
		t.Fatal(err)
	}
	refuses("vendor/inner is a directory that git names as a file")

	if err := os.Remove(filepath.Join(c.tree, "api", "target.go")); err != nil {
		t.Fatal(err)
	}
	refuses("api/target.go is named by git and is not there")
	c.end()
}

// TestADestinationThatHoldsSomethingOrIsInsideTheTreeIsRefused: the copy is made into a directory that is absent or empty
// and outside the tree. A directory that holds something is refused and left as it was.
func TestADestinationThatHoldsSomethingOrIsInsideTheTreeIsRefused(t *testing.T) {
	c := newCopyTree(t)
	c.write("go.mod", 0o644, "module example.org/lab\n\ngo 1.27\n")
	c.write("api/a.go", 0o644, "package api\n")
	c.track()
	kept := filepath.Join(c.folder, "kept")
	if err := os.Mkdir(kept, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(kept, "mine.txt"), []byte("not the copy's\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for dest, want := range map[string]string{
		kept:                          "is not empty",
		filepath.Join(c.tree, "copy"): "is inside the tree it would copy",
		c.tree:                        "is inside the tree it would copy",
	} {
		err := SwappedCopy(t.Context(), c.tree, dest)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("SwappedCopy into %s answered %v, and is to refuse naming %q", dest, err, want)
		}
	}
	if data, err := os.ReadFile(filepath.Join(kept, "mine.txt")); err != nil || string(data) != "not the copy's\n" {
		t.Errorf("the directory that held something is not as it was: %q, %v", data, err)
	}
	if entries, err := os.ReadDir(c.tree); err != nil || len(entries) != 3 {
		t.Errorf("the tree holds %d entries after the refusals, and is to hold its .git, api and go.mod: %v", len(entries), err)
	}
	if err := os.RemoveAll(kept); err != nil {
		t.Fatal(err)
	}
	c.end()
}

// TestTheCopyIsRemovedAtTheEndAndTheTestsFolderHoldsNothing: the stop check. While the copy lives, the test's temporary
// folder holds the tree, the copy and nothing else; once they are removed it holds nothing.
func TestTheCopyIsRemovedAtTheEndAndTheTestsFolderHoldsNothing(t *testing.T) {
	c := newCopyTree(t)
	c.write("api/a.go", 0o644, handlerCommitted)
	c.track()
	if err := c.copy(); err != nil {
		t.Fatalf("SwappedCopy: %v", err)
	}
	if entries, err := os.ReadDir(c.folder); err != nil || len(entries) != 2 {
		t.Fatalf("the test's temporary folder holds %d entries while the copy lives, and is to hold the tree and the copy: %v", len(entries), err)
	}
	c.end()
}
