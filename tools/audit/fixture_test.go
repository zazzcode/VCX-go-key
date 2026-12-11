// key-only: tools/audit/fixture_test.go

package main

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/zazzcode/VCX-go/tools/groundtruth"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// What govulncheck -json writes over one module, in the shapes the tool writes them: read from its answers of
// v1.10.0 on 2026-12-10. A stream of objects, each of one kind: the configuration, the progress, the advisory, the
// finding and the list of modules. The kinds the reduction keeps nothing of are written short here. One advisory comes
// as three findings when the module is at all three levels: the module alone, the package, and the symbol with its call
// stack, where a position names a file of the machine. The dependencies and the advisories are invented.

const configuration = `{"config":{"protocol_version":"v1.0.0","scanner_name":"govulncheck","scanner_version":"v1.10.0","db":"https://vuln.go.dev","db_last_modified":"2026-12-04T21:12:45Z","go_version":"go1.27.3","scan_level":"symbol","scan_mode":"source"}}`

// answerNothing is an answer without a finding.
const answerNothing = configuration + `
{"progress":{"message":"Scanning your code and P dependencies across 1 module for known vulnerabilities...","timestamp":"2026-12-10T15:00:00.000000Z"}}
{"SBOM":{}}
{"progress":{"message":"No vulnerabilities found.","timestamp":"2026-12-10T15:00:01.000000Z"}}
`

// answerThree is an answer with one dependency at each reachability: a token module whose vulnerable function is
// called, a store module whose package is imported and the symbol not called, and a module that is required alone and
// has no fix.
const answerThree = configuration + `
{"progress":{"message":"Scanning your code and P dependencies across 1 module for known vulnerabilities...","timestamp":"2026-12-10T15:00:00.000000Z"}}
{"osv":{"id":"GO-2024-0001","summary":"A token is returned beside an error.","affected":[{"package":{"name":"example.org/token/v4","ecosystem":"Go"},"ranges":[{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"4.5.1"}]}]}]}}
{"osv":{"id":"GO-2025-0002","summary":"A read goes past the end of a buffer.","affected":[{"package":{"name":"example.org/store/v2","ecosystem":"Go"},"ranges":[{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"2.4.0"}]}]}]}}
{"osv":{"id":"GO-2026-0003","summary":"Parsing takes memory without bound.","affected":[{"package":{"name":"example.org/html","ecosystem":"Go"},"ranges":[{"type":"SEMVER","events":[{"introduced":"0"}]}]}]}}
{"finding":{"osv":"GO-2024-0001","fixed_version":"v4.5.1","trace":[{"module":"example.org/token/v4","version":"v4.5.0"}]}}
{"finding":{"osv":"GO-2024-0001","fixed_version":"v4.5.1","trace":[{"module":"example.org/token/v4","version":"v4.5.0","package":"example.org/token/v4"}]}}
{"finding":{"osv":"GO-2024-0001","fixed_version":"v4.5.1","trace":[{"module":"example.org/token/v4","version":"v4.5.0","package":"example.org/token/v4","function":"Parse","position":{"offset":4821,"filename":"/where/the/module/is/parse.go","line":128,"column":1}},{"module":"example.org/lab","package":"example.org/lab/api","function":"guard","position":{"offset":930,"filename":"/where/the/lab/is/api/guard.go","line":31,"column":9}}]}}
{"finding":{"osv":"GO-2025-0002","fixed_version":"v2.4.0","trace":[{"module":"example.org/store/v2","version":"v2.3.0"}]}}
{"finding":{"osv":"GO-2025-0002","fixed_version":"v2.4.0","trace":[{"module":"example.org/store/v2","version":"v2.3.0","package":"example.org/store/v2/mongo"}]}}
{"finding":{"osv":"GO-2026-0003","trace":[{"module":"example.org/html","version":"v0.9.0"}]}}
{"SBOM":{}}
{"progress":{"message":"Your code is affected by 1 vulnerability from 1 module; 1 vulnerability from 1 module is imported; 1 vulnerability from 1 module is required","timestamp":"2026-12-10T15:00:01.000000Z"}}
`

