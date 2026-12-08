package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// gqlFile is a path under the repository's gql/, from this package's directory.
func gqlFile(names ...string) string {
	return filepath.Join(append([]string{"..", "..", "gql"}, names...)...)
}

// readGql reads a file under gql/.
func readGql(t *testing.T, names ...string) []byte {
	t.Helper()
	data, err := os.ReadFile(gqlFile(names...))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// committedSchema reads the introspection answer as committed and the schema it holds.
func committedSchema(t *testing.T) (*Schema, []byte) {
	t.Helper()
	answer := readGql(t, introspectionName)
	object, err := introspectionObject(answer)
	if err != nil {
		t.Fatal(err)
	}
	schema, err := schemaFromIntrospection(object)
	if err != nil {
		t.Fatal(err)
	}
	return schema, answer
}

// agreed is how many characters two texts share from their start, for an error that shows where they part.
func agreed(a, b string) (int, string) {
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	return i, firstLine(a[i:]) + " | against | " + firstLine(b[i:])
}

// firstLine is the first line of a text.
func firstLine(text string) string {
	line, _, _ := strings.Cut(text, "\n")
	if len(line) > 90 {
		return line[:90] + "…"
	}
	return line
}

// TestTheThreeFilesCarryOneCommit: each of the three files names the commit the others name, and it is a commit's
// full name.
func TestTheThreeFilesCarryOneCommit(t *testing.T) {
	var introspection, routes struct {
		Commit string `json:"commit"`
	}
	if err := json.Unmarshal(readGql(t, introspectionName), &introspection); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(readGql(t, routesName), &routes); err != nil {
		t.Fatal(err)
	}
	printed := readGql(t, schemaName)
	inSchema := regexp.MustCompile(`[0-9a-f]{40}`).FindString(firstLine(string(printed)))
	if inSchema == "" || inSchema != introspection.Commit || inSchema != routes.Commit {
		t.Errorf("the commit named by %s, %s and %s: %q, %q and %q", schemaName, introspectionName, routesName, inSchema, introspection.Commit, routes.Commit)
	}
}

// TestTheSchemaFileIsPrintedFromTheAnswer: gql/schema.graphql is the schema that gql/vcx-nestjs.introspection.json
// holds, printed by the tool under the header of the answer's commit. The two files are written by one command, and
// this is what keeps them saying the same thing.
func TestTheSchemaFileIsPrintedFromTheAnswer(t *testing.T) {
	schema, answer := committedSchema(t)
	var document struct {
		Commit string `json:"commit"`
	}
	if err := json.Unmarshal(answer, &document); err != nil {
		t.Fatal(err)
	}
	want := schemaHeader(document.Commit) + string(printSchema(schema))
	if got := string(readGql(t, schemaName)); got != want {
		at, where := agreed(got, want)
		t.Errorf("the schema file is not what the tool prints from the answer; they part at %d: %s", at, where)
	}
}

// TestThePrintedSchemaReadsBackTheSame: the reader reads gql/schema.graphql, comments and all, to the schema that
// is printed again as the same text. What the printer writes is what the reader was written for.
func TestThePrintedSchemaReadsBackTheSame(t *testing.T) {
	printed := string(readGql(t, schemaName))
	_, body, ok := strings.Cut(printed, "\n\n")
	if !ok {
		t.Fatalf("%s holds no blank line after its header", schemaName)
	}
	schema, err := parseDocuments(map[string]string{schemaName: printed})
	if err != nil {
		t.Fatal(err)
	}
	if again := string(printSchema(schema)); again != body {
		at, where := agreed(again, body)
		t.Errorf("read and printed again, the schema is another text; they part at %d: %s", at, where)
	}
}

// TestTheRoutesFileIsSortedAndNamesItsSource: the routes are by path and then by method, each with a method and a
// path, each saying whether it was read from the OpenAPI document or asked of the GraphQL endpoint, which is there
// twice.
func TestTheRoutesFileIsSortedAndNamesItsSource(t *testing.T) {
	var file routesFile
	if err := json.Unmarshal(readGql(t, routesName), &file); err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(routesSorted(file.Routes)) != fmt.Sprint(file.Routes) {
		t.Errorf("the routes are not by path and then by method")
	}
	from, asked := map[string]int{}, 0
	for _, one := range file.Routes {
		if !strings.HasPrefix(one.Path, "/") || one.Method != strings.ToUpper(one.Method) {
			t.Errorf("a route with no path or a method not in capitals: %+v", one)
		}
		if one.Source == "openapi" {
			from[one.OperationID]++
		} else if one.Source == "asked" {
			asked++
		} else {
			t.Errorf("a route whose source is neither: %+v", one)
		}
	}
	if asked != 2 || !routeIn(file.Routes, Route{Method: "GET", Path: "/graphql"}) || !routeIn(file.Routes, Route{Method: "POST", Path: "/graphql"}) {
		t.Errorf("the GraphQL endpoint is asked as GET and as POST: %d route asked", asked)
	}
	for name, times := range from {
		if times > 1 {
			t.Errorf("%d routes share the operationId %s", times, name)
		}
	}
}

// fakeLab stands in for the first lab on the loopback: it answers the three requests of the snapshot as the lab
// did, the introspection query with the answer committed under gql/ and the OpenAPI document with the fixture of
// testdata. It answers a page on the GraphQL endpoint when page is set, as the lab does.
func fakeLab(t *testing.T, page bool) *httptest.Server {
	t.Helper()
	var answer struct {
		Schema json.RawMessage `json:"__schema"`
	}
	if err := json.Unmarshal(readGql(t, introspectionName), &answer); err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string]map[string]json.RawMessage{"data": {"__schema": answer.Schema}})
	if err != nil {
		t.Fatal(err)
	}
	document, err := os.ReadFile(filepath.Join("testdata", "openapi.json"))
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /graphql":
			var request struct {
				Query string `json:"query"`
			}
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil || !strings.Contains(request.Query, "__schema") {
				http.Error(w, "no introspection query", http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(body)
		case "GET /docs/json":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(document)
		case "GET /graphql":
			if page && strings.HasPrefix(r.Header.Get("Accept"), "text/html") {
				w.Header().Set("Content-Type", "text/html")
				_, _ = w.Write([]byte("<!DOCTYPE html><title>a page</title>"))
				return
			}
			http.Error(w, "not a page", http.StatusBadRequest)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

// snapshotRuns runs the snapshot command against the lab, into a folder of the test's own, and answers its exit, what
// it printed and the folder.
func snapshotRuns(t *testing.T, address, commit string) (int, string, string) {
	t.Helper()
	dir := t.TempDir()
	var out bytes.Buffer
	status := run(t.Context(), []string{"snapshot", "-url", address, "-commit", commit, "-dir", dir}, &out, &out)
	return status, out.String(), dir
}

// TestSnapshotWritesWhatTheLabAnswered: asked by a lab that answers as the first lab did, snapshot writes the two
// schema files as they are committed, byte for byte, and the routes by path and method with the endpoint asked.
func TestSnapshotWritesWhatTheLabAnswered(t *testing.T) {
	server := fakeLab(t, true)
	var document struct {
		Commit string `json:"commit"`
	}
	if err := json.Unmarshal(readGql(t, introspectionName), &document); err != nil {
		t.Fatal(err)
	}
	status, out, dir := snapshotRuns(t, server.URL, document.Commit)
	if status != 0 {
		t.Fatalf("snapshot exit %d:\n%s", status, out)
	}
	if want := "dialed: " + strings.TrimPrefix(server.URL, "http://") + "; looked up: nothing\n"; !strings.Contains(out, want) {
		t.Errorf("the record of the dialer is not in what was printed; %q was expected in:\n%s", want, out)
	}
	for _, name := range []string{schemaName, introspectionName} {
		written, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if want := readGql(t, name); !bytes.Equal(written, want) {
			t.Errorf("%s is written with %d bytes and committed with %d", name, len(written), len(want))
		}
	}
	want := routesFile{
		Commit: document.Commit, OpenAPI: "/docs/json",
		Routes: []Route{
			{Method: "POST", Path: "/api/v1/lab/reset", OperationID: "LabController_reset", Tags: []string{"Lab"}, Source: "openapi"},
			{Method: "DELETE", Path: "/api/v1/me/sessions", OperationID: "SessionsController_remove", Tags: []string{"Sessions"}, Source: "openapi"},
			{Method: "GET", Path: "/api/v1/me/sessions", OperationID: "SessionsController_list", Tags: []string{"Sessions"}, Source: "openapi"},
			{Method: "GET", Path: "/api/v1/users/{id}", OperationID: "UsersController_findOne", Tags: []string{"Users"}, Source: "openapi"},
			{Method: "GET", Path: "/graphql", Source: "asked"},
			{Method: "POST", Path: "/graphql", Source: "asked"},
		},
	}
	var written routesFile
	if err := json.Unmarshal(mustRead(t, filepath.Join(dir, routesName)), &written); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(written, want) {
		t.Errorf("the routes file written is %+v\nand not %+v", written, want)
	}
}

// TestSnapshotRecordsTheEndpointOnceWhenNoPageIsAnswered: a lab that answers no page on the GraphQL endpoint has
// the endpoint once, as the query reached it.
func TestSnapshotRecordsTheEndpointOnceWhenNoPageIsAnswered(t *testing.T) {
	server := fakeLab(t, false)
	status, out, dir := snapshotRuns(t, server.URL, "fbf436ac3923cadae80ccb52078857ea48c9dffb")
	if status != 0 {
		t.Fatalf("snapshot exit %d:\n%s", status, out)
	}
	var written routesFile
	if err := json.Unmarshal(mustRead(t, filepath.Join(dir, routesName)), &written); err != nil {
		t.Fatal(err)
	}
	if routeIn(written.Routes, Route{Method: "GET", Path: "/graphql"}) || !routeIn(written.Routes, Route{Method: "POST", Path: "/graphql"}) {
		t.Errorf("the endpoint is asked as a page, not answered, and asked by the query: %+v", written.Routes)
	}
	if !strings.Contains(out, "asked GET /graphql as a page: 400, and it is no route") {
		t.Errorf("what was printed does not say the page was not answered:\n%s", out)
	}
}

// TestSnapshotStopsWhenTheLabDoesNotAnswer: a lab that answers nothing is stopped at the first request, the exit is
// 2, the status is named, and no file is written.
func TestSnapshotStopsWhenTheLabDoesNotAnswer(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(server.Close)
	status, out, dir := snapshotRuns(t, server.URL, "fbf436ac3923cadae80ccb52078857ea48c9dffb")
	if status != 2 || !strings.Contains(out, "POST /graphql answered 404, not 200") {
		t.Errorf("snapshot exit %d, and what it printed:\n%s", status, out)
	}
	if held, _ := os.ReadDir(dir); len(held) != 0 {
		t.Errorf("the folder holds %v, and nothing was to be written", held)
	}
}

// TestSnapshotRefusesWhatIsNotTheLoopbackOrACommit: an address that is not http on 127.0.0.1 and a port, and a
// commit that is not a commit's full name, end the command before any request is made.
func TestSnapshotRefusesWhatIsNotTheLoopbackOrACommit(t *testing.T) {
	commit := "fbf436ac3923cadae80ccb52078857ea48c9dffb"
	for _, address := range []string{
		"http://localhost:3000", "https://127.0.0.1:3000", "http://127.0.0.1", "http://127.0.0.1:3000/docs",
		"http://user@127.0.0.1:3000", "http://[::1]:3000", "127.0.0.1:3000", "",
	} {
		var out bytes.Buffer
		if status := run(t.Context(), []string{"snapshot", "-url", address, "-commit", commit, "-dir", t.TempDir()}, &out, &out); status != 2 {
			t.Errorf("the address %q: snapshot exit %d, and 2 was expected", address, status)
		}
	}
	for _, args := range [][]string{
		{"snapshot", "-url", "http://127.0.0.1:3000", "-commit", "fbf436a", "-dir", t.TempDir()},
		{"snapshot", "-url", "http://127.0.0.1:3000", "-commit", commit, "-dir", t.TempDir(), "more"},
		{"snapshot", "-url", "http://127.0.0.1:3000", "-commit", commit, "-graphql", "graphql", "-dir", t.TempDir()},
		{"compare"}, {}, {"snapshot", "-help"},
	} {
		var out bytes.Buffer
		if status := run(t.Context(), args, &out, &out); status != 2 {
			t.Errorf("%q: exit %d, and 2 was expected:\n%s", args, status, out.String())
		}
	}
}

// mustRead reads a file, failing the test when it is not there.
func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
