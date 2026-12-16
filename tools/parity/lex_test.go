package main

import (
	"strings"
	"testing"
)

// tokens reads a whole document into its tokens, the end included.
func tokens(t *testing.T, source, text string) []token {
	t.Helper()
	got, err := tokenize(source, text)
	if err != nil {
		t.Fatalf("%s: %v", source, err)
	}
	return got
}

// TestTheLexerReadsWhatASchemaIsWrittenWith: each kind of what a document holds is read as one token with the text
// or the value it carries; a comment, the separators and a byte order mark are skipped; and a token knows where it
// stands.
func TestTheLexerReadsWhatASchemaIsWrittenWith(t *testing.T) {
	text := "# a comment to the line's end\nname _x9 42 -7 1.5 1e3 -2.5E-3 \"a\\n\\\"b\\u0041\" \"\"\"\n  line one\n  line \"two\" \"\"\" " +
		"... ! $ & ( ) : = @ [ ] { | } , \xEF\xBB\xBFafter"
	want := []token{
		{kind: tkName, text: "name"}, {kind: tkName, text: "_x9"},
		{kind: tkInt, text: "42"}, {kind: tkInt, text: "-7"},
		{kind: tkFloat, text: "1.5"}, {kind: tkFloat, text: "1e3"}, {kind: tkFloat, text: "-2.5E-3"},
		{kind: tkString, text: "a\n\"bA"},
		{kind: tkString, text: "line one\nline \"two\" ", block: true},
		{kind: tkPunct, text: "..."},
	}
	for _, punct := range strings.Fields("! $ & ( ) : = @ [ ] { | }") {
		want = append(want, token{kind: tkPunct, text: punct})
	}
	want = append(want, token{kind: tkName, text: "after"}, token{kind: tkEnd})
	got := tokens(t, "document", text)
	if len(got) != len(want) {
		t.Fatalf("%d tokens were read and %d were expected:\n%+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i].kind != want[i].kind || got[i].text != want[i].text || got[i].block != want[i].block {
			t.Errorf("token %d is %+v, and %+v was expected", i, got[i], want[i])
		}
	}
	if got[0].line != 2 || got[0].column != 1 || got[9].line != 4 || got[9].column != 18 {
		t.Errorf("the first token stands at line %d column %d and the ninth at %d, %d; 2, 1 and 4, 18 were expected",
			got[0].line, got[0].column, got[9].line, got[9].column)
	}
}

