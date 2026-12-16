//go:build collections

package collections

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/tools/modules"
)

// TestEveryCollectionAnswersWhatTheLabServes: the lab started on ports nothing holds; a Postman environment written
// into a temporary folder of the test's own, with the gateway's address of the run and two tokens minted in memory, one
// of a user of the fake data and one of its administrator; every collection under postman/ run once by Newman through
// npx, from a folder of its own beside the environment; each exit read and each assertion that did not hold named with
// its collection and its request; then the lab stopped under the stop check, which fails the test when the stop answers
// an error, when an engine process is still alive, or when a directory of the run or of the test remains. The first run
// on a machine fetches Newman's package into npx's own cache: the one request the suite makes beyond the loopback.
func TestEveryCollectionAnswersWhatTheLabServes(t *testing.T) {
	h := start(t)
	// Node keeps the cache of the scripts it compiles under the temporary folder, which the test has made its own. The
	// suite turns that cache off for the commands it starts, and the folder of the test holds after the run what the lab
	// made and removed.
	t.Setenv("NODE_DISABLE_COMPILE_CACHE", "1")
	root, err := modules.RootDirectory(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	committed, err := readEnvironment(filepath.Join(root, folder, environmentFile))
	if err != nil {
		t.Fatal(err)
	}
	alice, ok := labdata.ByID("u-alice")
	if !ok {
		t.Fatal("the fake data has no alice")
	}
	admin, ok := labdata.ByID("u-admin")
	if !ok {
		t.Fatal("the fake data has no administrator")
	}
	files := t.TempDir() // under the folder of the test, and gone before the stop check reads it
	of := committed.of(map[string]string{"gatewayUrl": h.lab.URL(), "accessToken": h.token(t, alice), "adminToken": h.token(t, admin)})
	environment := filepath.Join(files, environmentFile)
	if err := os.WriteFile(environment, of.bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	list, err := collections(t.Context(), root)
	if err != nil || len(list) == 0 {
		t.Fatalf("the collections under %s: %q, %v; at least one was expected", folder, list, err)
	}
	for _, name := range list {
		dir := filepath.Join(files, strings.TrimSuffix(filepath.Base(name), collectionSuffix))
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		got, err := under(t.Context(), runCommand, dir, filepath.Join(root, folder, filepath.FromSlash(name)), environment)
		t.Logf("%s: %d request(s) made, %d assertion(s) run, %d not held; the last line Newman wrote: %s", got.Collection, got.Requests, got.Assertions, len(got.Failures), got.Last)
		for _, one := range got.Failures {
			t.Errorf("%s, %s", got.Collection, one)
		}
		if err != nil {
			t.Errorf("%v", err)
		}
	}
}