// answerThreeOtherOrder is answerThree with its findings in another order and without the advisories' texts: the
// reduction is to be the same.
const answerThreeOtherOrder = configuration + `
{"finding":{"osv":"GO-2026-0003","trace":[{"module":"example.org/html","version":"v0.9.0"}]}}
{"finding":{"osv":"GO-2025-0002","fixed_version":"v2.4.0","trace":[{"module":"example.org/store/v2","version":"v2.3.0","package":"example.org/store/v2/mongo"}]}}
{"finding":{"osv":"GO-2025-0002","fixed_version":"v2.4.0","trace":[{"module":"example.org/store/v2","version":"v2.3.0"}]}}
{"finding":{"osv":"GO-2024-0001","fixed_version":"v4.5.1","trace":[{"module":"example.org/token/v4","version":"v4.5.0","package":"example.org/token/v4","function":"Parse","receiver":"","position":{"offset":4821,"filename":"/where/the/module/is/parse.go","line":128,"column":1}},{"module":"example.org/lab","package":"example.org/lab/api","function":"guard","receiver":"","position":{"offset":930,"filename":"/where/the/lab/is/api/guard.go","line":31,"column":9}}]}}
{"finding":{"osv":"GO-2024-0001","fixed_version":"v4.5.1","trace":[{"module":"example.org/token/v4","version":"v4.5.0","package":"example.org/token/v4"}]}}
{"finding":{"osv":"GO-2024-0001","fixed_version":"v4.5.1","trace":[{"module":"example.org/token/v4","version":"v4.5.0"}]}}
{"progress":{"message":"Your code is affected by 1 vulnerability from 1 module; 1 vulnerability from 1 module is imported; 1 vulnerability from 1 module is required","timestamp":"2026-12-10T15:00:01.000000Z"}}
`

// libraryFindings is an advisory of the standard library at its three levels in a module that calls the symbol: the
// module alone, the package, and the symbol, as the tool writes them over a module of this repository.
const libraryFindings = `{"finding":{"osv":"GO-2026-0004","fixed_version":"v1.27.4","trace":[{"module":"stdlib","version":"v1.27.3"}]}}
{"finding":{"osv":"GO-2026-0004","fixed_version":"v1.27.4","trace":[{"module":"stdlib","version":"v1.27.3","package":"net/http"}]}}
{"finding":{"osv":"GO-2026-0004","fixed_version":"v1.27.4","trace":[{"module":"stdlib","version":"v1.27.3","package":"net/http","function":"Read","receiver":"*body","position":{"offset":77021,"filename":"/where/go/is/src/net/http/http.go","line":1209,"column":1}},{"module":"example.org/lab","package":"example.org/lab/api","function":"Client","position":{"offset":2140,"filename":"/where/the/lab/is/api/client.go","line":52,"column":20}}]}}
`

// answerStandardLibrary is the answer of a module that calls the symbol of an advisory of the standard library.
const answerStandardLibrary = configuration + `
{"osv":{"id":"GO-2026-0004","summary":"A server crash.","affected":[{"package":{"name":"stdlib","ecosystem":"Go"},"ranges":[{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"1.26.11"},{"introduced":"1.27.0-0"},{"fixed":"1.27.4"}]}]}]}}
` + libraryFindings + `{"SBOM":{}}
{"progress":{"message":"Your code is affected by 1 vulnerability from the Go standard library","timestamp":"2026-12-10T15:00:01.000000Z"}}
`

// answerStandardLibraryAlone is the answer of a module that requires the standard library's package and does not
// import it: the module alone, as the tool writes it over a module of this repository that holds no package of the lab.
const answerStandardLibraryAlone = configuration + `
{"finding":{"osv":"GO-2026-0004","fixed_version":"v1.27.4","trace":[{"module":"stdlib","version":"v1.27.3"}]}}
{"SBOM":{}}
{"progress":{"message":"Your code is affected by 1 vulnerability from the Go standard library","timestamp":"2026-12-10T15:00:01.000000Z"}}
`

// answerConfigurationAlone is what the tool writes before it stops: a package it cannot load, a database it cannot read.
const answerConfigurationAlone = configuration + "\n"

