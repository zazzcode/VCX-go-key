package main

import (
	"fmt"
	"math/big"
	"sort"
	"strings"
)

// goOnlyFrom reads what gql/go-only.graphql names, from its schema: every type it defines, whose presence is not
// compared, and every field, input field or enum value it defines. A field the snapshot has is compared as any
// other, except for the arguments named with it; a field the snapshot has not is not compared at all.
func goOnlyFrom(s *Schema) *goOnly {
	g := &goOnly{types: map[string]bool{}, fields: map[string]map[string][]string{}}
	for name := range s.Types {
		g.types[name] = true
	}
	for _, t := range s.Types {
		for _, f := range t.Fields {
			g.named(t.Name, f.Name, f.Args)
		}
		for _, f := range t.Input {
			g.named(t.Name, f.Name, nil)
		}
		for _, v := range t.Enum {
			g.named(t.Name, v.Name, nil)
		}
	}
	return g
}

// named records a field of a type and the arguments named with it; an empty list is not nil, so that a field named
// with no argument is told from one not named.
func (g *goOnly) named(typeName, fieldName string, args []*InputValue) {
	if g.fields[typeName] == nil {
		g.fields[typeName] = map[string][]string{}
	}
	var names []string
	for _, one := range args {
		names = append(names, one.Name)
	}
	if names == nil {
		names = []string{}
	}
	g.fields[typeName][fieldName] = names
}

// A named field of the list, to report in order.
type namedField struct {
	typeName, fieldName string
	args                []string
}

// listed is every field the list names, by type and by field. A type defined with no field names nothing but its
// presence.
func (g *goOnly) listed() []namedField {
	var out []namedField
	for _, typeName := range sortedKeys(g.fields) {
		for _, fieldName := range sortedKeys(g.fields[typeName]) {
			out = append(out, namedField{typeName, fieldName, g.fields[typeName][fieldName]})
		}
	}
	return out
}

// String is the field as a difference names it.
func (n namedField) String() string {
	return n.typeName + "." + n.fieldName
}

// compareSchemas names each difference between the gateway's schema and the snapshot's: what one has and the other
// has not, and where what both have disagrees. It compares the operation types; type names and kinds; fields,
// arguments and their types, nullability, list-ness and default values; enum values; input fields; the types of a
// union and the interfaces of a type. It does not compare descriptions, directives or the order of anything, and it
// leaves out introspection's own types. What gql/go-only.graphql names is set aside; the count of what was is
// answered with the differences.
func compareSchemas(snapshot, gateway *Schema, only *goOnly) ([]string, int) {
	var diffs []string
	setAside := 0
	for _, operation := range strings.Fields(operations) {
		a, aok := snapshot.Operations[operation]
		b, bok := gateway.Operations[operation]
		switch {
		case aok && !bok:
			diffs = append(diffs, fmt.Sprintf("schema: the snapshot's %s type is %s, and the gateway's schema has none", operation, a))
		case bok && !aok:
			diffs = append(diffs, fmt.Sprintf("schema: the gateway's %s type is %s, and the snapshot has none", operation, b))
		case aok && bok && a != b:
			diffs = append(diffs, fmt.Sprintf("schema: the %s type is %s in the snapshot and %s in the gateway's schema", operation, a, b))
		}
	}
	for _, name := range typesOfBoth(snapshot, gateway) {
		a, b := snapshot.Types[name], gateway.Types[name]
		switch {
		case a != nil && b != nil && a.Kind != b.Kind:
			diffs = append(diffs, fmt.Sprintf("schema: type %s is %s in the snapshot and %s in the gateway's schema", name, kindOf(a), kindOf(b)))
		case a != nil && b != nil:
			found, count := typeDifferences(a, b, only)
			diffs = append(diffs, found...)
			setAside += count
		case only.typeNamed(name):
			setAside++
		case b == nil:
			diffs = append(diffs, fmt.Sprintf("schema: the snapshot has %s %s, which the gateway's schema has not", kindOf(a), name))
		default:
			diffs = append(diffs, fmt.Sprintf("schema: the gateway's schema has %s %s, which the snapshot has not", kindOf(b), name))
		}
	}
	return append(diffs, listDifferences(snapshot, gateway, only)...), setAside
}

