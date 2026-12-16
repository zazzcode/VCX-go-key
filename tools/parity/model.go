package main

import (
	"fmt"
	"sort"
	"strings"
)

// The kinds a type has, as introspection names them.
const (
	Scalar     = "SCALAR"
	Object     = "OBJECT"
	Interface  = "INTERFACE"
	Union      = "UNION"
	Enum       = "ENUM"
	Input      = "INPUT_OBJECT"
	operations = "query mutation subscription"
)

// The kinds of a GraphQL value, as a definition or a default writes them.
const (
	IntValue      = "Int"
	FloatValue    = "Float"
	StringValue   = "String"
	BooleanValue  = "Boolean"
	NullValue     = "null"
	EnumValueKind = "Enum"
	ListValue     = "List"
	ObjectValue   = "Object"
)

// A Schema is a client-facing GraphQL schema in one form, whatever it was read from: from a server's introspection
// result or from its definition. Descriptions are kept, to be written out. What introspection adds of itself, the
// types and the fields whose name begins with two underscores, is left out as it is read.
type Schema struct {
	Operations map[string]string // the operation types there are: "query", "mutation" or "subscription" to the type's name
	Types      map[string]*Type
	Directives []*Directive // by name
}

// A Type is one type of a schema.
type Type struct {
	Name        string
	Kind        string
	Description string
	Fields      []*Field      // an object's or an interface's, by name
	Interfaces  []string      // the interfaces an object or an interface implements, by name
	Members     []string      // a union's types, by name
	Input       []*InputValue // an input object's fields, by name
	Enum        []EnumValue   // an enum's values, by name
}

// A Field is a field of an object or of an interface.
type Field struct {
	Name        string
	Description string
	Args        []*InputValue // by name
	Type        *TypeRef
	Deprecated  bool
	Reason      string // why it was deprecated, as the schema says; empty when it does not say
}

// An InputValue is an argument of a field or a field of an input object.
type InputValue struct {
	Name        string
	Description string
	Type        *TypeRef
	Default     *Value // nil when there is none
}

// An EnumValue is one value of an enum.
type EnumValue struct {
	Name        string
	Description string
	Deprecated  bool
	Reason      string
}

// A Directive is the definition of a directive.
type Directive struct {
	Name        string
	Description string
	Locations   []string // in the order the definition gives them
	Args        []*InputValue
	Repeatable  bool
}

// A TypeRef is a type as a field, an argument or an input field names it: a named type, or a list of one, each nullable
// or not. [String!]! is a list, not null, of strings that are not null.
type TypeRef struct {
	Name    string
	Elem    *TypeRef // set when this is a list: what it holds
	NonNull bool
}

// String is the type as GraphQL writes it, "[String!]!".
func (t *TypeRef) String() string {
	return string(t.write(nil))
}

// write appends the type to b.
func (t *TypeRef) write(b []byte) []byte {
	if t.Elem != nil {
		b = append(b, '[')
		b = t.Elem.write(b)
		b = append(b, ']')
	} else {
		b = append(b, t.Name...)
	}
	if t.NonNull {
		b = append(b, '!')
	}
	return b
}

// A Value is a GraphQL value as written in a schema: a default, or the argument of a directive.
type Value struct {
	Kind   string
	Raw    string        // an int, a float, a boolean, an enum's name, null, or a string's text
	List   []*Value      // a list's
	Object []ObjectField // an object's fields, by name
}

// An ObjectField is one field of an object value.
type ObjectField struct {
	Name  string
	Value *Value
}

// String is the value as GraphQL writes it, one form for equal values: a string in double quotes whatever the quoting
// it was written with, and an object's fields by name.
func (v *Value) String() string {
	switch v.Kind {
	case NullValue:
		return "null"
	case IntValue, FloatValue, BooleanValue, EnumValueKind:
		return v.Raw
	case StringValue:
		return quoted(v.Raw)
	case ListValue:
		parts := make([]string, len(v.List))
		for i, one := range v.List {
			parts[i] = one.String()
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case ObjectValue:
		parts := make([]string, len(v.Object))
		for i, one := range v.Object {
			parts[i] = one.Name + ": " + one.Value.String()
		}
		return "{" + strings.Join(parts, ", ") + "}"
	}
	return "?"
}

// sortedKeys lists a map's keys by name.
func sortedKeys[M ~map[string]V, V any](m M) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// newSchema is an empty schema.
func newSchema() *Schema {
	return &Schema{Operations: map[string]string{}, Types: map[string]*Type{}}
}

// typeNamed is the type of the schema named, made with the kind given when the schema has it not.
func (s *Schema) typeNamed(name, kind string) *Type {
	if t := s.Types[name]; t != nil {
		return t
	}
	t := &Type{Name: name, Kind: kind}
	s.Types[name] = t
	return t
}

// directive is the directive named, or nil.
func (s *Schema) directive(name string) *Directive {
	for _, one := range s.Directives {
		if one.Name == name {
			return one
		}
	}
	return nil
}

// arg is the argument of a field named, or nil.
func (f *Field) arg(name string) *InputValue {
	for _, one := range f.Args {
		if one.Name == name {
			return one
		}
	}
	return nil
}

// field is the field of a type named, or nil.
func (t *Type) field(name string) *Field {
	for _, one := range t.Fields {
		if one.Name == name {
			return one
		}
	}
	return nil
}

// inputField is the input field of a type named, or nil.
func (t *Type) inputField(name string) *InputValue {
	for _, one := range t.Input {
		if one.Name == name {
			return one
		}
	}
	return nil
}

// enumValue is the value of an enum named, or nil.
func (t *Type) enumValue(name string) *EnumValue {
	for i := range t.Enum {
		if t.Enum[i].Name == name {
			return &t.Enum[i]
		}
	}
	return nil
}

// hasMember says whether the union has the type for a member.
func (t *Type) hasMember(name string) bool {
	return contains(t.Members, name)
}

// hasInterface says whether the type implements the interface.
func (t *Type) hasInterface(name string) bool {
	return contains(t.Interfaces, name)
}

// sorted is the list with its copy sorted.
func sorted(list []string) []string {
	out := append([]string(nil), list...)
	sort.Strings(out)
	return out
}

// contains says whether the list holds the value.
func contains(list []string, value string) bool {
	for _, one := range list {
		if one == value {
			return true
		}
	}
	return false
}

// typeNames lists the schema's types by name: the operation types first, in their order, then the others by name, and
// none of introspection's own.
func (s *Schema) typeNames() []string {
	var names []string
	for _, operation := range strings.Fields(operations) {
		if name, ok := s.Operations[operation]; ok && s.Types[name] != nil {
			names = append(names, name)
		}
	}
	seen := map[string]bool{}
	for _, name := range names {
		seen[name] = true
	}
	var rest []string
	for name := range s.Types {
		if !seen[name] && !strings.HasPrefix(name, "__") {
			rest = append(rest, name)
		}
	}
	return append(names, sorted(rest)...)
}

// errorf is an error at a position of a document.
func errorf(source string, line, column int, format string, args ...any) error {
	return fmt.Errorf("%s:%d:%d: %s", source, line, column, fmt.Sprintf(format, args...))
}