// TestTheLexerRefusesWhatIsNotWritten: what no document holds is refused where it stands, with the place named.
func TestTheLexerRefusesWhatIsNotWritten(t *testing.T) {
	for _, one := range []struct{ text, refusal string }{
		{`"abc`, "document:1:1: a string is not closed"},
		{`"a\q"`, `document:1:4: a backslash precedes "q", which it does not escape`},
		{`"a\u12G4"`, "document:1:4: a unicode escape is not four hexadecimal digits"},
		{"\"a\nb\"", "document:1:3: a string of one quote holds a line break"},
		{`"a\`, "document:1:3: a string ends in a backslash"},
		{`type A { a: 1. }`, "document:1:13: a number has a point and no digits after it"},
		{`1e`, "document:1:1: a number has an exponent and no digits in it"},
		{`-x`, `document:1:1: a number begins with "-x"`},
		{`~`, `document:1:1: a character begins no token: "~"`},
		{`"""abc`, "document:1:1: a block string is not closed"},
	} {
		if _, err := tokenize("document", one.text); err == nil || err.Error() != one.refusal {
			t.Errorf("%q is refused with %v, and %q was expected", one.text, err, one.refusal)
		}
	}
}

// TestABlockStringIsReadAsTheLanguageReadsIt: the indentation common to a block string's lines after the first is
// removed, the blank lines at its two ends are dropped, three quotes are escaped by a backslash, and every kind of
// line break is one.
func TestABlockStringIsReadAsTheLanguageReadsIt(t *testing.T) {
	for _, one := range []struct{ written, value string }{
		{"\"\"\"\n  a\n  b\"\"\"", "a\nb"},
		{"\"\"\"a\n  b\"\"\"", "a\nb"},
		{"\"\"\"\n\n  a\n\n  b\n\n\"\"\"", "a\n\nb"},
		{"\"\"\"\n  a\n    b\n  c\"\"\"", "a\n  b\nc"},
		{"\"\"\"\n  a \\\"\"\" b\n\"\"\"", "a \"\"\" b"},
		{"\"\"\"\r\n  a\r\n  b\"\"\"", "a\nb"},
		{"\"\"\"\n\ta\n\tb\"\"\"", "a\nb"},
		{"\"\"\"\n  a\n\n  b\"\"\"", "a\n\nb"},
		{"\"\"\"\n  a\n     \n  b\"\"\"", "a\n   \nb"},
	} {
		t.Run(one.written, func(t *testing.T) {
			got := tokens(t, "block", one.written)
			if len(got) != 2 || got[0].kind != tkString || !got[0].block || got[0].text != one.value {
				t.Errorf("read as %+v, and a block string of the value %q was expected", got, one.value)
			}
		})
	}
}

// TestADescriptionSurvivesBeingWrittenAndRead: a description is written by the printer and read by the lexer to the
// same text, whatever it holds: quotes, line breaks, blank lines, tabs, characters beyond ASCII, a backslash, three
// quotes, a character of control, or white space at an end.
func TestADescriptionSurvivesBeingWrittenAndRead(t *testing.T) {
	for _, text := range []string{
		"simple", `with "quotes"`, "line one\nline two", "ends with a space ", "starts\twith a tab", "a\ttab inside",
		"blank\n\nline", "unicode é 中 \U0001F600", `backslash \ and "quote"`, `triple """ inside`, `ends with a backslash \`,
		"control \x01 char", "carriage \r return", "crlf\r\nend", "\nstarts with a break", "ends with a break\n",
		"   ", "\t", "a\n   \nb", "\"", "\"\"\"\n", "x\n\n", "a line of a hundred characters and more, which the printer writes as it is and does not break: " + strings.Repeat("x", 60),
	} {
		t.Run(text, func(t *testing.T) {
			schema := newSchema()
			schema.typeNamed("S", Scalar).Description = text
			written := printSchema(schema)
			read, err := parseDocuments(map[string]string{"written": string(written)})
			if err != nil {
				t.Fatalf("%q written as %q: %v", text, written, err)
			}
			if got := read.Types["S"].Description; got != text {
				t.Errorf("written as %q, the description reads back as %q", written, got)
			}
		})
	}
}

// TestAValueIsWrittenInOneForm: a value is written as the language writes it: a string in double quotes, a list in
// brackets, an object's fields by name.
func TestAValueIsWrittenInOneForm(t *testing.T) {
	for _, one := range []struct {
		value *Value
		text  string
	}{
		{&Value{Kind: IntValue, Raw: "42"}, "42"},
		{&Value{Kind: FloatValue, Raw: "-1.5"}, "-1.5"},
		{&Value{Kind: StringValue, Raw: "x\"y"}, `"x\"y"`},
		{&Value{Kind: BooleanValue, Raw: "true"}, "true"},
		{&Value{Kind: NullValue}, "null"},
		{&Value{Kind: EnumValueKind, Raw: "BUY"}, "BUY"},
		{&Value{Kind: ListValue, List: []*Value{{Kind: EnumValueKind, Raw: "BUY"}, {Kind: NullValue}}}, "[BUY, null]"},
		{&Value{Kind: ListValue, List: []*Value{{Kind: StringValue, Raw: "a"}, {Kind: StringValue, Raw: "b"}}}, `["a", "b"]`},
		{&Value{Kind: ObjectValue, Object: []ObjectField{
			{Name: "a", Value: &Value{Kind: StringValue, Raw: "x"}},
			{Name: "b", Value: &Value{Kind: IntValue, Raw: "2"}},
		}}, `{a: "x", b: 2}`},
	} {
		if got := one.value.String(); got != one.text {
			t.Errorf("a value of the kind %s is written %s, and %s was expected", one.value.Kind, got, one.text)
		}
	}
}
