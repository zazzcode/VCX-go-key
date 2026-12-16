package main

// goOnly is what gql/go-only.graphql names: the types whose presence is not compared, and for each field, input field
// or enum value named, the arguments of it that are not compared, when the definition names any.
type goOnly struct {
	types  map[string]bool
	fields map[string]map[string][]string // the type's name, the field's, then the arguments named
}

// field says whether the field of the type is named.
func (g *goOnly) field(typeName, fieldName string) bool {
	return g != nil && g.fields[typeName] != nil && g.fields[typeName][fieldName] != nil
}

// args are the arguments of the field named, those that are not compared; nil when the field is not named.
func (g *goOnly) args(typeName, fieldName string) []string {
	if g == nil || g.fields[typeName] == nil {
		return nil
	}
	return g.fields[typeName][fieldName][:]
}

// typeNamed says whether the type is named.
func (g *goOnly) typeNamed(name string) bool {
	return g != nil && g.types[name]
}
