// key-only: tools/coverage/versions_test.go

package main

import (
	"github.com/zazzcode/VCX-go/tools/groundtruth"
	"strings"
	"testing"
)

func TestVersionsAreOrderedAsSemverOrdersTheVersionsOfAModule(t *testing.T) {
	ordered := []string{
		"v0.0.0",
		"v1.0.0-alpha",
		"v1.0.0-alpha.1",
		"v1.0.0-alpha.beta",
		"v1.0.0-beta",
		"v1.0.0-beta.2",
		"v1.0.0-beta.11",
		"v1.0.0-rc1",
		"v1.0.0",
		"v1.2.3-0.20260101120000-0123456789ab",
		"v1.2.3",
		"v1.2.10",
		"v1.3.0",
		"v1.79.3",
		"v1.80.0",
		"v2.0.0",
		"v10.0.0",
	}
	for i, a := range ordered {
		if compare(a, a) != 0 || before(a, a) {
			t.Errorf("%s is not equal to itself", a)
		}
		for _, b := range ordered[i+1:] {
			if !before(a, b) || before(b, a) || compare(a, b) != -1 || compare(b, a) != 1 {
				t.Errorf("%s is to come before %s, and the order says %d and %d", a, b, compare(a, b), compare(b, a))
			}
		}
	}
}

func TestTheBuildMetadataCountsForNothing(t *testing.T) {
	if compare("v1.0.0+build.1", "v1.0.0") != 0 || before("v1.0.0+build.1", "v1.0.0") || before("v1.0.0", "v1.0.0+build.1") {
		t.Fatalf("v1.0.0+build.1 and v1.0.0 are one version, and the order says %d", compare("v1.0.0+build.1", "v1.0.0"))
	}
}

func TestAVersionNotWrittenAsSemverIsNeverAPatch(t *testing.T) {
	for _, odd := range []string{"", "1.2.3", "v2", "v1.2", "latest", "v1.2.3.4", "v01.2.3", "v1.2.3-", "vX.Y.Z"} {
		if !before(odd, "v1.2.3") || before("v1.2.3", odd) {
			t.Errorf("%q is to come before v1.2.3, and the order says %d and %d", odd, compare(odd, "v1.2.3"), compare("v1.2.3", odd))
		}
	}
	if compare("latest", "") != 0 || before("latest", "") || before("", "latest") {
		t.Error("two that are not versions are neither before the other")
	}
}

func TestTheBuildListIsReadFromWhatGoListWrites(t *testing.T) {
	written := `{"Path":"example.org/lab","Version":"","Main":true,"GoVersion":"1.27"}
{"Path":"example.org/one/v4","Version":"v4.5.0","Time":"2024-01-01T00:00:00Z","Dir":"/where/go/keeps/modules/example.org/one/v4@v4.5.0","GoMod":"/where/go/keeps/modules/cache/download/example.org/one/v4/@v/v4.5.0.mod","GoVersion":"1.21","Sum":"h1:AAAA=","GoModSum":"h1:BBBB=","Indirect":true}
{"Path":"example.org/lab/internal/one","Version":"","Replace":{"Path":"./internal/one","Dir":"/where/the/lab/is/internal/one","GoMod":"/where/the/lab/is/internal/one/go.mod"},"Dir":"/where/the/lab/is/internal/one","GoMod":"/where/the/lab/is/internal/one/go.mod","GoVersion":"1.27"}
{"Path":"example.org/two/v2","Version":"v2.3.0","Retracted":[]}
`
	selected, err := readList([]byte(written))
	if err != nil || text(t, selected) != text(t, map[string]string{"example.org/one/v4": "v4.5.0", "example.org/two/v2": "v2.3.0"}) {
		t.Fatalf("the list read is %s (%v)", text(t, selected), err)
	}
	if selected, err := readList(nil); err != nil || len(selected) != 0 {
		t.Fatalf("nothing written gives %s and %v", text(t, selected), err)
	}
	if _, err := readList([]byte("go: example.org/one/v4@v4.5.0: reading: open: no such file")); err == nil || !strings.Contains(err.Error(), "not its JSON") {
		t.Fatalf("what is not the command's JSON gives %v, and is to be refused", err)
	}
}

func TestTheEnvironmentOfTheCommandHasGOWORKOff(t *testing.T) {
	got := groundtruth.Environment([]string{"PATH=/bin", "GOWORK=/nowhere.work", "HOME=/nowhere"})
	if text(t, got) != text(t, []string{"PATH=/bin", "HOME=/nowhere", "GOWORK=off"}) {
		t.Fatalf("the environment of the command is %s", text(t, got))
	}
}
