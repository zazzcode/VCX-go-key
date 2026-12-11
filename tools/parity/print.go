package main

import (
	"fmt"
	"sort"
	"strings"
)

// defaultReason is why a field is deprecated when the schema gives no reason.
const defaultReason = "No longer supported"

// builtinScalar reports whether name is one of GraphQL's five built-in scalars, which SDL must not redeclare.
func builtinScalar(name string) bool {
	switch name {
	case "Boolean", "Float", "ID", "Int", "String":
		return true
	}
	return false
}

// builtinDirective reports whether name is one of GraphQL's five built-in directives, which SDL must not redeclare.
func builtinDirective(name string) bool {
	switch name {
	case "deprecated", "include", "oneOf", "skip", "specifiedBy":
		return true
	}
	return false
}

// printSchema writes the schema as GraphQL's type system language, in one form for one schema whatever order it was
// read in: the operation types in their order, then the non-builtin directives and the other non-builtin types by name;
// in a type, its values, fields and arguments by name; a description before what it describes. Introspection's own
// types and GraphQL's built-in scalars and directives are not written.
func printSchema(s *Schema) []byte {
	var b strings.Builder
	if len(s.Operations) > 0 {
		b.WriteString("schema {\n")
		for _, operation := range strings.Fields(operations) {
			if name, ok := s.Operations[operation]; ok {
				fmt.Fprintf(&b, "  %s: %s\n", operation, name)
			}
		}
		b.WriteString("}\n")
	}
	for _, d := range directivesByName(s.Directives) {
		if builtinDirective(d.Name) {
			continue
		}
		b.WriteString("\n")
		writeDirective(&b, d)
	}
	for _, name := range s.typeNames() {
		t := s.Types[name]
		if t.Kind == Scalar && builtinScalar(t.Name) {
			continue
		}
		b.WriteString("\n")
		writeDescription(&b, "", t.Description)
		switch t.Kind {
		case Object, Interface:
			keyword := "type"
			if t.Kind == Interface {
				keyword = "interface"
			}
			fmt.Fprintf(&b, "%s %s", keyword, t.Name)
			if len(t.Interfaces) > 0 {
				fmt.Fprintf(&b, " implements %s", strings.Join(sorted(t.Interfaces), " & "))
			}
			if len(t.Fields) == 0 {
				b.WriteString(" {}\n")
				break
			}
			b.WriteString(" {\n")
			for _, f := range fieldsByName(t.Fields) {
				writeDescription(&b, "  ", f.Description)
				fmt.Fprintf(&b, "  %s", f.Name)
				writeArguments(&b, f.Args, "    ")
				fmt.Fprintf(&b, ": %s", f.Type)
				writeDeprecated(&b, f.Deprecated, f.Reason)
				b.WriteByte('\n')
			}
			b.WriteString("}\n")
		case Union:
			fmt.Fprintf(&b, "union %s = %s\n", t.Name, strings.Join(sorted(t.Members), " | "))
		case Scalar:
			fmt.Fprintf(&b, "scalar %s\n", t.Name)
		case Enum:
			if len(t.Enum) == 0 {
				fmt.Fprintf(&b, "enum %s {}\n", t.Name)
				break
			}
			fmt.Fprintf(&b, "enum %s {\n", t.Name)
			for _, v := range t.Enum {
				writeDescription(&b, "  ", v.Description)
				fmt.Fprintf(&b, "  %s", v.Name)
				writeDeprecated(&b, v.Deprecated, v.Reason)
				b.WriteByte('\n')
			}
			b.WriteString("}\n")
		case Input:
			if len(t.Input) == 0 {
				fmt.Fprintf(&b, "input %s {}\n", t.Name)
				break
			}
			fmt.Fprintf(&b, "input %s {\n", t.Name)
			for _, f := range inputsByName(t.Input) {
				writeDescription(&b, "  ", f.Description)
				fmt.Fprintf(&b, "  %s: %s", f.Name, f.Type)
				if f.Default != nil {
					fmt.Fprintf(&b, " = %s", f.Default)
				}
				b.WriteByte('\n')
			}
			b.WriteString("}\n")
		default:
			fmt.Fprintf(&b, "# %s is a type of the kind %s, which is not written\n", t.Name, t.Kind)
		}
	}
	return []byte(b.String())
}

