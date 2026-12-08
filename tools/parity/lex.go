package main

import (
	"strings"
	"unicode/utf8"
)

// The kinds of a token.
type tokenKind uint8

const (
	tkEnd tokenKind = iota
	tkName
	tkInt
	tkFloat
	tkString
	tkPunct
)

// A token is one the lexer reads, with where it stands. A string's text is its value, and block says whether it was
// written with three quotes.
type token struct {
	kind         tokenKind
	text         string
	block        bool
	line, column int
}

// punctuations are the one-character punctuators; "..." is the third token that is not a name, a number or a string.
const (
	punctuations = "!$&():=@[]{|}"
	bom          = "\xEF\xBB\xBF" // the Unicode byte order mark, written by an escape so that it is seen
)

// A lexer reads GraphQL's type system language as text: enough of the language to read a schema as gqlgen is
// configured with and as the printer writes one. It reads a document already in memory.
type lexer struct {
	source string
	rest   string
	line   int
	column int // of the first character of rest, from 1
}

// newLexer is a lexer at the start of the text.
func newLexer(source, text string) *lexer {
	return &lexer{source: source, rest: text, line: 1, column: 1}
}

// next reads the next token, skipping white space, commas and comments.
func (l *lexer) next() (token, error) {
	for l.rest != "" {
		c := l.rest[0]
		switch {
		case c == ' ' || c == '\t' || c == ',':
			l.advance(1)
		case c == '\n' || c == '\r':
			l.advance(1)
			if c == '\r' && strings.HasPrefix(l.rest, "\n") {
				l.advance(1)
			}
			l.line++
			l.column = 1
		case strings.HasPrefix(l.rest, bom):
			l.advance(len(bom))
		case c == '#':
			for l.rest != "" && l.rest[0] != '\n' && l.rest[0] != '\r' {
				l.advance(1)
			}
		default:
			return l.read()
		}
	}
	return token{kind: tkEnd, line: l.line, column: l.column}, nil
}

// advance moves past n bytes of the current line.
func (l *lexer) advance(n int) {
	l.rest = l.rest[n:]
	l.column += n
}

// read reads one token at the start of rest.
func (l *lexer) read() (token, error) {
	tok := token{line: l.line, column: l.column}
	c := l.rest[0]
	switch {
	case c == '"':
		return l.readString(tok)
	case strings.HasPrefix(l.rest, "..."):
		l.advance(3)
		tok.kind, tok.text = tkPunct, "..."
		return tok, nil
	case isNameStart(c):
		i := 1
		for i < len(l.rest) && isNameContinue(l.rest[i]) {
			i++
		}
		tok.kind, tok.text = tkName, l.rest[:i]
		l.advance(i)
		return tok, nil
	case c == '-' || (c >= '0' && c <= '9'):
		return l.readNumber(tok)
	case strings.IndexByte(punctuations, c) >= 0:
		tok.kind, tok.text = tkPunct, l.rest[:1]
		l.advance(1)
		return tok, nil
	}
	return tok, errorf(l.source, l.line, l.column, "a character begins no token: %q", head(l.rest, 12))
}

// head is the first n characters of a text.
func head(text string, n int) string {
	var out strings.Builder
	for _, c := range text {
		if n == 0 {
			break
		}
		out.WriteRune(c)
		n--
	}
	return out.String()
}

// isNameStart says whether a character begins a name.
func isNameStart(c byte) bool {
	return c == '_' || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')
}

// isNameContinue says whether a character continues a name.
func isNameContinue(c byte) bool {
	return isNameStart(c) || (c >= '0' && c <= '9')
}

// readNumber reads an int or a float: an optional sign, digits, then a fraction or an exponent, or both.
func (l *lexer) readNumber(tok token) (token, error) {
	i := 0
	if l.rest[0] == '-' {
		i = 1
	}
	digits := func() bool {
		start := i
		for i < len(l.rest) && l.rest[i] >= '0' && l.rest[i] <= '9' {
			i++
		}
		return i > start
	}
	if !digits() {
		return tok, errorf(l.source, l.line, l.column, "a number begins with %q", head(l.rest, 8))
	}
	float := false
	if i < len(l.rest) && l.rest[i] == '.' {
		float = true
		i++
		if !digits() {
			return tok, errorf(l.source, l.line, l.column, "a number has a point and no digits after it")
		}
	}
	if i < len(l.rest) && (l.rest[i] == 'e' || l.rest[i] == 'E') {
		float = true
		i++
		if i < len(l.rest) && (l.rest[i] == '+' || l.rest[i] == '-') {
			i++
		}
		if !digits() {
			return tok, errorf(l.source, l.line, l.column, "a number has an exponent and no digits in it")
		}
	}
	tok.text = l.rest[:i]
	if float {
		tok.kind = tkFloat
	} else {
		tok.kind = tkInt
	}
	l.advance(i)
	return tok, nil
}

