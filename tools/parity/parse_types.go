package main

import "sort"

// typeRef reads a type as a field names it: a name, or a list of one, each followed by an exclamation mark when it
// may not be null.
func (p *parser) typeRef() (*TypeRef, error) {
	if p.accept("[") {
		elem, err := p.typeRef()
		if err != nil {
			return nil, err
		}
		if err := p.expect("]"); err != nil {
			return nil, err
		}
		t := &TypeRef{Elem: elem}
		t.NonNull = p.accept("!")
		return t, nil
	}
	name, err := p.name("a type")
	if err != nil {
		return nil, err
	}
	t := &TypeRef{Name: name}
	t.NonNull = p.accept("!")
	return t, nil
}

// value reads a constant value: an int, a float, a string, a boolean, null, an enum's name, a list or an object.
func (p *parser) value() (*Value, error) {
	tok := p.tok()
	if tok.kind == tkEnd {
		return nil, p.fail("a value was expected, not %s", describe(tok))
	}
	p.at++
	v := &Value{}
	switch {
	case tok.kind == tkInt:
		v.Kind, v.Raw = IntValue, tok.text
	case tok.kind == tkFloat:
		v.Kind, v.Raw = FloatValue, tok.text
	case tok.kind == tkString:
		v.Kind, v.Raw = StringValue, tok.text
	case tok.kind == tkName:
		v.Kind, v.Raw = EnumValueKind, tok.text
		switch tok.text {
		case "true", "false":
			v.Kind = BooleanValue
		case "null":
			v.Kind = NullValue
		}
	case tok.kind == tkPunct && tok.text == "[":
		v.Kind = ListValue
		for !p.accept("]") {
			one, err := p.value()
			if err != nil {
				return nil, err
			}
			v.List = append(v.List, one)
		}
	case tok.kind == tkPunct && tok.text == "{":
		v.Kind = ObjectValue
		for !p.accept("}") {
			name, err := p.name("the name of a field of an object")
			if err != nil {
				return nil, err
			}
			if err := p.expect(":"); err != nil {
				return nil, err
			}
			one, err := p.value()
			if err != nil {
				return nil, err
			}
			v.Object = append(v.Object, ObjectField{Name: name, Value: one})
		}
		sort.Slice(v.Object, func(i, j int) bool { return v.Object[i].Name < v.Object[j].Name })
	default:
		return nil, p.failAt(tok, "a value was expected, not %s", describe(tok))
	}
	return v, nil
}

// directives reads the directives applied to what stands before them, and says whether one of them is deprecated and
// with what reason. The others are read and kept nowhere: introspection does not tell of them, so there is nothing
// to compare them with. What a directive is given is a value for each of its arguments.
func (p *parser) directives() (deprecated bool, reason string, err error) {
	for p.tok().kind == tkPunct && p.tok().text == "@" {
		at := p.tok()
		p.at++
		name, err := p.name("the name of a directive")
		if err != nil {
			return false, "", err
		}
		args := map[string]*Value{}
		if p.accept("(") {
			for !p.accept(")") {
				given, err := p.name("the name of an argument of a directive")
				if err != nil {
					return false, "", err
				}
				if err := p.expect(":"); err != nil {
					return false, "", err
				}
				value, err := p.value()
				if err != nil {
					return false, "", err
				}
				if _, twice := args[given]; twice {
					return false, "", p.failAt(at, "directive @%s is given %s twice", name, given)
				}
				args[given] = value
			}
		}
		if name == "deprecated" {
			deprecated = true
			reason = defaultReason
			if args["reason"] != nil && args["reason"].Kind == StringValue {
				reason = args["reason"].Raw
			}
		}
	}
	return deprecated, reason, nil
}

// union reads a union type, after its first word: the types that may answer.
func (p *parser) union(s *Schema, start token, description string, extended bool) error {
	p.at++
	name, err := p.name("the name of a type")
	if err != nil {
		return err
	}
	t, err := p.defined(s, start, name, Union, description, extended)
	if err != nil {
		return err
	}
	if _, _, err := p.directives(); err != nil {
		return err
	}
	if err := p.expect("="); err != nil {
		return err
	}
	p.accept("|")
	for {
		one, err := p.name("the name of a type of a union")
		if err != nil {
			return err
		}
		if !t.hasMember(one) {
			t.Members = append(t.Members, one)
		}
		if !p.accept("|") {
			return nil
		}
	}
}

