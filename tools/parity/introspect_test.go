package main

import (
	"reflect"
	"strings"
	"testing"
)

// A small introspection result, as a server answers it, holding one of each thing a schema is made of.
const smallSchema = `{
  "queryType": {"name": "Query"},
  "mutationType": null,
  "subscriptionType": {"name": "Live"},
  "types": [
    {"kind": "OBJECT", "name": "__Schema", "description": null, "fields": []},
    {"kind": "OBJECT", "name": "Query", "description": "the root", "fields": [
      {"name": "__typename", "description": null, "args": [], "type": {"kind": "NON_NULL", "name": null, "ofType": {"kind": "SCALAR", "name": "String", "ofType": null}}, "isDeprecated": false, "deprecationReason": null},
      {"name": "users", "description": null, "args": [
        {"name": "limit", "description": null, "type": {"kind": "SCALAR", "name": "Int", "ofType": null}, "defaultValue": "10"},
        {"name": "filter", "description": "how to filter", "type": {"kind": "NON_NULL", "name": null, "ofType": {"kind": "INPUT_OBJECT", "name": "Filter", "ofType": null}}, "defaultValue": null},
        {"name": "cursor", "description": null, "type": {"kind": "SCALAR", "name": "String", "ofType": null}}
      ], "type": {"kind": "NON_NULL", "name": null, "ofType": {"kind": "LIST", "name": null, "ofType": {"kind": "NON_NULL", "name": null, "ofType": {"kind": "OBJECT", "name": "User", "ofType": null}}}}, "isDeprecated": false, "deprecationReason": null},
      {"name": "old", "description": null, "args": [], "type": {"kind": "SCALAR", "name": "String", "ofType": null}, "isDeprecated": true, "deprecationReason": "soon"}
    ], "inputFields": null, "interfaces": [], "enumValues": null, "possibleTypes": null},
    {"kind": "INPUT_OBJECT", "name": "Filter", "description": null, "fields": null, "inputFields": [
      {"name": "q", "description": null, "type": {"kind": "SCALAR", "name": "String", "ofType": null}, "defaultValue": "\"a\\\"b\""},
      {"name": "tags", "description": null, "type": {"kind": "NON_NULL", "name": null, "ofType": {"kind": "LIST", "name": null, "ofType": {"kind": "SCALAR", "name": "String", "ofType": null}}}, "defaultValue": "[\"x\"]"}
    ], "interfaces": null, "enumValues": null, "possibleTypes": null},
    {"kind": "ENUM", "name": "Role", "description": null, "enumValues": [
      {"name": "ADMIN", "description": null, "isDeprecated": false, "deprecationReason": null},
      {"name": "OLD", "description": null, "isDeprecated": true, "deprecationReason": "soon"}
    ], "possibleTypes": null},
    {"kind": "UNION", "name": "R", "description": null, "possibleTypes": [
      {"kind": "OBJECT", "name": "User", "ofType": null},
      {"kind": "OBJECT", "name": "Filter", "ofType": null}
    ], "interfaces": []},
    {"kind": "OBJECT", "name": "User", "description": null, "fields": [
      {"name": "id", "description": null, "args": [], "type": {"kind": "NON_NULL", "name": null, "ofType": {"kind": "SCALAR", "name": "ID", "ofType": null}}, "isDeprecated": false, "deprecationReason": null}
    ], "interfaces": [{"kind": "INTERFACE", "name": "Node", "ofType": null}]}
  ],
  "directives": [{"name": "oneOf", "description": null, "locations": ["INPUT_OBJECT"], "args": [], "isRepeatable": false}]
}`

