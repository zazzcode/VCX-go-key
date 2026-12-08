package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// commitInLine is a commit's name as the first line of the schema file names it.
var commitInLine = regexp.MustCompile(`[0-9a-f]{40}`)

// checkParity compares the gateway's schema and routes with the snapshots in a folder, reading files only, and names
// each difference. The gateway's side is given: nothing of it is assumed, and nothing is asked of what runs. The
// exit is 1 when a difference is named, and 2 when something could not be read.
func checkParity(ctx context.Context, args []string, stdout, stderr io.Writer) (int, error) {
	if err := ctx.Err(); err != nil {
		return 2, err
	}
	flags := flag.NewFlagSet("check", flag.ContinueOnError)
	flags.SetOutput(stderr)
	dir := flags.String("dir", "gql", "the folder of the snapshots and of the lists of what exists in Go only")
	var schemas list
	flags.Var(&schemas, "schema", "a file of the gateway's schema, in GraphQL's language or an introspection result; may be given more than once")
	routesPath := flags.String("routes", "", "a file of the gateway's routes, JSON as the snapshot's")
	if err := flags.Parse(args); err != nil {
		return 2, err
	}
	if flags.NArg() > 0 {
		return 2, fmt.Errorf("check takes nothing after its flags, and was given %q", flags.Arg(0))
	}
	if len(schemas) == 0 && *routesPath == "" {
		return 2, errors.New("check needs the gateway's schema, -schema, or its routes, -routes")
	}
	snapshot, snapshotRoutes, commit, err := readSnapshot(ctx, *dir)
	if err != nil {
		return 2, err
	}
	fmt.Fprintf(stdout, "snapshot: VCX-nestjs at commit %s, in %s\n", commit, *dir)
	only, err := readGoOnlySchema(ctx, *dir)
	if err != nil {
		return 2, err
	}
	routesOnly, err := readGoOnlyRoutes(ctx, *dir)
	if err != nil {
		return 2, err
	}

	var diffs, summary []string
	if len(schemas) == 0 {
		summary = append(summary, "schema: not compared, no -schema given")
	} else {
		gateway, err := readGatewaySchema(ctx, schemas)
		if err != nil {
			return 2, err
		}
		found, setAside := compareSchemas(snapshot, gateway, only)
		diffs = append(diffs, found...)
		summary = append(summary, result("schema", found, fmt.Sprintf("%d types, %d set aside by %s", len(typesOfBoth(snapshot, gateway)), setAside, goOnlySchemaName)))
	}
	if *routesPath == "" {
		summary = append(summary, "routes: not compared, no -routes given")
	} else {
		gatewayRoutes, err := readRoutes(ctx, *routesPath)
		if err != nil {
			return 2, err
		}
		found, setAside := compareRoutes(snapshotRoutes.Routes, gatewayRoutes.Routes, routesOnly)
		diffs = append(diffs, found...)
		summary = append(summary, result("routes", found, fmt.Sprintf("%d routes, %d set aside by %s", len(snapshotRoutes.Routes), setAside, goOnlyRoutesName)))
	}
	for _, one := range diffs {
		fmt.Fprintln(stdout, one)
	}
	for _, one := range summary {
		fmt.Fprintln(stdout, one)
	}
	if len(diffs) > 0 {
		return 1, nil
	}
	return 0, nil
}

