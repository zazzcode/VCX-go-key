package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// A goOnlyOperation is one operation the service specifications mark as Go only: the field as its line writes it, or
// the route as the list writes it, and where it comes from. The two slices are the fixture the lists of gql/ are
// held against: a line dropped from a list, one added to it, one written otherwise, or one the first lab serves
// too, is red.
type goOnlyOperation struct {
	entry string
	from  string // the line of the service specification, then the line of the deliverable's criteria
}

// The fields of gql/go-only.graphql, by the order of the list.
var goOnlyFields = []goOnlyOperation{
	{"withdrawFast(amount: Decimal!): [Wallet!]!", ".zazz/project/services/trading.md:99; 002b-trading/03-criteria-and-tests.md:44"},
	{"placeLotOrder(symbol: String!, side: Side!, lots: Int!): Order!", ".zazz/project/services/trading.md:100; 002b-trading/03-criteria-and-tests.md:45"},
	{"setWebhookSecret(secret: String!): UserSettings!", ".zazz/project/services/notifications.md:75; 002c-notifications/03-criteria-and-tests.md:36"},
	{"rotateWebhookSecret(secret: String!): UserSettings!", ".zazz/project/services/notifications.md:76; 002c-notifications/03-criteria-and-tests.md:36"},
	{"fetchAlertFeed(url: String!): [Alert!]!", ".zazz/project/services/notifications.md:77; 002c-notifications/03-criteria-and-tests.md:37"},
}

// The lines of gql/go-only-routes.txt, by the order of the list.
var goOnlyRoutes = []goOnlyOperation{
	{"GET /debug/pprof/*", ".zazz/project/services/gateway.md:63; 002d-gateway/02-decisions-and-rules.md:77"},
	{"DELETE /api/v1/admin/sessions/{userId}", ".zazz/project/services/gateway.md:67; 002d-gateway/03-criteria-and-tests.md:49"},
	{"GET /api/v1/me/summary", ".zazz/project/services/gateway.md:68; 002d-gateway/03-criteria-and-tests.md:50"},
	{"POST /api/v1/reports/bundle", ".zazz/project/services/trading.md:118; 002b-trading/03-criteria-and-tests.md:46"},
	{"POST /api/v1/reports/bundle/checked", ".zazz/project/services/trading.md:119; 002b-trading/03-criteria-and-tests.md:46"},
	{"POST /api/v1/alerts/import.gz", ".zazz/project/services/notifications.md:95; 002c-notifications/03-criteria-and-tests.md:38"},
	{"POST /api/v1/alerts/import/gzip", ".zazz/project/services/notifications.md:96; 002c-notifications/03-criteria-and-tests.md:38"},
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

// entryLines is, for each line of a list that is an entry, the comment that stands right above it: where it says the
// entry comes from. A blank line parts an entry from the comment of the one before.
func entryLines(text string) map[string]string {
	from := ""
	out := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == "":
			from = ""
		case strings.HasPrefix(trimmed, "#"):
			from = strings.TrimSpace(strings.TrimPrefix(trimmed, "#"))
		case trimmed == "}":
		default:
			out[trimmed] = from
		}
	}
	return out
}

// TestTheGoOnlyListNamesEachOperationTheSpecificationsMark: gql/go-only.graphql holds the five fields of the fixture,
// written as their lines write them, each under the comment that names where it comes from, and nothing else.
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
	held := entryLines(text)
	if len(mutation.Fields) != len(goOnlyFields) {
		t.Errorf("the list holds %d fields, and the fixture %d", len(mutation.Fields), len(goOnlyFields))
	}
	for _, one := range goOnlyFields {
		f := mutation.field(fieldName(one.entry))
		if f == nil {
			t.Errorf("the list has not %s", one.entry)
			continue
		}
		if got := fieldText(f); got != one.entry {
			t.Errorf("the list writes %s, and the specification %s", got, one.entry)
		}
		if from := held[one.entry]; from != one.from {
			t.Errorf("%s is said to come from %q, and the fixture says %q", one.entry, from, one.from)
		}
	}
	for _, f := range mutation.Fields {
		if !inFixture(goOnlyFields, fieldText(f)) {
			t.Errorf("the list names %s, which no line of the fixture marks", fieldText(f))
		}
	}
}

// TestTheGoOnlyRoutesNameEachRouteTheSpecificationsMark: gql/go-only-routes.txt holds the seven lines of the fixture,
// each under the comment that names where it comes from, and nothing else.
func TestTheGoOnlyRoutesNameEachRouteTheSpecificationsMark(t *testing.T) {
	text := string(readGql(t, goOnlyRoutesName))
	list, err := parseGoOnlyRoutes(text)
	if err != nil {
		t.Fatal(err)
	}
	held := entryLines(text)
	if len(list) != len(goOnlyRoutes) {
		t.Errorf("the list holds %d routes, and the fixture %d", len(list), len(goOnlyRoutes))
	}
	for i, one := range goOnlyRoutes {
		if i >= len(list) {
			break
		}
		if list[i].String() != one.entry {
			t.Errorf("line %d of the list is %s, and the fixture says %s", i+1, list[i], one.entry)
			continue
		}
		if from := held[one.entry]; from != one.from {
			t.Errorf("%s is said to come from %q, and the fixture says %q", one.entry, from, one.from)
		}
	}
}

// TestNoGoOnlyOperationIsInTheSnapshot: nothing the lists name is served by the first lab. A listed operation that
// the first lab serves too is the one thing a list must not hold.
func TestNoGoOnlyOperationIsInTheSnapshot(t *testing.T) {
	schema, _ := committedSchema(t)
	for _, one := range goOnlyFields {
		for _, typeName := range []string{"Query", "Mutation"} {
			if held := schema.Types[typeName]; held != nil && held.field(fieldName(one.entry)) != nil {
				t.Errorf("%s is listed as Go only, and the first lab serves it as %s.%s", one.entry, typeName, fieldName(one.entry))
			}
		}
	}
	var routes routesFile
	if err := json.Unmarshal(readGql(t, routesName), &routes); err != nil {
		t.Fatal(err)
	}
	for _, one := range goOnlyRoutes {
		lines, err := parseGoOnlyRoutes(one.entry)
		if err != nil || len(lines) != 1 {
			t.Fatalf("the fixture's %s is not a line of a list: %v", one.entry, err)
		}
		for _, route := range routes.Routes {
			if lines[0].covers(route) {
				t.Errorf("%s is listed as Go only, and the first lab serves %s %s", one.entry, route.Method, route.Path)
			}
		}
	}
}

// inFixture says whether the fixture names the entry.
func inFixture(fixture []goOnlyOperation, entry string) bool {
	for _, one := range fixture {
		if one.entry == entry {
			return true
		}
	}
	return false
}
