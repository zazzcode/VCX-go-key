package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// readRoutes reads a routes file.
func readRoutes(ctx context.Context, path string) (routesFile, error) {
	var file routesFile
	if err := ctx.Err(); err != nil {
		return file, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return file, err
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return file, fmt.Errorf("%s: %w", path, err)
	}
	if file.Routes == nil {
		return file, fmt.Errorf("%s holds no routes", path)
	}
	for _, one := range file.Routes {
		if one.Method == "" || !strings.HasPrefix(one.Path, "/") {
			return file, fmt.Errorf("%s holds a route with no method or no path: %+v", path, one)
		}
	}
	return file, nil
}

// compareRoutes names each difference between the gateway's routes and the snapshot's, by method and by the shape of
// the path, and counts what the list set aside. A route the gateway registers and the snapshot lacks is no difference
// when gql/go-only-routes.txt names it; a route the snapshot has and the gateway lacks is one, whatever the list says.
// A line of the list that explains nothing is a difference too: it names a route the gateway does not register, or
// one the snapshot has.
func compareRoutes(snapshot, gateway []Route, only []setAside) ([]string, int) {
	var diffs []string
	setAside := 0
	registered := map[string]bool{}
	for _, route := range routesSorted(gateway) {
		key := route.Method + " " + shape(route.Path)
		if registered[key] {
			continue
		}
		registered[key] = true
		switch {
		case routeIn(snapshot, route):
		case setAsideBy(only, route):
			setAside++
		default:
			diffs = append(diffs, fmt.Sprintf("routes: the gateway registers %s %s, which the snapshot has not", route.Method, route.Path))
		}
	}
	for _, route := range routesSorted(snapshot) {
		if !registered[route.Method+" "+shape(route.Path)] {
			diffs = append(diffs, fmt.Sprintf("routes: the snapshot has %s %s, which the gateway does not register", route.Method, route.Path))
		}
	}
	for _, one := range only {
		if one.below {
			if !coversAny(one, gateway) {
				diffs = append(diffs, fmt.Sprintf("routes: go-only-routes.txt names %s, which the gateway does not register", one))
			} else if coversAny(one, snapshot) {
				diffs = append(diffs, fmt.Sprintf("routes: go-only-routes.txt names %s, which the snapshot has too", one))
			}
			continue
		}
		if !routeIn(gateway, Route{Method: one.method, Path: one.path}) {
			diffs = append(diffs, fmt.Sprintf("routes: go-only-routes.txt names %s, which the gateway does not register", one))
		} else if routeIn(snapshot, Route{Method: one.method, Path: one.path}) {
			diffs = append(diffs, fmt.Sprintf("routes: go-only-routes.txt names %s, which the snapshot has too", one))
		}
	}
	return diffs, setAside
}

// coversAny says whether a starred line covers at least one route of the list.
func coversAny(one setAside, routes []Route) bool {
	for _, route := range routes {
		if one.covers(route) {
			return true
		}
	}
	return false
}

// setAsideBy says whether one of the lines sets the route aside.
func setAsideBy(only []setAside, route Route) bool {
	for _, one := range only {
		if one.covers(route) {
			return true
		}
	}
	return false
}
