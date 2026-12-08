package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fixture is a path under the folder of the checker's fixtures.
func fixture(names ...string) string {
	return filepath.Join(append([]string{"testdata", "parity"}, names...)...)
}

// A checkCase is one run of check on the fixtures: what is changed, as a text replaced in a file, on the gateway's
// side, in the lists or in the snapshot; the exit expected; and what the output is to name.
type checkCase struct {
	name                                        string
	gateway, routes, list, routesList, snapshot [2]string
	exit                                        int
	holds                                       []string
}

// readFixture reads a file of the fixtures, failing the test when it is not there.
func readFixture(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// changed is a text with one text replaced by another; the replacement must find what it replaces.
func changed(t *testing.T, text string, by [2]string) string {
	t.Helper()
	if by[0] == "" {
		return text
	}
	if !strings.Contains(text, by[0]) {
		t.Fatalf("the fixture holds not %q, which the case replaces", by[0])
	}
	return strings.Replace(text, by[0], by[1], 1)
}

// write puts a text in a file of a folder of the test's own, and answers its path.
func write(t *testing.T, dir, name, text string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestCheckNamesEachDifference: on the fixtures, check says agree when all agrees, with what it set aside, and names
// each difference when there is one: the field, the argument, the type, the enum value, the input field, the route,
// the method, and what a list names that explains nothing. The first seven cases are the seven the brief names.
func TestCheckNamesEachDifference(t *testing.T) {
	const field = "  fast(amount: Int!): Int!\n"
	const reset = "    {\"method\": \"POST\", \"path\": \"/api/v1/lab/reset\"},\n"
	for _, one := range []checkCase{
		{
			name: "two schemas equal",
			holds: []string{
				"schema: the gateway's and the snapshot's agree: 7 types, 1 set aside by go-only.graphql",
				"routes: the gateway's and the snapshot's agree: 6 routes, 2 set aside by go-only-routes.txt",
			},
		},
		{
			name:    "one field removed",
			gateway: [2]string{"  markets: [Market!]!\n", ""},
			exit:    1,
			holds:   []string{"schema: the snapshot has field Query.markets, which the gateway's schema has not", "schema: 1 difference\n"},
		},
		{
			name:    "one argument's type changed",
			gateway: [2]string{"limit: Int = 20", "limit: String = 20"},
			exit:    1,
			holds:   []string{"schema: argument limit of Query.users is Int in the snapshot and String in the gateway's schema"},
		},
		{
			name:   "one route removed",
			routes: [2]string{reset, ""},
			exit:   1,
			holds:  []string{"routes: the snapshot has POST /api/v1/lab/reset, which the gateway does not register", "routes: 1 difference\n"},
		},
		{
			name:   "one route's method changed",
			routes: [2]string{"\"method\": \"POST\", \"path\": \"/api/v1/lab/reset\"", "\"method\": \"PUT\", \"path\": \"/api/v1/lab/reset\""},
			exit:   1,
			holds: []string{
				"routes: the gateway registers PUT /api/v1/lab/reset, which the snapshot has not",
				"routes: the snapshot has POST /api/v1/lab/reset, which the gateway does not register",
				"routes: 2 differences\n",
			},
		},
		{
			name: "a Go-only operation in the gateway and not in the snapshot",
			holds: []string{
				"7 types, 1 set aside by go-only.graphql",
				"6 routes, 2 set aside by go-only-routes.txt",
			},
		},
		{
			name:    "one present in the snapshot and missing from the gateway",
			gateway: [2]string{"  user(id: ID!, verbose: Boolean = false): User\n", ""},
			list:    [2]string{field, "  user(id: ID!, verbose: Boolean = false): User\n"},
			exit:    1,
			holds:   []string{"schema: the snapshot has field Query.user, which the gateway's schema has not"},
		},
		{
			name:    "an operation added to the gateway and listed nowhere",
			gateway: [2]string{"  markets: [Market!]!\n", "  markets: [Market!]!\n  extra: Int\n"},
			exit:    1,
			holds:   []string{"schema: the gateway's schema has field Query.extra, which the snapshot has not"},
		},
		{
			name:  "a listed operation the snapshot serves too",
			list:  [2]string{"extend type Mutation {\n" + field, "extend type Query {\n  markets: [Market!]!\n"},
			exit:  1,
			holds: []string{"schema: go-only.graphql names Query.markets, which the snapshot has too"},
		},
		{
			name:  "a listed operation the gateway has not",
			list:  [2]string{field, field + "  later: Int\n"},
			exit:  1,
			holds: []string{"schema: go-only.graphql names Mutation.later, which the gateway's schema has not"},
		},
		{
			name:    "a nullability changed",
			gateway: [2]string{"markets: [Market!]!", "markets: [Market!]"},
			exit:    1,
			holds:   []string{"schema: field Query.markets is [Market!]! in the snapshot and [Market!] in the gateway's schema"},
		},
		{
			name:    "a default value changed",
			gateway: [2]string{"verbose: Boolean = false", "verbose: Boolean = true"},
			exit:    1,
			holds:   []string{"schema: argument verbose of Query.user has the default false in the snapshot and true in the gateway's schema"},
		},
		{
			name:    "an enum value the gateway has not",
			gateway: [2]string{"  USER\n", ""},
			exit:    1,
			holds:   []string{"schema: the snapshot has value USER of enum Role, which the gateway's schema has not"},
		},
		{
			name:    "an input field added by the gateway",
			gateway: [2]string{"  limit: Int = 10\n", "  limit: Int = 10\n  page: Int\n"},
			exit:    1,
			holds:   []string{"schema: the gateway's schema has input field Filter.page, which the snapshot has not"},
		},
		{
			name:    "the mutation type has another name",
			gateway: [2]string{"mutation: Mutation", "mutation: Changes"},
			exit:    1,
			holds:   []string{"schema: the mutation type is Mutation in the snapshot and Changes in the gateway's schema"},
		},
		{
			name:   "a parameter named otherwise",
			routes: [2]string{"/api/v1/users/:id", "/api/v1/users/{userId}"},
			holds:  []string{"routes: the gateway's and the snapshot's agree"},
		},
		{
			name:       "a listed route the snapshot serves too",
			routesList: [2]string{"POST /api/v1/extra\n", "POST /api/v1/extra\nGET /api/v1/markets\n"},
			exit:       1,
			holds:      []string{"routes: go-only-routes.txt names GET /api/v1/markets, which the snapshot has too"},
		},
		{
			name:       "a listed route the gateway does not register",
			routesList: [2]string{"POST /api/v1/extra\n", "POST /api/v1/extra\nDELETE /api/v1/gone\n"},
			exit:       1,
			holds:      []string{"routes: go-only-routes.txt names DELETE /api/v1/gone, which the gateway does not register"},
		},
		{
			name:   "a starred route the gateway registers nothing under",
			routes: [2]string{"    {\"method\": \"GET\", \"path\": \"/debug/pprof/cmdline\"},\n", ""},
			exit:   1,
			holds:  []string{"routes: go-only-routes.txt names GET /debug/pprof/*, which the gateway does not register"},
		},
	} {
		t.Run(one.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, schemaName, changed(t, readFixture(t, fixture(schemaName)), one.snapshot))
			for _, name := range []string{introspectionName, routesName} {
				write(t, dir, name, readFixture(t, fixture(name)))
			}
			write(t, dir, goOnlySchemaName, changed(t, readFixture(t, fixture(goOnlySchemaName)), one.list))
			list := write(t, dir, "gateway-go-only.graphql", readFixture(t, fixture(goOnlySchemaName)))
			write(t, dir, goOnlyRoutesName, changed(t, readFixture(t, fixture(goOnlyRoutesName)), one.routesList))
			gateway := write(t, dir, "gateway.graphql", changed(t, readFixture(t, fixture("gateway.graphql")), one.gateway))
			routes := write(t, dir, "gateway-routes.json", changed(t, readFixture(t, fixture("gateway-routes.json")), one.routes))
			var out bytes.Buffer
			exit := run(t.Context(), []string{"check", "-dir", dir, "-schema", gateway, "-schema", list, "-routes", routes}, &out, &out)
			if exit != one.exit {
				t.Errorf("check exit %d, and %d was expected:\n%s", exit, one.exit, out.String())
			}
			for _, holds := range one.holds {
				if !strings.Contains(out.String(), holds) {
					t.Errorf("the output does not name %q:\n%s", holds, out.String())
				}
			}
			if one.exit == 0 && strings.Contains(out.String(), "difference") {
				t.Errorf("the output names a difference, and the exit is 0:\n%s", out.String())
			}
			if one.exit == 1 && !strings.Contains(out.String(), " difference\n") && !strings.Contains(out.String(), " differences\n") {
				t.Errorf("the exit is 1, and the summary counts no difference:\n%s", out.String())
			}
		})
	}
}

