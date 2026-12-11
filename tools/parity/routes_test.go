package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The routes of the OpenAPI fixture, by path and then by method.
var fixtureRoutes = []Route{
	{Method: "POST", Path: "/api/v1/lab/reset", OperationID: "LabController_reset", Tags: []string{"Lab"}, Source: "openapi"},
	{Method: "DELETE", Path: "/api/v1/me/sessions", OperationID: "SessionsController_remove", Tags: []string{"Sessions"}, Source: "openapi"},
	{Method: "GET", Path: "/api/v1/me/sessions", OperationID: "SessionsController_list", Tags: []string{"Sessions"}, Source: "openapi"},
	{Method: "GET", Path: "/api/v1/users/{id}", OperationID: "UsersController_findOne", Tags: []string{"Users"}, Source: "openapi"},
}

// TestRoutesAreReadFromAnOpenAPIDocument: each method of each path of the document is a route, with the operation's
// identifier and its tags; what stands beside them, the parameters and the responses, is not read.
func TestRoutesAreReadFromAnOpenAPIDocument(t *testing.T) {
	document, err := os.ReadFile(filepath.Join("testdata", "openapi.json"))
	if err != nil {
		t.Fatal(err)
	}
	routes, err := routesFromOpenAPI(document)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(routesSorted(routes), fixtureRoutes) {
		t.Errorf("the routes are %+v\nand %+v was expected", routesSorted(routes), fixtureRoutes)
	}
}

// TestADocumentThatIsNoOpenAPIDocumentIsRefused: a document with no paths, an operation that is not an object and a
// text that is no JSON are refused.
func TestADocumentThatIsNoOpenAPIDocumentIsRefused(t *testing.T) {
	for _, one := range []struct{ document, refusal string }{
		{`{"openapi":"3.0.0"}`, "the OpenAPI document holds no paths"},
		{`{"paths":{"/a":{"get":"x"}}}`, "GET /a of the OpenAPI document: json: cannot unmarshal string into Go value of type main.operation"},
		{`[]`, "the OpenAPI document: json: cannot unmarshal array"},
	} {
		if _, err := routesFromOpenAPI([]byte(one.document)); err == nil || !strings.HasPrefix(err.Error(), one.refusal) {
			t.Errorf("%s is refused with %v, and one beginning %q was expected", one.document, err, one.refusal)
		}
	}
}

// TestAPathIsMetByItsShape: a path's parameters are told by their place and not by their name, whichever of the three
// ways of writing one a router or a document uses.
func TestAPathIsMetByItsShape(t *testing.T) {
	for _, same := range [][]string{
		{"/api/v1/users/{id}", "/api/v1/users/:id", "/api/v1/users/<id>", "/api/v1/users/{userId}"},
		{"/api/v1/users/{id}/sessions/{sessionId}", "/api/v1/users/:id/sessions/:sid"},
		{"/api/v1/lab/reset", "/api/v1/lab/reset"},
	} {
		for _, path := range same[1:] {
			if shape(path) != shape(same[0]) {
				t.Errorf("%s and %s are not one shape", path, same[0])
			}
		}
	}
	apart := []string{"/api/v1/users", "/api/v1/users/{id}/sessions", "/api/v1/users/sessions/{id}", "/api/v1/user/{id}", "/api/v1/users/{id}/"}
	for i, path := range apart {
		for _, other := range apart[i+1:] {
			if shape(path) == shape(other) {
				t.Errorf("%s and %s are one shape", path, other)
			}
		}
	}
	if shape("/api/v1/users/{id}") != "/api/v1/users/{}" {
		t.Errorf("a parameter is written as {} in a shape, and %s is written", shape("/api/v1/users/{id}"))
	}
}

// TestARouteIsMetByMethodAndShape: a route is in a list when its method is there and its path has the same shape.
func TestARouteIsMetByMethodAndShape(t *testing.T) {
	routes := []Route{{Method: "GET", Path: "/api/v1/users/{id}"}, {Method: "DELETE", Path: "/api/v1/me/sessions"}}
	if !routeIn(routes, Route{Method: "GET", Path: "/api/v1/users/:id"}) {
		t.Errorf("a route with the parameter named otherwise is not found")
	}
	for _, one := range []Route{{Method: "POST", Path: "/api/v1/users/{id}"}, {Method: "GET", Path: "/api/v1/users"}, {Method: "DELETE", Path: "/api/v1/me/sessions/1"}} {
		if routeIn(routes, one) {
			t.Errorf("%+v is met, and no route of the list is it", one)
		}
	}
}
