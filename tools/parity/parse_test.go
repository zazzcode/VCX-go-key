package main

import (
	"reflect"
	"strings"
	"testing"
)

// The document every reader of a definition is proven on, and what it must be read to.
const readDocument = `schema { query: Query }

"a user of the lab"
type User implements Node & Timestamped {
  "the identifier"
  id: ID!
  name(isFull: Boolean = true): String!
  oldField: String @deprecated
  olderField: String @deprecated(reason: "gone")
}

interface Node { id: ID! }
interface Timestamped { createdAt: DateTime }

union SearchResult = User | Wallet

"An ISO 8601 timestamp."
scalar DateTime

enum Role {
  "an administrator"
  ADMIN
  USER @deprecated(reason: "soon")
}

input Filter {
  "how many"
  limit: Int = 20
  ratio: Float = 0.5
  name: String = "x"
  tags: [String!]! = ["a", "b"]
  sort: Sort = { descending: true, field: "name" }
  none: JSON = null
  role: Role = ADMIN
}

directive @auth(repeatable: Boolean! = false) repeatable on FIELD_DEFINITION | OBJECT

extend type User { email: String }

extend enum Role { GUEST }
`

// TestTheReaderReadsEveryDefinition: one document of every definition there is is read to the schema it defines:
// the operation types, the types and their kinds, the interfaces, the fields with their arguments, their defaults
// and their deprecation, the values of an enum, the members of a union, a directive, and what an extension adds.
func TestTheReaderReadsEveryDefinition(t *testing.T) {
	schema, err := parseDocuments(map[string]string{"schema.graphql": readDocument})
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]string{"query": "Query"}; !reflect.DeepEqual(schema.Operations, want) {
		t.Errorf("the operation types are %v, and %v was expected", schema.Operations, want)
	}
	kinds := map[string]string{}
	for name, one := range schema.Types {
		kinds[name] = one.Kind
	}
	want := map[string]string{
		"User": Object, "Node": Interface, "Timestamped": Interface, "SearchResult": Union,
		"DateTime": Scalar, "Role": Enum, "Filter": Input,
	}
	if !reflect.DeepEqual(kinds, want) {
		t.Errorf("the types are %v, and %v was expected", kinds, want)
	}
	if schema.Operations["query"] != "Query" {
		t.Errorf("the query type is %q", schema.Operations["query"])
	}
	user := schema.Types["User"]
	if user.Description != "a user of the lab" || !reflect.DeepEqual(user.Interfaces, []string{"Node", "Timestamped"}) {
		t.Errorf("User is described by %q and implements %v", user.Description, user.Interfaces)
	}
	var fields []string
	for _, f := range user.Fields {
		fields = append(fields, f.Name+":"+f.Type.String())
	}
	if want := []string{"id:ID!", "name:String!", "oldField:String", "olderField:String", "email:String"}; !reflect.DeepEqual(fields, want) {
		t.Errorf("the fields of User are %v, and %v was expected", fields, want)
	}
	if name := user.field("name"); name == nil || name.arg("isFull") == nil || name.arg("isFull").Type.String() != "Boolean" ||
		name.arg("isFull").Default.String() != "true" || name.Deprecated {
		t.Errorf("User.name and its argument: %+v %+v", name, name.arg("isFull"))
	}
	if old, older := user.field("oldField"), user.field("olderField"); !old.Deprecated || old.Reason != defaultReason || !older.Deprecated || older.Reason != "gone" {
		t.Errorf("the deprecated fields: %+v and %+v", old, older)
	}
	if user.field("id").Description != "the identifier" {
		t.Errorf("a field's description is %q", user.field("id").Description)
	}
	if !schema.Types["SearchResult"].hasMember("Wallet") || len(schema.Types["SearchResult"].Members) != 2 {
		t.Errorf("the union's members are %v", schema.Types["SearchResult"].Members)
	}
	role := schema.Types["Role"]
	if len(role.Enum) != 3 || !role.Enum[1].Deprecated || role.Enum[1].Reason != "soon" || role.Enum[0].Description != "an administrator" || role.enumValue("GUEST") == nil {
		t.Errorf("the enum's values are %+v", role.Enum)
	}
	filter := schema.Types["Filter"]
	if got, want := filter.inputField("limit").Default.String(), "20"; got != want || filter.inputField("limit").Description != "how many" {
		t.Errorf("Filter.limit has the default %s, and %s was expected", got, want)
	}
	for name, want := range map[string]string{"tags": `["a", "b"]`, "sort": `{descending: true, field: "name"}`, "none": "null", "role": "ADMIN"} {
		if got := filter.inputField(name).Default.String(); got != want {
			t.Errorf("Filter.%s has the default %s, and %s was expected", name, got, want)
		}
	}
	auth := schema.directive("auth")
	if auth == nil || !auth.Repeatable || len(auth.Args) != 1 || auth.Args[0].Default.String() != "false" ||
		!reflect.DeepEqual(auth.Locations, []string{"FIELD_DEFINITION", "OBJECT"}) {
		t.Errorf("the directive is %+v", auth)
	}
}