// TestCheckReadsTheGatewayAsIntrospectionAnswersIt: the gateway's schema may be an introspection result. A snapshot
// folder is made of one: the schema printed from the answer is its schema file, and the answer, wrapped as a server
// gives it, is the gateway's side. Check finds them equal, by the two ways of reading a schema. Only the schema is
// compared: no routes are given.
func TestCheckReadsTheGatewayAsIntrospectionAnswersIt(t *testing.T) {
	const commit = "2222222222222222222222222222222222222222"
	schema, err := schemaFromIntrospection([]byte(smallSchema))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write(t, dir, schemaName, schemaHeader(commit)+string(printSchema(schema)))
	write(t, dir, introspectionName, `{"commit": "`+commit+`"}`)
	write(t, dir, routesName, `{"commit": "`+commit+`", "routes": []}`)
	answer := write(t, t.TempDir(), "answer.json", `{"data":{"__schema":`+strings.Replace(smallSchema, `"types": [`, `"types": [{"kind":"SCALAR","name":"String"},{"kind":"SCALAR","name":"Int"},{"kind":"SCALAR","name":"Boolean"},{"kind":"SCALAR","name":"ID"},{"kind":"SCALAR","name":"Float"},`, 1)+`}}`)
	var out bytes.Buffer
	exit := run(t.Context(), []string{"check", "-dir", dir, "-schema", answer}, &out, &out)
	if exit != 0 || !strings.Contains(out.String(), "schema: the gateway's and the snapshot's agree: 5 types, 0 set aside by go-only.graphql") ||
		!strings.Contains(out.String(), "routes: not compared, no -routes given") || !strings.Contains(out.String(), "snapshot: VCX-nestjs at commit "+commit+", in ") {
		t.Errorf("check exit %d, and the two forms of one schema agree:\n%s", exit, out.String())
	}
}