// writeDirective writes the definition of a directive.
func writeDirective(b *strings.Builder, d *Directive) {
	writeDescription(b, "", d.Description)
	fmt.Fprintf(b, "directive @%s", d.Name)
	writeArguments(b, d.Args, "  ")
	if d.Repeatable {
		b.WriteString(" repeatable")
	}
	fmt.Fprintf(b, " on %s\n", strings.Join(d.Locations, " | "))
}

// writeArguments writes an argument list, on the line when no argument has a description and one per line when one
// has; indent is what stands before an argument written on a line of its own.
func writeArguments(b *strings.Builder, args []*InputValue, indent string) {
	if len(args) == 0 {
		return
	}
	args = inputsByName(args)
	described := false
	for _, one := range args {
		described = described || one.Description != ""
	}
	if described {
		b.WriteString("(\n")
		for _, one := range args {
			writeDescription(b, indent+"  ", one.Description)
			b.WriteString(indent + "  " + argument(one) + "\n")
		}
		b.WriteString(indent + ")")
		return
	}
	parts := make([]string, len(args))
	for i, one := range args {
		parts[i] = argument(one)
	}
	b.WriteString("(" + strings.Join(parts, ", ") + ")")
}

// argument is an argument as it stands in a list: its name, its type and its default.
func argument(one *InputValue) string {
	s := one.Name + ": " + one.Type.String()
	if one.Default != nil {
		s += " = " + one.Default.String()
	}
	return s
}

// writeDeprecated writes the directive of a deprecated field or value, with its reason when the schema gives one
// that is not the specification's own.
func writeDeprecated(b *strings.Builder, deprecated bool, reason string) {
	if !deprecated {
		return
	}
	b.WriteString(" @deprecated")
	if reason != "" && reason != defaultReason {
		fmt.Fprintf(b, "(reason: %s)", quoted(reason))
	}
}

// writeDescription writes a description before what it describes, at an indentation: with three quotes when it holds
// a line break or a double quote and keeps its value so written, and with one otherwise.
func writeDescription(b *strings.Builder, indent, text string) {
	if text == "" {
		return
	}
	if blockWorthy(text) {
		b.WriteString(indent + "\"\"\"\n")
		for _, line := range strings.Split(text, "\n") {
			if line != "" {
				b.WriteString(indent + "  " + line)
			}
			b.WriteByte('\n')
		}
		b.WriteString(indent + "\"\"\"\n")
		return
	}
	b.WriteString(indent + quoted(text) + "\n")
}

// blockWorthy says whether a description is written with three quotes: when it has a line break or a double quote,
// and its value survives the reading of a block string. It does not survive when a space or a line break stands at
// either end, or when a carriage return or three quotes are in it: the reader of a block string strips the ends and
// joins lines with a line feed.
func blockWorthy(text string) bool {
	if !strings.ContainsAny(text, "\n\"") || strings.ContainsAny(text[:1]+text[len(text)-1:], " \t\n\r") {
		return false
	}
	return !strings.Contains(text, "\r") && !strings.Contains(text, `"""`) && !strings.HasSuffix(text, `\`)
}

// quoted is a string as GraphQL writes it with one quote, whatever its quoting was.
func quoted(text string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, c := range text {
		switch c {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if c < 0x20 || c == 0x7f {
				fmt.Fprintf(&b, `\u%04X`, c)
			} else {
				b.WriteRune(c)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

// fieldsByName lists the fields by name.
func fieldsByName(fields []*Field) []*Field {
	out := append([]*Field(nil), fields...)
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// inputsByName lists the arguments or the input fields by name.
func inputsByName(inputs []*InputValue) []*InputValue {
	out := append([]*InputValue(nil), inputs...)
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// directivesByName lists the directives by name.
func directivesByName(directives []*Directive) []*Directive {
	out := append([]*Directive(nil), directives...)
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
