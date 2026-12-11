package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
)

// The names of the files under gql/.
const (
	schemaName        = "schema.graphql"
	introspectionName = "vcx-nestjs.introspection.json"
	routesName        = "vcx-nestjs.routes.json"
	goOnlySchemaName  = "go-only.graphql"
	goOnlyRoutesName  = "go-only-routes.txt"
)

// A commit is forty hexadecimal digits, as Git names one in full.
var commitPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)

// takeSnapshot asks the lab what it serves, in three requests, and writes the three files with the commit.
func takeSnapshot(ctx context.Context, args []string, stdout, stderr io.Writer) (int, error) {
	flags := flag.NewFlagSet("snapshot", flag.ContinueOnError)
	flags.SetOutput(stderr)
	address := flags.String("url", "", "where VCX-nestjs runs: http, on 127.0.0.1 and a port")
	commit := flags.String("commit", "", "the commit VCX-nestjs runs at")
	dir := flags.String("dir", "gql", "the folder the three files are written to")
	graphql := flags.String("graphql", "/graphql", "where its gateway answers GraphQL")
	openapi := flags.String("openapi", "/docs/json", "where its gateway serves its OpenAPI document")
	if err := flags.Parse(args); err != nil {
		return 2, err
	}
	if flags.NArg() > 0 {
		return 2, fmt.Errorf("snapshot takes nothing after its flags, and was given %q", flags.Arg(0))
	}
	if !commitPattern.MatchString(*commit) {
		return 2, fmt.Errorf("the commit %q is not forty hexadecimal digits", *commit)
	}
	if !strings.HasPrefix(*graphql, "/") || !strings.HasPrefix(*openapi, "/") {
		return 2, fmt.Errorf("the paths %q and %q must begin with a slash", *graphql, *openapi)
	}
	l, err := newLab(*address)
	if err != nil {
		return 2, err
	}

	// The schema: the introspection query, answered with the whole schema.
	request, err := introspectionRequest()
	if err != nil {
		return 2, err
	}
	status, answer, err := l.ask(ctx, http.MethodPost, *graphql, "application/json", request)
	if err != nil {
		return 2, fmt.Errorf("POST %s: %w", *graphql, err)
	}
	if status != http.StatusOK {
		return 2, fmt.Errorf("POST %s answered %d, not 200: %s", *graphql, status, head(string(answer), 200))
	}
	object, err := introspectionObject(answer)
	if err != nil {
		return 2, fmt.Errorf("POST %s: %w", *graphql, err)
	}
	schema, err := schemaFromIntrospection(object)
	if err != nil {
		return 2, err
	}
	var value any
	decoder := json.NewDecoder(bytes.NewReader(object))
	decoder.UseNumber() // a number stays as it was written
	if err := decoder.Decode(&value); err != nil {
		return 2, fmt.Errorf("POST %s: %w", *graphql, err)
	}
	fmt.Fprintf(stdout, "asked POST %s, the introspection query: 200, %d types of the lab and %d of introspection's, %d directives\n",
		*graphql, len(schema.typeNames()), countTypes(value)-len(schema.typeNames()), len(schema.Directives))

	// The routes: the OpenAPI document, which holds every route a controller mapped.
	status, document, err := l.ask(ctx, http.MethodGet, *openapi, "application/json", nil)
	if err != nil {
		return 2, fmt.Errorf("GET %s: %w", *openapi, err)
	}
	if status != http.StatusOK {
		return 2, fmt.Errorf("GET %s answered %d, not 200: %s", *openapi, status, head(string(document), 200))
	}
	routes, err := routesFromOpenAPI(document)
	if err != nil {
		return 2, fmt.Errorf("GET %s: %w", *openapi, err)
	}
	fmt.Fprintf(stdout, "asked GET %s, the OpenAPI document: 200, %d routes on %d paths\n", *openapi, len(routes), countPaths(routes))

	// The GraphQL endpoint itself, which the document does not hold: the query reached it, and it is asked for a page.
	status, _, err = l.ask(ctx, http.MethodGet, *graphql, "text/html", nil)
	if err != nil {
		return 2, fmt.Errorf("GET %s: %w", *graphql, err)
	}
	asked := []string{http.MethodPost + " " + *graphql}
	for _, route := range []Route{{Method: http.MethodPost, Path: *graphql, Source: "asked"}, {Method: http.MethodGet, Path: *graphql, Source: "asked"}} {
		if route.Method == http.MethodGet && status != http.StatusOK {
			fmt.Fprintf(stdout, "asked GET %s as a page: %d, and it is no route\n", *graphql, status)
			continue
		}
		if !routeIn(routes, route) {
			routes = append(routes, route)
		}
		if route.Method == http.MethodGet {
			asked = append(asked, http.MethodGet+" "+*graphql)
		}
	}
	fmt.Fprintf(stdout, "the GraphQL endpoint, which the document does not hold, recorded as a route: %s\n", strings.Join(asked, ", "))
	routes = routesSorted(routes)

	introspectionJSON, err := encoded(introspectionDocument{Commit: *commit, Schema: value})
	if err != nil {
		return 2, err
	}
	routesJSON, err := encoded(routesFile{Commit: *commit, OpenAPI: *openapi, Routes: routes})
	if err != nil {
		return 2, err
	}
	header := schemaHeader(*commit)
	files := []struct {
		name string
		data []byte
	}{
		{schemaName, append([]byte(header), printSchema(schema)...)},
		{introspectionName, introspectionJSON},
		{routesName, routesJSON},
	}
	fmt.Fprintf(stdout, "dialed: %s; looked up: %s\n", listed(l.record.Dialed()), listed(l.record.LookedUp()))
	for _, one := range files {
		path := filepath.Join(*dir, one.name)
		if err := writeFile(path, one.data); err != nil {
			return 2, err
		}
		fmt.Fprintf(stdout, "wrote %s: %d bytes, sha256 %x\n", path, len(one.data), sha256.Sum256(one.data))
	}
	return 0, nil
}

// schemaHeader is what stands at the top of the schema file: the commit the schema was taken at, in two lines of
// comment, and a blank line.
func schemaHeader(commit string) string {
	return fmt.Sprintf("# VCX-nestjs at commit %s: its schema as its gateway answered introspection, printed by `go tool parity snapshot`.\n"+
		"# The answer itself is in %s. The tool writes this file: do not edit.\n\n", commit, introspectionName)
}

// An introspectionDocument is what the file of the introspection answer holds: the commit above the __schema object.
type introspectionDocument struct {
	Commit string `json:"commit"`
	Schema any    `json:"__schema"`
}

// introspectionRequest is the body of the request that asks the introspection query.
func introspectionRequest() ([]byte, error) {
	return json.Marshal(map[string]string{"operationName": "ParityIntrospection", "query": introspectionQuery})
}

// encoded is a value as a JSON file is written: indented by two, an object's keys by name, no character escaped but
// those JSON must escape, a line feed at the end.
func encoded(value any) ([]byte, error) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// countTypes is the number of types an introspection object holds, introspection's own included.
func countTypes(value any) int {
	if schema, ok := value.(map[string]any); ok {
		if types, ok := schema["types"].([]any); ok {
			return len(types)
		}
	}
	return 0
}

// countPaths is the number of distinct paths of the routes.
func countPaths(routes []Route) int {
	paths := map[string]bool{}
	for _, one := range routes {
		paths[one.Path] = true
	}
	return len(paths)
}

// listed is a record's list for a line, or that it is empty.
func listed(items []string) string {
	if len(items) == 0 {
		return "nothing"
	}
	return strings.Join(items, ", ")
}