// TestCheckStopsWhenItCannotRead: what is not given or not read ends the command with the exit 2, naming it, and
// nothing is compared; what is not given of the two sides is said not compared.
func TestCheckStopsWhenItCannotRead(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{schemaName, introspectionName, routesName, goOnlySchemaName, goOnlyRoutesName, "gateway.graphql", "gateway-routes.json"} {
		write(t, dir, name, readFixture(t, fixture(name)))
	}
	gateway, routes := filepath.Join(dir, "gateway.graphql"), filepath.Join(dir, "gateway-routes.json")
	for _, one := range []struct {
		args  []string
		named string
	}{
		{[]string{"check"}, "check needs the gateway's schema"},
		{[]string{"check", "-dir", dir, "-schema", gateway, "-other", "x"}, "flag provided but not defined"},
		{[]string{"check", "-dir", dir, "-schema", gateway, "more"}, "check takes nothing after its flags"},
		{[]string{"check", "-dir", dir, "-schema", filepath.Join(dir, "not-there.graphql")}, "no such file"},
		{[]string{"check", "-dir", dir, "-schema", filepath.Join(dir, routesName), "-routes", routes}, "the introspection result holds no __schema"},
	} {
		var out bytes.Buffer
		if exit := run(t.Context(), one.args, &out, &out); exit != 2 || !strings.Contains(out.String(), one.named) {
			t.Errorf("%q: exit %d, and the exit 2 naming %q was expected:\n%s", one.args, exit, one.named, out.String())
		}
	}
	other := t.TempDir()
	write(t, other, routesName, strings.Replace(readFixture(t, fixture(routesName)), strings.Repeat("1", 40), strings.Repeat("2", 40), 1))
	for _, name := range []string{schemaName, introspectionName} {
		write(t, other, name, readFixture(t, fixture(name)))
	}
	var out bytes.Buffer
	if exit := run(t.Context(), []string{"check", "-dir", other, "-schema", gateway, "-routes", routes}, &out, &out); exit != 2 ||
		!strings.Contains(out.String(), "do not name one commit") {
		t.Errorf("a snapshot whose files name two commits: exit %d, and 2 was expected:\n%s", exit, out.String())
	}
	badList := t.TempDir()
	for _, name := range []string{schemaName, introspectionName, routesName, goOnlySchemaName} {
		write(t, badList, name, readFixture(t, fixture(name)))
	}
	write(t, badList, goOnlyRoutesName, "GETT /api/v1/x\n")
	out.Reset()
	if exit := run(t.Context(), []string{"check", "-dir", badList, "-schema", gateway}, &out, &out); exit != 2 ||
		!strings.Contains(out.String(), "line 1: a route is a method and a path") {
		t.Errorf("a list that is not read: exit %d, and 2 naming the line was expected:\n%s", exit, out.String())
	}
	out.Reset()
	if exit := run(t.Context(), []string{"check", "-dir", dir, "-routes", routes}, &out, &out); exit != 0 || !strings.Contains(out.String(), "schema: not compared, no -schema given") {
		t.Errorf("the routes alone: exit %d, and 0 with the schema said not compared was expected:\n%s", exit, out.String())
	}
	out.Reset()
	if exit := run(t.Context(), []string{"check", "-dir", dir, "-schema", gateway, "-schema", filepath.Join(dir, goOnlySchemaName)}, &out, &out); exit != 0 ||
		!strings.Contains(out.String(), "routes: not compared, no -routes given") {
		t.Errorf("the schema alone: exit %d, and 0 with the routes said not compared was expected:\n%s", exit, out.String())
	}
}
