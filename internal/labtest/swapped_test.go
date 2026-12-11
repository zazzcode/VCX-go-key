package labtest

import (
	"runtime/debug"
	"slices"
	"strings"
	"testing"
)

// TestSwappedSaysWhetherTheBuildTagWasGiven: without the build tag `swapped`, Swapped is false; with it, true. What it is
// read against is the go command's own record of the tags the test binary was built with.
func TestSwappedSaysWhetherTheBuildTagWasGiven(t *testing.T) {
	built, ok := debug.ReadBuildInfo()
	if !ok {
		t.Fatal("this binary holds no record of how it was built")
	}
	given := false
	for _, setting := range built.Settings {
		if setting.Key == "-tags" && slices.Contains(strings.Split(setting.Value, ","), "swapped") {
			given = true
		}
	}
	if Swapped != given {
		t.Errorf("Swapped is %t, and the test binary was built with the tag swapped given %t", Swapped, given)
	}
}
