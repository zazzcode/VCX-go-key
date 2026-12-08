package labtest

import (
	"os"
	"testing"
)

// OwnFolder makes an empty temporary folder of the test's own and makes it the temporary folder of the test: TMPDIR is
// it from here to the test's end, and os.TempDir() reads TMPDIR at each call, in this process and in each one it
// starts. The run's directories are made there and nowhere else, so what the test reads at its close is its own, and no
// directory of another run on the same machine can make it red.
func OwnFolder(tb testing.TB) string {
	tb.Helper()
	folder, err := os.MkdirTemp("", "lab-")
	if err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(func() { _ = os.RemoveAll(folder) })
	tb.Setenv("TMPDIR", folder)
	if os.TempDir() != folder {
		tb.Fatalf("the temporary folder is %s, not the test's folder %s", os.TempDir(), folder)
	}
	return folder
}

// HoldsNothing fails the test when the folder holds an entry, naming what it holds.
func HoldsNothing(tb testing.TB, folder, when string) {
	tb.Helper()
	entries, err := os.ReadDir(folder)
	if err != nil {
		tb.Fatal(err)
	}
	if len(entries) == 0 {
		return
	}
	found := make([]string, len(entries))
	for i, one := range entries {
		found[i] = one.Name()
	}
	tb.Errorf("%s the test's temporary folder holds %q", when, found)
}