// scalar reads a scalar type, after its first word.
func (p *parser) scalar(s *Schema, start token, description string, extended bool) error {
	p.at++
	name, err := p.name("the name of a type")
	if err != nil {
		return err
	}
	if _, err := p.defined(s, start, name, Scalar, description, extended); err != nil {
		return err
	}
	_, _, err = p.directives()
	return err
}

// enum reads an enum type and its values, after its first word.
func (p *parser) enum(s *Schema, start token, description string, extended bool) error {
	p.at++
	name, err := p.name("the name of a type")
	if err != nil {
		return err
	}
	t, err := p.defined(s, start, name, Enum, description, extended)
	if err != nil {
		return err
	}
	if _, _, err := p.directives(); err != nil {
		return err
	}
	if err := p.expect("{"); err != nil {
		return err
	}
	for !p.accept("}") {
		if p.tok().kind == tkEnd {
			return p.failAt(start, "the value list of enum %s is not closed", name)
		}
		at := p.tok()
		one := EnumValue{Description: p.description()}
		if one.Name, err = p.name("the name of an enum value"); err != nil {
			return err
		}
		if t.enumValue(one.Name) != nil {
			return p.failAt(at, "value %s is defined twice in enum %s", one.Name, name)
		}
		if one.Deprecated, one.Reason, err = p.directives(); err != nil {
			return err
		}
		t.Enum = append(t.Enum, one)
	}
	return nil
}

// inputObject reads an input type and its fields, after its first word.
func (p *parser) inputObject(s *Schema, start token, description string, extended bool) error {
	p.at++
	name, err := p.name("the name of a type")
	if err != nil {
		return err
	}
	t, err := p.defined(s, start, name, Input, description, extended)
	if err != nil {
		return err
	}
	if _, _, err := p.directives(); err != nil {
		return err
	}
	if err := p.expect("{"); err != nil {
		return err
	}
	for !p.accept("}") {
		if p.tok().kind == tkEnd {
			return p.failAt(start, "the field list of input %s is not closed", name)
		}
		at := p.tok()
		one, err := p.inputValue()
		if err != nil {
			return err
		}
		if t.inputField(one.Name) != nil {
			return p.failAt(at, "input field %s is defined twice in type %s", one.Name, name)
		}
		t.Input = append(t.Input, one)
	}
	return nil
}

// directiveDefinition reads the definition of a directive, after its first word.
func (p *parser) directiveDefinition(s *Schema, start token, description string) error {
	p.at++
	if err := p.expect("@"); err != nil {
		return err
	}
	name, err := p.name("the name of a directive")
	if err != nil {
		return err
	}
	if s.directive(name) != nil {
		return p.failAt(start, "directive @%s is defined twice", name)
	}
	d := &Directive{Name: name, Description: description}
	if p.accept("(") {
		for !p.accept(")") {
			one, err := p.inputValue()
			if err != nil {
				return err
			}
			d.Args = append(d.Args, one)
		}
	}
	if d.Repeatable = p.isName("repeatable"); d.Repeatable {
		p.at++
	}
	on, err := p.name("`on`")
	if err != nil {
		return err
	}
	if on != "on" {
		return p.fail("`on` was expected, not %s", on)
	}
	p.accept("|")
	for {
		one, err := p.name("a directive location")
		if err != nil {
			return err
		}
		d.Locations = append(d.Locations, one)
		if !p.accept("|") {
			break
		}
	}
	s.Directives = append(s.Directives, d)
	return nil
}

// extension reads an extension, after its first word: a schema's operations, or what a type gains, joined to the
// type there.
func (p *parser) extension(s *Schema, start token) error {
	p.at++
	switch p.tok().text {
	case "schema":
		return p.schema(s)
	case "type":
		p.at++
		return p.objectType(s, start, Object, "", true)
	case "interface":
		p.at++
		return p.objectType(s, start, Interface, "", true)
	case "union":
		return p.union(s, start, "", true)
	case "enum":
		return p.enum(s, start, "", true)
	case "input":
		return p.inputObject(s, start, "", true)
	case "scalar":
		return p.scalar(s, start, "", true)
	}
	return p.fail("schema or a type was expected after extend, not %s", describe(p.tok()))
}
