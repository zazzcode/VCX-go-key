// key-only: tools/groundtruth/groundtruth_test.go

package groundtruth

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestEnvironmentTakesAWorkspaceOutAndPutsTheOffIn: a GOWORK named by the environment is not read.
func TestEnvironmentTakesAWorkspaceOutAndPutsTheOffIn(t *testing.T) {
	got := Environment([]string{"PATH=/bin", "GOWORK=/nowhere.work", "HOME=/nowhere", "GOWORK="})
	if text := strings.Join(got, " "); text != "PATH=/bin HOME=/nowhere GOWORK=off" {
		t.Fatalf("the environment is %q", text)
	}
}

// TestOrNoneNamesTheValueOrTheWord: a value stands, and the word stands where it is empty.
func TestOrNoneNamesTheValueOrTheWord(t *testing.T) {
	if OrNone("v1.2.3", "nothing") != "v1.2.3" || OrNone("", "none") != "none" {
		t.Fatalf("OrNone answered %q and %q", OrNone("v1.2.3", "nothing"), OrNone("", "none"))
	}
}

// TestReadSnapshotReadsTheFileAndAnswersWhatIsWrongWithIt: an absent file is not there; one that is there is read, with
// what it leaves out read as empty; one that is no JSON is named; a context that has ended, its error.
func TestReadSnapshotReadsTheFileAndAnswersWhatIsWrongWithIt(t *testing.T) {
	file := filepath.Join(t.TempDir(), "expected.json")
	if held, there, err := ReadSnapshot(t.Context(), file); held != nil || there || err != nil {
		t.Fatalf("an absent file: %v, %v, %v; nil, false and nil were expected", held, there, err)
	}
	text := `{"modules":{".":[{"module":"golang.org/x/net","version":"v1.0.0","advisory":"GO-2024-0001","fixed":"v1.0.1","reachability":"called"}],"accounts":null},"retired":[{"in":"trading","module":"stdlib","version":"go1.27.3","advisory":"GO-2026-0002","reachability":"required"}]}`
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	held, there, err := ReadSnapshot(t.Context(), file)
	if err != nil || !there || len(held.Modules) != 2 || held.Modules["accounts"] == nil || len(held.Retired) != 1 || held.Retired[0].In != "trading" || held.Retired[0].Reachability != "required" {
		t.Fatalf("the file as written: %+v, %v, %v", held, there, err)
	}
	if data := Written(held); !strings.HasSuffix(string(data), "\n") || !strings.Contains(string(data), "\n  \"modules\": {") || strings.Contains(string(data), "\\u003c") {
		t.Errorf("as written:\n%s", data)
	}
	if err := os.WriteFile(file, []byte("[]"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, there, err := ReadSnapshot(t.Context(), file); err == nil || !strings.Contains(err.Error(), "is not what audit update writes: ") || !there {
		t.Errorf("a file that is no snapshot: %v, %v; an error was expected", err, there)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := ReadSnapshot(ctx, file); !errors.Is(err, context.Canceled) {
		t.Errorf("a context that has ended: %v; context.Canceled was expected in it", err)
	}
}