// TestAnIntrospectionResultIsReadToASchema: what a server answers is read to the schema it describes: the operation
// types there are, the types and what each holds, the types wrapped in lists and marked not null, the defaults read
// from their text, and the deprecations. Introspection's own types and fields are left out.
func TestAnIntrospectionResultIsReadToASchema(t *testing.T) {
	schema, err := schemaFromIntrospection([]byte(smallSchema))
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]string{"query": "Query", "subscription": "Live"}; !reflect.DeepEqual(schema.Operations, want) {
		t.Errorf("the operation types are %v, and %v was expected", schema.Operations, want)
	}
	if want := []string{"Query", "Filter", "R", "Role", "User"}; !reflect.DeepEqual(schema.typeNames(), want) {
		t.Errorf("the types are %v, and %v was expected", schema.typeNames(), want)
	}
	if _, introspections := schema.Types["__Schema"]; introspections || schema.Types["Query"].field("__typename") != nil {
		t.Errorf("introspection's own type or field is kept: %+v", schema.Types)
	}
	query := schema.Types["Query"]
	if query.Description != "the root" || len(query.Fields) != 2 {
		t.Errorf("Query is described by %q and has the fields %+v", query.Description, query.Fields)
	}
	users := query.field("users")
	if users == nil || users.Type.String() != "[User!]!" || len(users.Args) != 3 {
		t.Fatalf("Query.users is %+v", users)
	}
	limit, filter, cursor := users.arg("limit"), users.arg("filter"), users.arg("cursor")
	if limit.Type.String() != "Int" || limit.Default.String() != "10" || limit.Default.Kind != IntValue {
		t.Errorf("the argument limit is %+v", limit)
	}
	if filter.Type.String() != "Filter!" || filter.Default != nil || filter.Description != "how to filter" {
		t.Errorf("the argument filter is %+v", filter)
	}
	if cursor.Type.String() != "String" || cursor.Default != nil {
		t.Errorf("the argument cursor, with no default given, is %+v", cursor)
	}
	if old := query.field("old"); !old.Deprecated || old.Reason != "soon" {
		t.Errorf("Query.old is %+v", old)
	}
	q := schema.Types["Filter"].inputField("q")
	if q == nil || q.Default.Kind != StringValue || q.Default.Raw != `a"b` {
		t.Errorf("Filter.q is %+v", q)
	}
	if tags := schema.Types["Filter"].inputField("tags"); tags.Type.String() != "[String]!" || tags.Default.String() != `["x"]` {
		t.Errorf("Filter.tags is %+v", tags)
	}
	if values := schema.Types["Role"].Enum; len(values) != 2 || !values[1].Deprecated || values[1].Reason != "soon" {
		t.Errorf("the values of Role are %+v", values)
	}
	if members := schema.Types["R"].Members; !reflect.DeepEqual(members, []string{"User", "Filter"}) {
		t.Errorf("the members of R are %v", members)
	}
	if !schema.Types["User"].hasInterface("Node") {
		t.Errorf("User implements %v", schema.Types["User"].Interfaces)
	}
	if one := schema.directive("oneOf"); one == nil || !reflect.DeepEqual(one.Locations, []string{"INPUT_OBJECT"}) || one.Repeatable {
		t.Errorf("the directive is %+v", one)
	}
}

// TestAnIntrospectionResultIsFoundInEitherForm: a server's answer holds the schema under data, a file holds it at
// the top, and errors in an answer are refused.
func TestAnIntrospectionResultIsFoundInEitherForm(t *testing.T) {
	for _, held := range []string{
		`{"data":{"__schema":` + smallSchema + `}}`,
		`{"__schema":` + smallSchema + `}`,
		`{"data":{"__schema":` + smallSchema + `},"errors":[]}`,
	} {
		object, err := introspectionObject([]byte(held))
		if err != nil {
			t.Errorf("the schema was not found in a document of %d characters: %v", len(held), err)
			continue
		}
		if schema, err := schemaFromIntrospection(object); err != nil || len(schema.Types) != 5 {
			t.Errorf("read as a schema of %d types, %v; 5 types were expected", len(schema.Types), err)
		}
	}
	for _, one := range []struct{ held, refusal string }{
		{`{"errors":[{"message":"no"}],"data":null}`, `the server answered errors: [{"message":"no"}]`},
		{`{}`, "the introspection result holds no __schema"},
		{`{"data":{"other":1}}`, "the introspection result holds no __schema"},
		{`[1]`, "an introspection result is a JSON object"},
	} {
		if _, err := introspectionObject([]byte(one.held)); err == nil || !strings.HasPrefix(err.Error(), one.refusal) {
			t.Errorf("%s is refused with %v, and one beginning %q was expected", one.held, err, one.refusal)
		}
	}
}

// TestWhatAnIntrospectionResultCannotHoldIsRefused: a type with no name, a type marked not null twice and a default
// that is not a value are refused, naming where they stand.
func TestWhatAnIntrospectionResultCannotHoldIsRefused(t *testing.T) {
	for _, one := range []struct{ held, refusal string }{
		{`{"queryType":{"name":"Query"},"types":[{"kind":"OBJECT","name":"Query","fields":[{"name":"x","args":[],"type":{"kind":"SCALAR","name":null,"ofType":null}}]}]}`,
			"field Query.x: a named type has no name"},
		{`{"queryType":{"name":"Query"},"types":[{"kind":"OBJECT","name":"Query","fields":[{"name":"x","args":[],"type":{"kind":"NON_NULL","ofType":{"kind":"NON_NULL","ofType":{"kind":"SCALAR","name":"Int","ofType":null}}}}]}]}`,
			"field Query.x: a type is marked not null twice"},
		{`{"queryType":{"name":"Query"},"types":[{"kind":"OBJECT","name":"Query","fields":[{"name":"x","args":[{"name":"a","type":{"kind":"SCALAR","name":"Int","ofType":null},"defaultValue":"("}],"type":{"kind":"SCALAR","name":"Int","ofType":null}}]}]}`,
			"field Query.x: the default value of a:1:1: a value was expected, not \"(\""},
		{`{"queryType":{"name":"Query"},"types":[{"kind":"OBJECT","name":"Query","fields":[{"name":"x","args":[],"type":{"kind":"LIST"}}]}]}`,
			"field Query.x: a named type has no name"},
		{`{"queryType":{"name":"Query"},"types":[{"kind":"OBJECT","name":"Query","fields":[{"name":"x","args":[],"type":null}]}]}`,
			"field Query.x: a type is missing"},
	} {
		if _, err := schemaFromIntrospection([]byte(one.held)); err == nil || err.Error() != one.refusal {
			t.Errorf("refused with %v, and %q was expected", err, one.refusal)
		}
	}
}