// typesOfBoth lists the names of the types of either schema, leaving out introspection's own and GraphQL's five
// built-in scalars (which introspection returns and valid GraphQL SDL does not redeclare).
func typesOfBoth(a, b *Schema) []string {
	names := map[string]bool{}
	for name, t := range a.Types {
		if t.Kind == Scalar && builtinScalar(name) {
			continue
		}
		names[name] = true
	}
	for name, t := range b.Types {
		if t.Kind == Scalar && builtinScalar(name) {
			continue
		}
		names[name] = true
	}
	var out []string
	for name := range names {
		if !strings.HasPrefix(name, "__") {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

// kindOf is a type's kind as a difference reads it.
func kindOf(t *Type) string {
	switch t.Kind {
	case Object:
		return "object type"
	case Interface:
		return "interface type"
	case Input:
		return "input type"
	}
	return strings.ToLower(t.Kind)
}

// typeDifferences names where two types of one name disagree, and counts what the list set aside.
func typeDifferences(a, b *Type, only *goOnly) ([]string, int) {
	var diffs []string
	setAside := 0
	switch a.Kind {
	case Object, Interface:
		for _, f := range a.Fields {
			g := b.field(f.Name)
			if g == nil {
				diffs = append(diffs, fmt.Sprintf("schema: the snapshot has field %s.%s, which the gateway's schema has not", a.Name, f.Name))
				continue
			}
			diffs = append(diffs, fieldDifferences(a.Name, f, g, only)...)
		}
		for _, g := range b.Fields {
			if a.field(g.Name) == nil && !only.field(a.Name, g.Name) {
				diffs = append(diffs, fmt.Sprintf("schema: the gateway's schema has field %s.%s, which the snapshot has not", a.Name, g.Name))
			} else if a.field(g.Name) == nil {
				setAside++
			}
		}
		if !equalStrings(a.Interfaces, b.Interfaces) {
			diffs = append(diffs, fmt.Sprintf("schema: type %s implements %s in the snapshot and %s in the gateway's schema",
				a.Name, strings.Join(sorted(a.Interfaces), ", "), strings.Join(sorted(b.Interfaces), ", ")))
		}
	case Input:
		for _, f := range a.Input {
			if g := b.inputField(f.Name); g == nil {
				diffs = append(diffs, fmt.Sprintf("schema: the snapshot has input field %s.%s, which the gateway's schema has not", a.Name, f.Name))
			} else {
				diffs = append(diffs, valueDifferences("input field", a.Name, f, g)...)
			}
		}
		for _, g := range b.Input {
			if a.inputField(g.Name) == nil && !only.field(a.Name, g.Name) {
				diffs = append(diffs, fmt.Sprintf("schema: the gateway's schema has input field %s.%s, which the snapshot has not", a.Name, g.Name))
			} else if a.inputField(g.Name) == nil {
				setAside++
			}
		}
	case Enum:
		for _, v := range a.Enum {
			if b.enumValue(v.Name) == nil {
				diffs = append(diffs, fmt.Sprintf("schema: the snapshot has value %s of enum %s, which the gateway's schema has not", v.Name, a.Name))
			}
		}
		for _, v := range b.Enum {
			if a.enumValue(v.Name) == nil && !only.field(a.Name, v.Name) {
				diffs = append(diffs, fmt.Sprintf("schema: the gateway's schema has value %s of enum %s, which the snapshot has not", v.Name, a.Name))
			} else if a.enumValue(v.Name) == nil {
				setAside++
			}
		}
	case Union:
		if !equalStrings(a.Members, b.Members) {
			diffs = append(diffs, fmt.Sprintf("schema: union %s is %s in the snapshot and %s in the gateway's schema",
				a.Name, strings.Join(sorted(a.Members), " | "), strings.Join(sorted(b.Members), " | ")))
		}
	}
	return diffs, setAside
}

// fieldDifferences names where a field both have disagrees: its type, and its arguments but those the list names.
func fieldDifferences(typeName string, a, b *Field, only *goOnly) []string {
	var diffs []string
	if a.Type.String() != b.Type.String() {
		diffs = append(diffs, fmt.Sprintf("schema: field %s.%s is %s in the snapshot and %s in the gateway's schema", typeName, a.Name, a.Type, b.Type))
	}
	namedArgs := only.args(typeName, a.Name)
	for _, x := range a.Args {
		y := b.arg(x.Name)
		if y == nil {
			if !contains(namedArgs, x.Name) {
				diffs = append(diffs, fmt.Sprintf("schema: the snapshot has argument %s of %s.%s, which the gateway's schema has not", x.Name, typeName, a.Name))
			}
			continue
		}
		diffs = append(diffs, valueDifferences("argument", typeName+"."+a.Name, x, y)...)
	}
	for _, y := range b.Args {
		if a.arg(y.Name) == nil && !contains(namedArgs, y.Name) {
			diffs = append(diffs, fmt.Sprintf("schema: the gateway's schema has argument %s of %s.%s, which the snapshot has not", y.Name, typeName, a.Name))
		}
	}
	return diffs
}

// valueDifferences names where an argument or an input field both have disagrees: its type and its default. The
// holder is the type for an input field, and the field for an argument.
func valueDifferences(what, holder string, a, b *InputValue) []string {
	switch {
	case a.Type.String() != b.Type.String():
		return []string{fmt.Sprintf("schema: %s %s of %s is %s in the snapshot and %s in the gateway's schema", what, a.Name, holder, a.Type, b.Type)}
	case a.Default == nil && b.Default != nil:
		return []string{fmt.Sprintf("schema: %s %s of %s has the default %s in the gateway's schema and none in the snapshot", what, a.Name, holder, b.Default)}
	case a.Default != nil && b.Default == nil:
		return []string{fmt.Sprintf("schema: %s %s of %s has the default %s in the snapshot and none in the gateway's schema", what, a.Name, holder, a.Default)}
	case !equalValues(a.Default, b.Default):
		return []string{fmt.Sprintf("schema: %s %s of %s has the default %s in the snapshot and %s in the gateway's schema", what, a.Name, holder, a.Default, b.Default)}
	}
	return nil
}

// listDifferences names what gql/go-only.graphql names and explains nothing: a field the gateway's schema has not, or
// one the snapshot has too, and an argument named of which the same is true.
func listDifferences(snapshot, gateway *Schema, only *goOnly) []string {
	var diffs []string
	for _, n := range only.listed() {
		x, y := fieldOf(snapshot, n.typeName, n.fieldName), fieldOf(gateway, n.typeName, n.fieldName)
		if !hasField(gateway, n.typeName, n.fieldName) {
			diffs = append(diffs, fmt.Sprintf("schema: go-only.graphql names %s, which the gateway's schema has not", n))
			continue
		}
		if hasField(snapshot, n.typeName, n.fieldName) && len(n.args) == 0 {
			diffs = append(diffs, fmt.Sprintf("schema: go-only.graphql names %s, which the snapshot has too", n))
		}
		for _, arg := range n.args {
			switch {
			case x != nil && x.arg(arg) != nil:
				diffs = append(diffs, fmt.Sprintf("schema: go-only.graphql names argument %s of %s, which the snapshot has too", arg, n))
			case y == nil || y.arg(arg) == nil:
				diffs = append(diffs, fmt.Sprintf("schema: go-only.graphql names argument %s of %s, which the gateway's schema has not", arg, n))
			}
		}
	}
	return diffs
}

// hasField says whether the schema has the type and, in it, the field, the input field or the enum value.
func hasField(s *Schema, typeName, fieldName string) bool {
	t := s.Types[typeName]
	return t != nil && (t.field(fieldName) != nil || t.inputField(fieldName) != nil || t.enumValue(fieldName) != nil)
}

// fieldOf is the field of the type in the schema, or nil.
func fieldOf(s *Schema, typeName, fieldName string) *Field {
	if s.Types[typeName] == nil {
		return nil
	}
	return s.Types[typeName].field(fieldName)
}

// equalValues says whether two values are the same for a client: numbers by their amount, the rest as GraphQL writes
// them.
func equalValues(a, b *Value) bool {
	if a == nil || b == nil {
		return a == b
	}
	if sameNumber(a.Kind) && sameNumber(b.Kind) {
		return numberEqual(a.Raw, b.Raw)
	}
	if a.Kind != b.Kind || len(a.List) != len(b.List) || len(a.Object) != len(b.Object) {
		return false
	}
	switch a.Kind {
	case StringValue, IntValue, FloatValue, BooleanValue, NullValue, EnumValueKind:
		return a.Raw == b.Raw
	case ListValue:
		for i, one := range a.List {
			if !equalValues(one, b.List[i]) {
				return false
			}
		}
	case ObjectValue:
		for i, one := range a.Object {
			if one.Name != b.Object[i].Name || !equalValues(one.Value, b.Object[i].Value) {
				return false
			}
		}
	}
	return true
}

// sameNumber says whether the kind is a number's.
func sameNumber(kind string) bool {
	return kind == IntValue || kind == FloatValue
}

// numberEqual says whether two numbers as GraphQL writes them are the same amount: 1, 1.0 and 1e0 are.
func numberEqual(a, b string) bool {
	x, ok := new(big.Rat).SetString(a)
	if !ok {
		return a == b
	}
	y, ok := new(big.Rat).SetString(b)
	return ok && x.Cmp(y) == 0
}

// equalStrings says whether two lists hold the same names, whatever their order.
func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	counts := map[string]int{}
	for _, one := range a {
		counts[one]++
	}
	for _, one := range b {
		if counts[one] == 0 {
			return false
		}
		counts[one]--
	}
	return true
}