// escapes are the characters a backslash makes of the one after it.
var escapes = map[byte]rune{'"': '"', '\\': '\\', '/': '/', 'b': '\b', 'f': '\f', 'n': '\n', 'r': '\r', 't': '\t'}

// readString reads a string: with three quotes a block string, whose value is the text between them with its common
// indentation removed; with one, a string whose escapes are resolved. A line break is allowed in the first and not in
// the second.
func (l *lexer) readString(tok token) (token, error) {
	if strings.HasPrefix(l.rest, `"""`) {
		l.advance(3)
		var value strings.Builder
		for {
			if l.rest == "" {
				return tok, errorf(l.source, tok.line, tok.column, "a block string is not closed")
			}
			switch {
			case strings.HasPrefix(l.rest, `\"""`):
				value.WriteString(`"""`)
				l.advance(4)
			case strings.HasPrefix(l.rest, `"""`):
				l.advance(3)
				tok.kind, tok.block, tok.text = tkString, true, blockStringValue(value.String())
				return tok, nil
			case l.rest[0] == '\n' || l.rest[0] == '\r':
				c := l.rest[0]
				l.advance(1)
				value.WriteByte('\n')
				if c == '\r' && strings.HasPrefix(l.rest, "\n") {
					l.advance(1)
				}
				l.line++
				l.column = 1
			default:
				_, size := utf8.DecodeRuneInString(l.rest)
				value.WriteString(l.rest[:size])
				l.advance(size)
			}
		}
	}
	l.advance(1)
	var value strings.Builder
	for {
		if l.rest == "" {
			return tok, errorf(l.source, tok.line, tok.column, "a string is not closed")
		}
		c := l.rest[0]
		switch {
		case c == '"':
			l.advance(1)
			tok.kind, tok.text = tkString, value.String()
			return tok, nil
		case c == '\n' || c == '\r':
			return tok, errorf(l.source, l.line, l.column, "a string of one quote holds a line break")
		case c != '\\':
			_, size := utf8.DecodeRuneInString(l.rest)
			value.WriteString(l.rest[:size])
			l.advance(size)
		case len(l.rest) == 1:
			return tok, errorf(l.source, l.line, l.column, "a string ends in a backslash")
		case l.rest[1] == 'u':
			if len(l.rest) < 6 || !hex4(l.rest[2:6]) {
				return tok, errorf(l.source, l.line, l.column+1, "a unicode escape is not four hexadecimal digits")
			}
			r := rune(hexValue(l.rest[2:6]))
			l.advance(6)
			// A high surrogate is followed by a low one, and the two are one character.
			if r >= 0xD800 && r <= 0xDBFF && strings.HasPrefix(l.rest, `\u`) && len(l.rest) >= 6 && hex4(l.rest[2:6]) {
				if low := rune(hexValue(l.rest[2:6])); low >= 0xDC00 && low <= 0xDFFF {
					r = 0x10000 + (r-0xD800)<<10 + (low - 0xDC00)
					l.advance(6)
				}
			}
			value.WriteRune(r)
		default:
			resolved, ok := escapes[l.rest[1]]
			if !ok {
				return tok, errorf(l.source, l.line, l.column+1, "a backslash precedes %q, which it does not escape", string(l.rest[1]))
			}
			value.WriteRune(resolved)
			l.advance(2)
		}
	}
}

// hex4 says whether the four characters are hexadecimal digits.
func hex4(text string) bool {
	for i := 0; i < len(text); i++ {
		c := text[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}

// hexValue is the value of four hexadecimal digits.
func hexValue(text string) int {
	value := 0
	for i := 0; i < len(text); i++ {
		value <<= 4
		switch c := text[i]; {
		case c >= '0' && c <= '9':
			value += int(c - '0')
		case c >= 'a' && c <= 'f':
			value += int(c-'a') + 10
		default:
			value += int(c-'A') + 10
		}
	}
	return value
}

// blockStringValue is the value of a block string's raw text, as the specification reads it: the indentation common to
// its lines after the first is removed from them, and so are the blank lines at its two ends.
func blockStringValue(raw string) string {
	lines := strings.Split(strings.ReplaceAll(strings.ReplaceAll(raw, "\r\n", "\n"), "\r", "\n"), "\n")
	common := -1
	for _, line := range lines[min(1, len(lines)):] {
		indent := leadingBlanks(line)
		if indent < len(line) && (common < 0 || indent < common) {
			common = indent
		}
	}
	if common > 0 {
		for i := 1; i < len(lines); i++ {
			if leadingBlanks(lines[i]) >= common {
				lines[i] = lines[i][common:]
			} else {
				lines[i] = strings.TrimLeft(lines[i], " \t")
			}
		}
	}
	for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n")
}

// leadingBlanks is the number of characters of a string that are spaces or tabs.
func leadingBlanks(text string) int {
	i := 0
	for i < len(text) && (text[i] == ' ' || text[i] == '\t') {
		i++
	}
	return i
}