// answerChanged is answerThree after the tree moved on: the store module is patched and no longer reported, the token
// module's vulnerable symbol is no longer called, and a fourth module has an advisory.
const answerChanged = configuration + `
{"finding":{"osv":"GO-2024-0001","fixed_version":"v4.5.1","trace":[{"module":"example.org/token/v4","version":"v4.5.0"}]}}
{"finding":{"osv":"GO-2024-0001","fixed_version":"v4.5.1","trace":[{"module":"example.org/token/v4","version":"v4.5.0","package":"example.org/token/v4"}]}}
{"finding":{"osv":"GO-2026-0003","trace":[{"module":"example.org/html","version":"v0.9.0"}]}}
{"finding":{"osv":"GO-2027-0005","fixed_version":"v1.0.1","trace":[{"module":"example.org/xml","version":"v1.0.0","package":"example.org/xml","function":"Decode","position":{"offset":390,"filename":"/where/the/module/is/decode.go","line":44,"column":1}},{"module":"example.org/lab","package":"example.org/lab/api","function":"read","position":{"offset":1200,"filename":"/where/the/lab/is/api/read.go","line":18,"column":6}}]}}
`

// The rows the answers reduce to, in the order the reduction gives them.
var (
	rowRequired = Row{Module: "example.org/html", Version: "v0.9.0", Advisory: "GO-2026-0003", Reachability: required}
	rowImported = Row{Module: "example.org/store/v2", Version: "v2.3.0", Advisory: "GO-2025-0002", Fixed: "v2.4.0", Reachability: imported}
	rowCalled   = Row{Module: "example.org/token/v4", Version: "v4.5.0", Advisory: "GO-2024-0001", Fixed: "v4.5.1", Reachability: called}
	rowLibrary  = Row{Module: standard, Version: "go1.27.3", Advisory: "GO-2026-0004", Fixed: "go1.27.4", Reachability: called}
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

// A lab is a repository as the tool reads one, in a directory of the test's own, and the answers its modules give in
// the place of the runner of the command: a module with no answer is one where nothing is found, and a module in lost
// is one whose runner ends with an error. The modules asked of the runner are kept, in order.
type lab struct {
	dir     string
	modules []string
	answers map[string]string
	lost    map[string]bool
	asked   []string
}

// newLab makes a lab of the modules named, the first being the root.
func newLab(t *testing.T, modules ...string) *lab {
	t.Helper()
	return &lab{dir: t.TempDir(), modules: modules, answers: map[string]string{}, lost: map[string]bool{}}
}

// run is the runner of a lab.
func (l *lab) run(ctx context.Context, module string) ([]byte, error) {
	l.asked = append(l.asked, module)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if l.lost[module] {
		return nil, errors.New("govulncheck ended with exit status 2: a package cannot be loaded")
	}
	if answer, is := l.answers[module]; is {
		return []byte(answer), nil
	}
	return []byte(answerNothing), nil
}

// tool is the lab as a tool reads it, with the runner of the lab.
func (l *lab) tool() *Tool {
	return &Tool{root: l.dir, modules: l.modules, run: l.run}
}

// hold writes a snapshot into the lab, as the file under tests/.
func (l *lab) hold(t *testing.T, snapshot *Snapshot) {
	t.Helper()
	l.writeFile(t, groundtruth.Written(snapshot))
}

func (l *lab) writeFile(t *testing.T, data []byte) {
	t.Helper()
	file := filepath.Join(l.dir, filepath.FromSlash(snapshotFile))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatalf("make the folder of the snapshot: %v", err)
	}
	if err := os.WriteFile(file, data, 0o644); err != nil {
		t.Fatalf("write the snapshot: %v", err)
	}
}

// file is what the lab holds under tests/expected-audit.json: nothing when there is no such file.
func (l *lab) file(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(l.dir, filepath.FromSlash(snapshotFile)))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatalf("read the snapshot: %v", err)
	}
	return data
}

// snapshotOf makes a snapshot of the rows each module holds, with nothing let go.
func snapshotOf(rows map[string][]Row) *Snapshot {
	snapshot := &Snapshot{Modules: map[string][]Row{}, Retired: []LetGo{}}
	for module, held := range rows {
		snapshot.Modules[module] = slices.Clone(held)
	}
	return snapshot
}
