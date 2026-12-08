package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// The fields of gql/go-only.graphql, by the order of the list. A line dropped from the list, one added to it, one
// written otherwise, or one the first lab serves too, is red.
var goOnlyFields = []string{
	"withdrawFast(amount: Decimal!): [Wallet!]!",
	"placeLotOrder(symbol: String!, side: Side!, lots: Int!): Order!",
	"setWebhookSecret(secret: String!): UserSettings!",
	"rotateWebhookSecret(secret: String!): UserSettings!",
	"fetchAlertFeed(url: String!): [Alert!]!",
}

// The lines of gql/go-only-routes.txt, by the order of the list.
var goOnlyRoutes = []string{
	"GET /debug/pprof/*",
	"DELETE /api/v1/admin/sessions/{userId}",
	"GET /api/v1/me/summary",
	"POST /api/v1/reports/bundle",
	"POST /api/v1/reports/bundle/checked",
	"POST /api/v1/alerts/import.gz",
	"POST /api/v1/alerts/import/gzip",
}

// fieldText is a field as its line writes it: the name, the arguments in their order, and the type.
func fieldText(f *Field) string {
	arguments := make([]string, len(f.Args))
	for i, one := range f.Args {
		arguments[i] = argument(one)
	}
	text := f.Name
	if len(arguments) > 0 {
		text += "(" + strings.Join(arguments, ", ") + ")"
	}
	return text + ": " + f.Type.String()
}

// fieldName is the name of a field as its line writes it.
func fieldName(entry string) string {
	if at := strings.IndexAny(entry, "(:"); at >= 0 {
		return entry[:at]
	}
	return entry
}

// TestTheGoOnlyListNamesEachOperationTheSpecificationsMark: gql/go-only.graphql holds the five fields of the fixture,
// written as their lines write them, in order, and nothing else.
func TestTheGoOnlyListNamesEachOperationTheSpecificationsMark(t *testing.T) {
	text := string(readGql(t, goOnlySchemaName))
	list, err := parseAlone(map[string]string{goOnlySchemaName: text})
	if err != nil {
		t.Fatal(err)
	}
	mutation, others := list.Types["Mutation"], len(list.Types)-1
	if mutation == nil || mutation.Kind != Object || others != 0 {
		t.Fatalf("the list is read as %d types beside Mutation, and Mutation %+v", others, mutation)
	}
	if len(mutation.Fields) != len(goOnlyFields) {
		t.Errorf("the list holds %d fields, and the fixture %d", len(mutation.Fields), len(goOnlyFields))
	}
	for i, one := range goOnlyFields {
		if i < len(mutation.Fields) && fieldText(mutation.Fields[i]) != one {
			t.Errorf("field %d of the list is %s, and the fixture says %s", i+1, fieldText(mutation.Fields[i]), one)
		}
		f := mutation.field(fieldName(one))
		if f == nil {
			t.Errorf("the list has not %s", one)
			continue
		}
		if got := fieldText(f); got != one {
			t.Errorf("the list writes %s, and the specification %s", got, one)
		}
	}
	for _, f := range mutation.Fields {
		if !slices.Contains(goOnlyFields, fieldText(f)) {
			t.Errorf("the list names %s, which no line of the fixture marks", fieldText(f))
		}
	}
}

// TestTheGoOnlyRoutesNameEachRouteTheSpecificationsMark: gql/go-only-routes.txt holds the seven lines of the fixture,
// in order, and nothing else.
func TestTheGoOnlyRoutesNameEachRouteTheSpecificationsMark(t *testing.T) {
	text := string(readGql(t, goOnlyRoutesName))
	list, err := parseGoOnlyRoutes(text)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != len(goOnlyRoutes) {
		t.Errorf("the list holds %d routes, and the fixture %d", len(list), len(goOnlyRoutes))
	}
	for i, one := range goOnlyRoutes {
		if i >= len(list) {
			break
		}
		if list[i].String() != one {
			t.Errorf("line %d of the list is %s, and the fixture says %s", i+1, list[i], one)
		}
	}
}

// TestNoGoOnlyOperationIsInTheSnapshot: nothing the lists name is served by the first lab. A listed operation that
// the first lab serves too is the one thing a list must not hold.
func TestNoGoOnlyOperationIsInTheSnapshot(t *testing.T) {
	schema, _ := committedSchema(t)
	for _, one := range goOnlyFields {
		for _, typeName := range []string{"Query", "Mutation"} {
			if held := schema.Types[typeName]; held != nil && held.field(fieldName(one)) != nil {
				t.Errorf("%s is listed as Go only, and the first lab serves it as %s.%s", one, typeName, fieldName(one))
			}
		}
	}
	var routes routesFile
	if err := json.Unmarshal(readGql(t, routesName), &routes); err != nil {
		t.Fatal(err)
	}
	for _, one := range goOnlyRoutes {
		lines, err := parseGoOnlyRoutes(one)
		if err != nil || len(lines) != 1 {
			t.Fatalf("the fixture's %s is not a line of a list: %v", one, err)
		}
		for _, route := range routes.Routes {
			if lines[0].covers(route) {
				t.Errorf("%s is listed as Go only, and the first lab serves %s %s", one, route.Method, route.Path)
			}
		}
	}
}
