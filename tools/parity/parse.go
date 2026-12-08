package main

import "strings"

// A parser reads documents of GraphQL's type system language into one schema: the files gqlgen is configured with,
// the schema the printer writes, or the list of what exists in Go only. It reads what defines a schema, and refuses
// an executable definition. A refusal names where it stands: one of a definition at the definition's first word, one
// of what a definition holds at the first token of that.
type parser struct {
	source  string
	tokens  []token
	at      int
	loose   bool              // a list read on its own: an extension of a type the documents do not define makes the type
	waiting *map[string]error // the types an extension made before any definition of them, each with its refusal if none comes
}

// parseDocuments reads documents into one schema, each under its name for its errors: a type is defined once, and an
// extension of it may stand in any document, before the definition or after it.
func parseDocuments(documents map[string]string) (*Schema, error) {
	return parse(documents, false)
}

// parseAlone reads documents that stand without the schema they belong to, a list of what a schema read elsewhere
// gains: an extension of a type the documents do not define makes the type, and what it holds is the list's.
func parseAlone(documents map[string]string) (*Schema, error) {
	return parse(documents, true)
}

// parse reads documents into one schema, by the order of their names. An extension that meets no type makes the
// type and waits: the definition may stand in a document read later, and joined to it the extension is; if none
// comes, the extension is refused where it stands. A schema that says not which type each operation has is given
// GraphQL's own: the types named Query, Mutation and Subscription.
func parse(documents map[string]string, loose bool) (*Schema, error) {
	s := newSchema()
	waiting := map[string]error{}
	for _, source := range sortedKeys(documents) {
		tokens, err := tokenize(source, documents[source])
		if err != nil {
			return nil, err
		}
		p := &parser{source: source, tokens: tokens, loose: loose, waiting: &waiting}
		for p.tok().kind != tkEnd {
			if err := p.definition(s); err != nil {
				return nil, err
			}
		}
	}
	for _, name := range sortedKeys(waiting) {
		return nil, waiting[name]
	}
	if len(s.Operations) == 0 {
		for _, operation := range strings.Fields(operations) {
			if name := strings.ToUpper(operation[:1]) + operation[1:]; s.Types[name] != nil {
				s.Operations[operation] = name
			}
		}
	}
	return s, nil
}

// tokenize reads a whole document into its tokens, the last of which is the end.
func tokenize(source, text string) ([]token, error) {
	l := newLexer(source, text)
	var tokens []token
	for {
		tok, err := l.next()
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, tok)
		if tok.kind == tkEnd {
			return tokens, nil
		}
	}
}

// tok is the next token, the end from the end on.
func (p *parser) tok() token {
	return p.tokens[min(p.at, len(p.tokens)-1)]
}

// fail is an error at the next token.
func (p *parser) fail(format string, args ...any) error {
	return p.failAt(p.tok(), format, args...)
}

// failAt is an error at a token.
func (p *parser) failAt(at token, format string, args ...any) error {
	return errorf(p.source, at.line, at.column, format, args...)
}

// describe is a token as an error names it: a punctuator in quotes, a name as it is.
func describe(tok token) string {
	switch tok.kind {
	case tkEnd:
		return "the end of the document"
	case tkName, tkInt, tkFloat:
		return tok.text
	case tkString:
		return "a string"
	case tkPunct:
		return `"` + tok.text + `"`
	}
	return "a token"
}

// accept takes the next token when it is the punctuator, and says whether it did.
func (p *parser) accept(punct string) bool {
	if tok := p.tok(); tok.kind == tkPunct && tok.text == punct {
		p.at++
		return true
	}
	return false
}

// expect takes the next token when it is the punctuator, and fails when it is not.
func (p *parser) expect(punct string) error {
	if !p.accept(punct) {
		return p.fail("%q was expected, not %s", punct, describe(p.tok()))
	}
	return nil
}

// name takes the next token when it is a name; what says which name was expected.
func (p *parser) name(what string) (string, error) {
	if tok := p.tok(); tok.kind == tkName {
		p.at++
		return tok.text, nil
	}
	return "", p.fail("%s was expected, not %s", what, describe(p.tok()))
}

// description reads a description when the next token is one.
func (p *parser) description() string {
	if tok := p.tok(); tok.kind == tkString {
		p.at++
		return tok.text
	}
	return ""
}

// isName says whether the next token is the name given.
func (p *parser) isName(name string) bool {
	return p.tok().kind == tkName && p.tok().text == name
}

// definition reads one definition of a document: a description, then a schema, a type, a directive or an extension.
// Each reader is given the definition's first word, where a refusal of the whole definition stands.
func (p *parser) definition(s *Schema) error {
	description := p.description()
	start := p.tok()
	if start.kind != tkName {
		return p.failAt(start, "a definition begins with a name, not %s", describe(start))
	}
	switch start.text {
	case "schema":
		return p.schema(s)
	case "type":
		p.at++
		return p.objectType(s, start, Object, description, false)
	case "interface":
		p.at++
		return p.objectType(s, start, Interface, description, false)
	case "union":
		return p.union(s, start, description, false)
	case "scalar":
		return p.scalar(s, start, description, false)
	case "enum":
		return p.enum(s, start, description, false)
	case "input":
		return p.inputObject(s, start, description, false)
	case "directive":
		return p.directiveDefinition(s, start, description)
	case "extend":
		return p.extension(s, start)
	case "query", "mutation", "subscription", "fragment":
		return p.failAt(start, "%s begins an executable definition, and this reads a schema", start.text)
	}
	return p.failAt(start, "%s begins no definition", start.text)
}