// readSnapshot reads the snapshot's schema, the file the gateway's schema is compared with, its routes, and the
// commit its three files name: one, or it is not read.
func readSnapshot(ctx context.Context, dir string) (*Schema, routesFile, string, error) {
	if err := ctx.Err(); err != nil {
		return nil, routesFile{}, "", err
	}
	printed, err := os.ReadFile(filepath.Join(dir, schemaName))
	if err != nil {
		return nil, routesFile{}, "", err
	}
	schema, err := parseDocuments(map[string]string{schemaName: string(printed)})
	if err != nil {
		return nil, routesFile{}, "", err
	}
	first, _, _ := strings.Cut(string(printed), "\n")
	inSchema := commitInLine.FindString(first)
	if err := ctx.Err(); err != nil {
		return nil, routesFile{}, "", err
	}
	data, err := os.ReadFile(filepath.Join(dir, introspectionName))
	if err != nil {
		return nil, routesFile{}, "", err
	}
	var introspection struct {
		Commit string `json:"commit"`
	}
	if err := json.Unmarshal(data, &introspection); err != nil {
		return nil, routesFile{}, "", fmt.Errorf("%s: %w", introspectionName, err)
	}
	routes, err := readRoutes(ctx, filepath.Join(dir, routesName))
	if err != nil {
		return nil, routesFile{}, "", err
	}
	if !commitPattern.MatchString(inSchema) || introspection.Commit != inSchema || routes.Commit != inSchema {
		return nil, routesFile{}, "", fmt.Errorf("the three files of the snapshot in %s do not name one commit: %s %q, %s %q and %s %q",
			dir, schemaName, inSchema, introspectionName, introspection.Commit, routesName, routes.Commit)
	}
	return schema, routes, inSchema, nil
}

// readGatewaySchema reads the gateway's schema from the files given: those in GraphQL's language as one schema, an
// extension in one reaching the type another defines, and each introspection result beside them.
func readGatewaySchema(ctx context.Context, paths []string) (*Schema, error) {
	gateway := newSchema()
	documents := map[string]string{}
	for _, path := range paths {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		if trimmed := bytes.TrimSpace(data); len(trimmed) > 0 && trimmed[0] == '{' {
			object, err := introspectionObject(data)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
			one, err := schemaFromIntrospection(object)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
			if err := merge(gateway, one); err != nil {
				return nil, err
			}
			continue
		}
		documents[path] = string(data)
	}
	one, err := parseDocuments(documents)
	if err != nil {
		return nil, err
	}
	return gateway, merge(gateway, one)
}

// merge joins a schema to another: the operations, the types and the directives of one to the other's, each once.
func merge(into, from *Schema) error {
	for operation, name := range from.Operations {
		into.Operations[operation] = name
	}
	for name := range from.Types {
		if into.Types[name] != nil {
			return fmt.Errorf("type %s is defined twice", name)
		}
	}
	for name, t := range from.Types {
		into.Types[name] = t
	}
	for _, d := range from.Directives {
		if into.directive(d.Name) != nil {
			return fmt.Errorf("directive @%s is defined twice", d.Name)
		}
		into.Directives = append(into.Directives, d)
	}
	return nil
}

// readGoOnlySchema reads the list of the fields and types that exist in Go only. A list that is not there names
// nothing.
func readGoOnlySchema(ctx context.Context, dir string) (*goOnly, error) {
	data, there, err := readOptional(ctx, filepath.Join(dir, goOnlySchemaName))
	if err != nil || !there {
		return goOnlyFrom(newSchema()), err
	}
	list, err := parseAlone(map[string]string{goOnlySchemaName: string(data)})
	if err != nil {
		return nil, err
	}
	return goOnlyFrom(list), nil
}

// readGoOnlyRoutes reads the list of the routes that exist in Go only. A list that is not there names nothing.
func readGoOnlyRoutes(ctx context.Context, dir string) ([]setAside, error) {
	data, there, err := readOptional(ctx, filepath.Join(dir, goOnlyRoutesName))
	if err != nil || !there {
		return nil, err
	}
	return parseGoOnlyRoutes(string(data))
}

// result is a line of the summary of one comparison: that it agrees and what it covered, or how many differences.
func result(what string, diffs []string, agree string) string {
	if n := len(diffs); n > 0 {
		return fmt.Sprintf("%s: %d difference%s", what, n, plural(n))
	}
	return fmt.Sprintf("%s: the gateway's and the snapshot's agree: %s", what, agree)
}

// plural is an "s" from two on.
func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// A list is a flag given more than once, each value kept.
type list []string

// String is the values joined, for the usage.
func (l *list) String() string {
	return strings.Join(*l, ", ")
}

// Set keeps one value more.
func (l *list) Set(value string) error {
	*l = append(*l, value)
	return nil
}

// readOptional reads a file that may not be there, and says whether it is.
func readOptional(ctx context.Context, path string) ([]byte, bool, error) {
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	}
	return data, err == nil, err
}