// TestAListIsReadOnItsOwn: a document that extends a type it does not define is read, on its own, to the type and to
// what the extension adds; read as a schema, it is refused.
func TestAListIsReadOnItsOwn(t *testing.T) {
	const list = "extend type Mutation {\n  quick(amount: Int!): Int!\n}\n"
	read, err := parseAlone(map[string]string{goOnlySchemaName: list})
	if err != nil {
		t.Fatal(err)
	}
	mutation := read.Types["Mutation"]
	if mutation == nil || mutation.Kind != Object || len(read.Types) != 1 || len(mutation.Fields) != 1 || fieldText(mutation.field("quick")) != "quick(amount: Int!): Int!" {
		t.Fatalf("the list is read as the types %+v", read.Types)
	}
	if _, err := parseDocuments(map[string]string{goOnlySchemaName: list}); err == nil || err.Error() != "go-only.graphql:1:1: type Mutation is extended, and it is not defined" {
		t.Errorf("read as a schema, the list is refused with %v", err)
	}
}

// TestTheReaderJoinsDocumentsByName: documents are read in the order of their names, and an extension in one reaches
// the type another defines, whichever of the two is read first. A type extended and never defined is refused where
// the extension stands.
func TestTheReaderJoinsDocumentsByName(t *testing.T) {
	schema, err := parseDocuments(map[string]string{
		"b.graphql": "extend type Query { later: Int }",
		"a.graphql": "type Query { first: Int }",
		"c.graphql": "extend schema { mutation: Mutation }\ntype Mutation { do: Boolean }",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(schema.Operations, map[string]string{"mutation": "Mutation"}) || len(schema.Types["Query"].Fields) != 2 {
		t.Errorf("the operations are %v and Query has the fields %+v", schema.Operations, schema.Types["Query"].Fields)
	}
	reversed, err := parseDocuments(map[string]string{"a.graphql": "extend type Query { later: Int }", "b.graphql": "type Query { first: Int }"})
	if err != nil {
		t.Fatalf("an extension read before its definition: %v", err)
	}
	if fields := reversed.Types["Query"].Fields; len(fields) != 2 || fields[0].Name != "later" || fields[1].Name != "first" || reversed.Types["Query"].Description != "" {
		t.Errorf("read after its extension, Query has the fields %+v", fields)
	}
	if _, err := parseDocuments(map[string]string{"a.graphql": "extend type Query { later: Int }"}); err == nil ||
		!strings.Contains(err.Error(), "a.graphql:1:1: type Query is extended, and it is not defined") {
		t.Errorf("a type extended and never defined is refused with %v", err)
	}
}

// TestTheReaderRefusesWhatIsNotASchema: a document that is not a schema, or that defines one thing twice, or that
// extends what is not there, is refused with the place named.
func TestTheReaderRefusesWhatIsNotASchema(t *testing.T) {
	for _, one := range []struct{ text, refusal string }{
		{"query Q { me { id } }", "d:1:1: query begins an executable definition, and this reads a schema"},
		{"type A { a: String }\ntype A { b: Int }", "d:2:1: type A is defined twice"},
		{"type A { a: String }\ninput A { b: Int }", "d:2:1: type A is defined twice"},
		{"extend type Nope { a: String }", "d:1:1: type Nope is extended, and it is not defined"},
		{"extend type A", "d:1:1: type A is extended, and it is not defined"},
		{"enum E { X }\nextend input E { y: Int }", "d:2:1: type E is ENUM and is extended as INPUT_OBJECT"},
		{"directive @d on FIELD\ndirective @d on OBJECT", "d:2:1: directive @d is defined twice"},
		{"schema { finds: Query }", "d:1:10: finds is no operation"},
		{"type A { a: String\n a: Int }", "d:2:2: field a is defined twice in type A"},
		{"type A { a(b: Int, b: Int): String }", "d:1:10: argument b of A.a is defined twice"},
		{"enum E { X\n X }", "d:2:2: value X is defined twice in enum E"},
		{"input I { a: Int\n a: Int }", "d:2:2: input field a is defined twice in type I"},
		{"type A { a }", "d:1:12: \":\" was expected, not \"}\""},
		{"type A { a: [String }", "d:1:21: \"]\" was expected, not \"}\""},
		{"type A { a: String = 4 }", `d:1:20: the name of a field was expected, not "="`},
		{"input I { a: Int = $x }", `d:1:20: a value was expected, not "$"`},
		{"type A { a(b: Int @x(q)): String }", "d:1:23: \":\" was expected, not \")\""},
		{"directive @d on", "d:1:16: a directive location was expected, not the end of the document"},
		{"extend", "d:1:7: schema or a type was expected after extend, not the end of the document"},
		{"type A {", "d:1:1: the field list of type A is not closed"},
		{"enum E {", "d:1:1: the value list of enum E is not closed"},
		{"input I {", "d:1:1: the field list of input I is not closed"},
		{"42", "d:1:1: a definition begins with a name, not 42"},
		{`"""a description"""`, "d:1:20: a definition begins with a name, not the end of the document"},
	} {
		if _, err := parseDocuments(map[string]string{"d": one.text}); err == nil || err.Error() != one.refusal {
			t.Errorf("%q is refused with %v, and %q was expected", one.text, err, one.refusal)
		}
	}
}
