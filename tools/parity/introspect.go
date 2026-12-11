package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// An introspection answer is read in three steps: the whole answer or document, then its __schema object, then the
// schema in the form the comparison reads.

// introspectionObject is the __schema object of an introspection result: the answer of a server, which holds it under
// data, or a document that holds it at the top. An answer with errors is refused.
func introspectionObject(data []byte) ([]byte, error) {
	var document map[string]json.RawMessage
	if err := json.Unmarshal(data, &document); err != nil {
		return nil, fmt.Errorf("an introspection result is a JSON object: %w", err)
	}
	if failures, ok := document["errors"]; ok && !bytes.Equal(bytes.TrimSpace(failures), []byte("null")) && !bytes.Equal(bytes.TrimSpace(failures), []byte("[]")) {
		return nil, fmt.Errorf("the server answered errors: %s", failures)
	}
	if schema, ok := document["__schema"]; ok {
		return schema, nil
	}
	var answer map[string]json.RawMessage
	if data, ok := document["data"]; ok && json.Unmarshal(data, &answer) == nil {
		if schema, ok := answer["__schema"]; ok {
			return schema, nil
		}
	}
	return nil, errors.New("the introspection result holds no __schema")
}

// The introspection result as a server writes it: what is read is named, and the rest is left as it is.
type (
	iSchema struct {
		Query        *iNamed       `json:"queryType"`
		Mutation     *iNamed       `json:"mutationType"`
		Subscription *iNamed       `json:"subscriptionType"`
		Types        []*iType      `json:"types"`
		Directives   []*iDirective `json:"directives"`
	}
	iNamed struct {
		Name string `json:"name"`
	}
	iType struct {
		Kind          string        `json:"kind"`
		Name          *string       `json:"name"`
		Description   *string       `json:"description"`
		OfType        *iType        `json:"ofType"`
		Fields        []*iField     `json:"fields"`
		InputFields   []*iInput     `json:"inputFields"`
		EnumValues    []*iEnumValue `json:"enumValues"`
		Interfaces    []*iType      `json:"interfaces"`
		PossibleTypes []*iType      `json:"possibleTypes"`
	}
	iField struct {
		Name              string    `json:"name"`
		Description       *string   `json:"description"`
		Args              []*iInput `json:"args"`
		Type              *iType    `json:"type"`
		IsDeprecated      bool      `json:"isDeprecated"`
		DeprecationReason *string   `json:"deprecationReason"`
	}
	iInput struct {
		Name         string  `json:"name"`
		Description  *string `json:"description"`
		Type         *iType  `json:"type"`
		DefaultValue *string `json:"defaultValue"`
	}
	iEnumValue struct {
		Name              string  `json:"name"`
		Description       *string `json:"description"`
		IsDeprecated      bool    `json:"isDeprecated"`
		DeprecationReason *string `json:"deprecationReason"`
	}
	iDirective struct {
		Name         string    `json:"name"`
		Description  *string   `json:"description"`
		Locations    []string  `json:"locations"`
		Args         []*iInput `json:"args"`
		IsRepeatable bool      `json:"isRepeatable"`
	}
)

