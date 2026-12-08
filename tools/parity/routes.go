package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// A Route is one route of a gateway as a client meets it: a method and a path. What was read beside them, the
// operation's identifier in the OpenAPI document and its tags, names the route in a document.
type Route struct {
	Method      string   `json:"method"`
	Path        string   `json:"path"`
	OperationID string   `json:"operationId,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Source      string   `json:"source,omitempty"`
}

// routesFile is the JSON of a routes snapshot: the routes with the commit they were taken from. The gateway's own
// routes are written the same way, without the commit.
type routesFile struct {
	Commit  string  `json:"commit,omitempty"`
	OpenAPI string  `json:"openapi,omitempty"`
	Routes  []Route `json:"routes"`
}

// The keys an OpenAPI document names an operation by: one for each method.
var openAPIMethods = []string{"get", "put", "post", "delete", "options", "head", "patch", "trace"}

// An operation of an OpenAPI document, as far as a route is named by it.
type operation struct {
	OperationID string   `json:"operationId"`
	Tags        []string `json:"tags"`
}

// routesFromOpenAPI reads the routes of an OpenAPI document: each method of each path, with the operation's
// identifier and its tags. What the document says beside them, the parameters and the responses, is not read.
func routesFromOpenAPI(document []byte) ([]Route, error) {
	var doc struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(document, &doc); err != nil {
		return nil, fmt.Errorf("the OpenAPI document: %w", err)
	}
	if doc.Paths == nil {
		return nil, errors.New("the OpenAPI document holds no paths")
	}
	var routes []Route
	for _, path := range sortedKeys(doc.Paths) {
		for _, method := range openAPIMethods {
			raw, ok := doc.Paths[path][method]
			if !ok {
				continue
			}
			var one operation
			if err := json.Unmarshal(raw, &one); err != nil {
				return nil, fmt.Errorf("%s %s of the OpenAPI document: %w", strings.ToUpper(method), path, err)
			}
			routes = append(routes, Route{
				Method: strings.ToUpper(method), Path: path, OperationID: one.OperationID, Tags: one.Tags, Source: "openapi",
			})
		}
	}
	return routes, nil
}

// routesSorted lists the routes by path, then by method: the order they are written in.
func routesSorted(routes []Route) []Route {
	out := append([]Route{}, routes...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Path != out[j].Path {
			return out[i].Path < out[j].Path
		}
		return out[i].Method < out[j].Method
	})
	return out
}

// shape is a path as a client meets it: each of its parameters by its place and not by its name, so that
// /users/{id}, /users/:id and /users/<id> are one path.
func shape(path string) string {
	parts := strings.Split(path, "/")
	for i, part := range parts {
		wrapped := len(part) >= 2 && (strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") || strings.HasPrefix(part, "<") && strings.HasSuffix(part, ">"))
		if wrapped || strings.HasPrefix(part, ":") {
			parts[i] = "{}"
		}
	}
	return strings.Join(parts, "/")
}

// routeIn says whether the routes hold the route, by method and by the shape of the path.
func routeIn(routes []Route, route Route) bool {
	for _, one := range routes {
		if one.Method == route.Method && shape(one.Path) == shape(route.Path) {
			return true
		}
	}
	return false
}

// A setAside is one line of gql/go-only-routes.txt: a method and a path, or a method and the start of a path, which a
// star ends: that route and every route under it. The path is kept as the list writes it; a route is met by the
// shape of it.
type setAside struct {
	method string
	path   string // as the list writes it, the star included
	below  bool   // a star ends the path: the route and every route under it
}

// covers says whether the route is the one set aside, or one under it.
func (a setAside) covers(route Route) bool {
	return a.method == route.Method && a.matches(shape(route.Path))
}

// matches says whether the shape of a path is the line's, or under the line's when a star ends it.
func (a setAside) matches(path string) bool {
	if a.below {
		return strings.HasPrefix(path, shape(strings.TrimSuffix(a.path, "*")))
	}
	return path == shape(a.path)
}

// String is the line as the list writes it.
func (a setAside) String() string {
	return a.method + " " + a.path
}

// methods are the methods a line of the list may name.
var methods = []string{"GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "TRACE", "CONNECT"}

// parseGoOnlyRoutes reads the list of the routes that exist in Go only: one route a line, a method and a path, with
// what begins a comment and blank lines left out. A line written twice fails.
func parseGoOnlyRoutes(text string) ([]setAside, error) {
	var list []setAside
	seen := map[string]bool{}
	for n, line := range strings.Split(text, "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) == 0 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		if len(fields) != 2 || !contains(methods, fields[0]) || !strings.HasPrefix(fields[1], "/") {
			return nil, fmt.Errorf("line %d: a route is a method and a path, %q is not one", n+1, line)
		}
		one := setAside{method: fields[0], path: fields[1]}
		one.below = strings.HasSuffix(one.path, "*")
		if seen[one.String()] {
			return nil, fmt.Errorf("line %d: %s is written twice", n+1, one)
		}
		seen[one.String()] = true
		list = append(list, one)
	}
	return list, nil
}