// schema reads a schema definition: which type each operation has.
func (p *parser) schema(s *Schema) error {
	p.at++
	if _, _, err := p.directives(); err != nil {
		return err
	}
	if err := p.expect("{"); err != nil {
		return err
	}
	for !p.accept("}") {
		at := p.tok()
		operation, err := p.name("query, mutation or subscription")
		if err != nil {
			return err
		}
		if !contains(strings.Fields(operations), operation) {
			return p.failAt(at, "%s is no operation", operation)
		}
		if err := p.expect(":"); err != nil {
			return err
		}
		named, err := p.name("the type of an operation")
		if err != nil {
			return err
		}
		p.accept(";")
		s.Operations[operation] = named
	}
	return nil
}

// defined is the type of a definition: made with its kind and its description, or the one there when the definition
// extends it. A type defined twice fails, and so does an extension of a type of another kind. An extension that meets
// no type makes it and has it wait for its definition, which may stand in a document read later; read on its own, a
// list's extension needs no definition.
func (p *parser) defined(s *Schema, start token, name, kind, description string, extended bool) (*Type, error) {
	t := s.Types[name]
	if t == nil {
		if extended && !p.loose {
			(*p.waiting)[name] = p.failAt(start, "type %s is extended, and it is not defined", name)
		}
		t = s.typeNamed(name, kind)
		t.Description = description
		return t, nil
	}
	if t.Kind != kind {
		if extended {
			return nil, p.failAt(start, "type %s is %s and is extended as %s", name, t.Kind, kind)
		}
		return nil, p.failAt(start, "type %s is defined twice", name)
	}
	if extended {
		return t, nil
	}
	if _, waiting := (*p.waiting)[name]; waiting {
		delete(*p.waiting, name)
		t.Description = description
		return t, nil
	}
	return nil, p.failAt(start, "type %s is defined twice", name)
}

// objectType reads an object or an interface type, after its first word: the interfaces it implements, the directives
// on it and its fields. Extended, the fields join the type's.
func (p *parser) objectType(s *Schema, start token, kind, description string, extended bool) error {
	name, err := p.name("the name of a type")
	if err != nil {
		return err
	}
	t, err := p.defined(s, start, name, kind, description, extended)
	if err != nil {
		return err
	}
	if p.isName("implements") {
		p.at++
		for {
			p.accept("&")
			one, err := p.name("the name of an interface")
			if err != nil {
				return err
			}
			if !t.hasInterface(one) {
				t.Interfaces = append(t.Interfaces, one)
			}
			if !p.accept("&") {
				break
			}
		}
	}
	if _, _, err := p.directives(); err != nil {
		return err
	}
	if !p.accept("{") {
		return nil
	}
	for !p.accept("}") {
		if p.tok().kind == tkEnd {
			return p.failAt(start, "the field list of type %s is not closed", name)
		}
		if err := p.field(t); err != nil {
			return err
		}
	}
	return nil
}

// field reads one field of a type: its description, its arguments, its type and the directives on it.
func (p *parser) field(t *Type) error {
	at := p.tok()
	f := &Field{Description: p.description()}
	name, err := p.name("the name of a field")
	if err != nil {
		return err
	}
	if t.field(name) != nil {
		return p.failAt(at, "field %s is defined twice in type %s", name, t.Name)
	}
	f.Name = name
	if p.accept("(") {
		for !p.accept(")") {
			one, err := p.inputValue()
			if err != nil {
				return err
			}
			if f.arg(one.Name) != nil {
				return p.failAt(at, "argument %s of %s.%s is defined twice", one.Name, t.Name, name)
			}
			f.Args = append(f.Args, one)
		}
	}
	if err := p.expect(":"); err != nil {
		return err
	}
	if f.Type, err = p.typeRef(); err != nil {
		return err
	}
	if f.Deprecated, f.Reason, err = p.directives(); err != nil {
		return err
	}
	t.Fields = append(t.Fields, f)
	return nil
}

// inputValue reads an argument or an input field: its description, its name, its type and its default.
func (p *parser) inputValue() (*InputValue, error) {
	if p.tok().kind == tkEnd {
		return nil, p.fail("a list is not closed")
	}
	one := &InputValue{Description: p.description()}
	name, err := p.name("the name of an argument or of an input field")
	if err != nil {
		return nil, err
	}
	one.Name = name
	if err := p.expect(":"); err != nil {
		return nil, err
	}
	if one.Type, err = p.typeRef(); err != nil {
		return nil, err
	}
	if p.accept("=") {
		if one.Default, err = p.value(); err != nil {
			return nil, err
		}
	}
	_, _, err = p.directives()
	return one, err
}