// schemaFromIntrospection reads a __schema object into a schema. Introspection's own types, the ones named with two
// underscores, are left out.
func schemaFromIntrospection(object []byte) (*Schema, error) {
	var in iSchema
	if err := json.Unmarshal(object, &in); err != nil {
		return nil, fmt.Errorf("the __schema object: %w", err)
	}
	s := newSchema()
	for operation, t := range map[string]*iNamed{"query": in.Query, "mutation": in.Mutation, "subscription": in.Subscription} {
		if t != nil && !strings.HasPrefix(t.Name, "__") {
			s.Operations[operation] = t.Name
		}
	}
	for _, it := range in.Types {
		if it == nil || it.Name == nil || strings.HasPrefix(*it.Name, "__") {
			continue
		}
		t := s.typeNamed(*it.Name, it.Kind)
		if it.Description != nil {
			t.Description = *it.Description
		}
		for _, one := range it.Interfaces {
			if one != nil && one.Name != nil {
				t.Interfaces = append(t.Interfaces, *one.Name)
			}
		}
		for _, one := range it.PossibleTypes {
			if one != nil && one.Name != nil {
				t.Members = append(t.Members, *one.Name)
			}
		}
		for _, one := range it.Fields {
			if one == nil || strings.HasPrefix(one.Name, "__") {
				continue
			}
			f := &Field{Name: one.Name, Deprecated: one.IsDeprecated}
			if one.Description != nil {
				f.Description = *one.Description
			}
			if one.DeprecationReason != nil {
				f.Reason = *one.DeprecationReason
			}
			var err error
			if f.Type, err = typeRefOf(one.Type); err != nil {
				return nil, fmt.Errorf("field %s.%s: %w", t.Name, f.Name, err)
			}
			for _, arg := range one.Args {
				if value, err := inputOf(arg); err != nil {
					return nil, fmt.Errorf("field %s.%s: %w", t.Name, f.Name, err)
				} else if value != nil {
					f.Args = append(f.Args, value)
				}
			}
			t.Fields = append(t.Fields, f)
		}
		for _, one := range it.InputFields {
			if value, err := inputOf(one); err != nil {
				return nil, fmt.Errorf("type %s: %w", t.Name, err)
			} else if value != nil {
				t.Input = append(t.Input, value)
			}
		}
		for _, one := range it.EnumValues {
			if one == nil || strings.HasPrefix(one.Name, "__") {
				continue
			}
			v := EnumValue{Name: one.Name, Deprecated: one.IsDeprecated}
			if one.Description != nil {
				v.Description = *one.Description
			}
			if one.DeprecationReason != nil {
				v.Reason = *one.DeprecationReason
			}
			t.Enum = append(t.Enum, v)
		}
	}
	for _, one := range in.Directives {
		if one == nil || strings.HasPrefix(one.Name, "__") {
			continue
		}
		d := &Directive{Name: one.Name, Locations: one.Locations, Repeatable: one.IsRepeatable}
		if one.Description != nil {
			d.Description = *one.Description
		}
		for _, arg := range one.Args {
			if value, err := inputOf(arg); err != nil {
				return nil, fmt.Errorf("directive @%s: %w", d.Name, err)
			} else if value != nil {
				d.Args = append(d.Args, value)
			}
		}
		s.Directives = append(s.Directives, d)
	}
	return s, nil
}

// typeRefOf reads a type as introspection writes it: a list around one, a non-null mark on one, or a named type,
// which is the one with no type in it: its kind is its own, a scalar's or an object's.
func typeRefOf(it *iType) (*TypeRef, error) {
	if it == nil {
		return nil, errors.New("a type is missing")
	}
	if it.OfType == nil {
		if it.Name == nil {
			return nil, errors.New("a named type has no name")
		}
		return &TypeRef{Name: *it.Name}, nil
	}
	switch it.Kind {
	case "LIST":
		elem, err := typeRefOf(it.OfType)
		if err != nil {
			return nil, err
		}
		return &TypeRef{Elem: elem}, nil
	case "NON_NULL":
		inner, err := typeRefOf(it.OfType)
		if err != nil {
			return nil, err
		}
		if inner.NonNull {
			return nil, errors.New("a type is marked not null twice")
		}
		inner.NonNull = true
		return inner, nil
	}
	return nil, fmt.Errorf("the kind %q is neither a list nor a non-null mark", it.Kind)
}

// inputOf reads an argument or an input field, and nil when there is none. A default value comes as the text of a
// GraphQL value, and "null" is no default.
func inputOf(in *iInput) (*InputValue, error) {
	if in == nil || strings.HasPrefix(in.Name, "__") {
		return nil, nil
	}
	one := &InputValue{Name: in.Name}
	if in.Description != nil {
		one.Description = *in.Description
	}
	var err error
	if one.Type, err = typeRefOf(in.Type); err != nil {
		return nil, fmt.Errorf("argument %s: %w", in.Name, err)
	}
	if in.DefaultValue != nil && *in.DefaultValue != "null" {
		p := &parser{source: "the default value of " + in.Name, tokens: nil}
		if p.tokens, err = tokenize(p.source, *in.DefaultValue); err != nil {
			return nil, err
		}
		if one.Default, err = p.value(); err != nil {
			return nil, err
		}
		if p.tok().kind != tkEnd {
			return nil, p.fail("the default value is not one value")
		}
	}
	return one, nil
}
