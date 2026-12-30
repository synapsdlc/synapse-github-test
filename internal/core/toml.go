package core

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// parseTOML reads the part of TOML 1.0.0 that a rule file can use (P5):
// strings, integers, arrays, tables, inline tables and arrays of tables.
// A value of another type has no place in a rule file, so the parser
// refuses it like a file that does not parse. The result holds string,
// int64, []any and map[string]any.
func parseTOML(src []byte) (map[string]any, error) {
	if !utf8.Valid(src) {
		return nil, fmt.Errorf("not valid UTF-8")
	}
	p := &tomlParser{src: src, line: 1}
	p.root = p.newTable(tomlHeader)
	p.current = p.root
	if err := p.document(); err != nil {
		return nil, fmt.Errorf("line %d: %w", p.line, err)
	}
	return p.root.plain(), nil
}

// How a table came to be decides what may be added to it later.
type tomlOrigin int

const (
	tomlHeader   tomlOrigin = iota // [name]
	tomlImplicit                   // a table above a [name.sub]
	tomlDotted                     // made by a dotted key
	tomlInline                     // { ... }
	tomlElement                    // one table of [[name]]
)

type tomlTable struct {
	origin tomlOrigin
	keys   []string
	values map[string]any // string, int64, []any, *tomlTable, *tomlTables
}

// tomlTables is an array of tables written with [[name]].
type tomlTables struct {
	tables []*tomlTable
}

func (t *tomlTable) plain() map[string]any {
	out := make(map[string]any, len(t.values))
	for k, v := range t.values {
		out[k] = plainTOML(v)
	}
	return out
}

func plainTOML(v any) any {
	switch v := v.(type) {
	case *tomlTable:
		return v.plain()
	case *tomlTables:
		list := make([]any, 0, len(v.tables))
		for _, t := range v.tables {
			list = append(list, t.plain())
		}
		return list
	case []any:
		list := make([]any, 0, len(v))
		for _, e := range v {
			list = append(list, plainTOML(e))
		}
		return list
	}
	return v
}

// tomlDepth is how deep lists and inline tables may stand in each
// other and how many parts a dotted key may have. A rule file needs
// three; without a limit a file of brackets alone exhausts the stack.
const tomlDepth = 32

type tomlParser struct {
	src     []byte
	pos     int
	line    int
	depth   int
	root    *tomlTable
	current *tomlTable
}

func (p *tomlParser) newTable(origin tomlOrigin) *tomlTable {
	return &tomlTable{origin: origin, values: map[string]any{}}
}

func (p *tomlParser) eof() bool { return p.pos >= len(p.src) }

func (p *tomlParser) peek() byte {
	if p.eof() {
		return 0
	}
	return p.src[p.pos]
}

func (p *tomlParser) has(s string) bool {
	return strings.HasPrefix(string(p.src[p.pos:min(len(p.src), p.pos+len(s))]), s)
}

func (p *tomlParser) skipSpace() {
	for !p.eof() && (p.src[p.pos] == ' ' || p.src[p.pos] == '\t') {
		p.pos++
	}
}

// newline consumes one line end, LF or CRLF.
func (p *tomlParser) newline() bool {
	if p.has("\r\n") {
		p.pos += 2
	} else if p.peek() == '\n' && !p.eof() {
		p.pos++
	} else {
		return false
	}
	p.line++
	return true
}

func (p *tomlParser) comment() error {
	if p.peek() != '#' || p.eof() {
		return nil
	}
	for !p.eof() {
		c := p.src[p.pos]
		if c == '\n' || p.has("\r\n") {
			return nil
		}
		if c < 0x20 && c != '\t' || c == 0x7f {
			return fmt.Errorf("a control character in a comment")
		}
		p.pos++
	}
	return nil
}

// lineEnd consumes what may follow an expression: space, a comment and
// the end of the line or of the file.
func (p *tomlParser) lineEnd() error {
	p.skipSpace()
	if err := p.comment(); err != nil {
		return err
	}
	if p.eof() || p.newline() {
		return nil
	}
	return fmt.Errorf("unexpected %q", p.peek())
}

func (p *tomlParser) document() error {
	for {
		p.skipSpace()
		if p.eof() {
			return nil
		}
		switch {
		case p.peek() == '#' || p.peek() == '\n' || p.has("\r\n"):
		case p.has("[["):
			p.pos += 2
			if err := p.header(true); err != nil {
				return err
			}
		case p.peek() == '[':
			p.pos++
			if err := p.header(false); err != nil {
				return err
			}
		default:
			if err := p.keyValue(p.current); err != nil {
				return err
			}
		}
		if err := p.lineEnd(); err != nil {
			return err
		}
	}
}

// key reads a dotted key.
func (p *tomlParser) key() ([]string, error) {
	var parts []string
	for {
		p.skipSpace()
		var part string
		switch c := p.peek(); {
		case p.eof():
			return nil, fmt.Errorf("a key is missing")
		case c == '"':
			if p.has(`"""`) {
				return nil, fmt.Errorf("a key is no multi-line string")
			}
			s, err := p.basicString()
			if err != nil {
				return nil, err
			}
			part = s
		case c == '\'':
			if p.has(`'''`) {
				return nil, fmt.Errorf("a key is no multi-line string")
			}
			s, err := p.literalString()
			if err != nil {
				return nil, err
			}
			part = s
		default:
			start := p.pos
			for !p.eof() && isBareKey(p.src[p.pos]) {
				p.pos++
			}
			if p.pos == start {
				return nil, fmt.Errorf("unexpected %q in a key", c)
			}
			part = string(p.src[start:p.pos])
		}
		parts = append(parts, part)
		if len(parts) > tomlDepth {
			return nil, fmt.Errorf("a key of more than %d parts", tomlDepth)
		}
		p.skipSpace()
		if p.peek() != '.' || p.eof() {
			return parts, nil
		}
		p.pos++
	}
}

func isBareKey(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-'
}

// header reads the rest of [name] or [[name]] and makes that table the
// current one.
func (p *tomlParser) header(array bool) error {
	parts, err := p.key()
	if err != nil {
		return err
	}
	closing := "]"
	if array {
		closing = "]]"
	}
	if !p.has(closing) {
		return fmt.Errorf("a table header is not closed")
	}
	p.pos += len(closing)

	t := p.root
	for _, part := range parts[:len(parts)-1] {
		switch v := t.values[part].(type) {
		case nil:
			if _, taken := t.values[part]; taken {
				return fmt.Errorf("%q is no table", part)
			}
			sub := p.newTable(tomlImplicit)
			t.set(part, sub)
			t = sub
		case *tomlTable:
			if v.origin == tomlInline {
				return fmt.Errorf("the inline table %q cannot be extended", part)
			}
			t = v
		case *tomlTables:
			t = v.tables[len(v.tables)-1]
		default:
			return fmt.Errorf("%q is no table", part)
		}
	}
	last := parts[len(parts)-1]
	existing, taken := t.values[last]
	if array {
		switch v := existing.(type) {
		case *tomlTables:
			p.current = p.newTable(tomlElement)
			v.tables = append(v.tables, p.current)
		default:
			if taken {
				return fmt.Errorf("%q is defined already", last)
			}
			p.current = p.newTable(tomlElement)
			t.set(last, &tomlTables{tables: []*tomlTable{p.current}})
		}
		return nil
	}
	if !taken {
		p.current = p.newTable(tomlHeader)
		t.set(last, p.current)
		return nil
	}
	if v, ok := existing.(*tomlTable); ok && v.origin == tomlImplicit {
		v.origin = tomlHeader
		p.current = v
		return nil
	}
	return fmt.Errorf("%q is defined already", last)
}

func (t *tomlTable) set(key string, v any) {
	t.keys = append(t.keys, key)
	t.values[key] = v
}

// keyValue reads key = value into the table.
func (p *tomlParser) keyValue(t *tomlTable) error {
	parts, err := p.key()
	if err != nil {
		return err
	}
	if p.peek() != '=' || p.eof() {
		return fmt.Errorf("a key without =")
	}
	p.pos++
	p.skipSpace()
	for _, part := range parts[:len(parts)-1] {
		existing, taken := t.values[part]
		if !taken {
			sub := p.newTable(tomlDotted)
			t.set(part, sub)
			t = sub
			continue
		}
		sub, ok := existing.(*tomlTable)
		if !ok || sub.origin != tomlDotted {
			return fmt.Errorf("%q cannot be extended by a dotted key", part)
		}
		t = sub
	}
	last := parts[len(parts)-1]
	if _, taken := t.values[last]; taken {
		return fmt.Errorf("%q is defined already", last)
	}
	v, err := p.value()
	if err != nil {
		return err
	}
	t.set(last, v)
	return nil
}

func (p *tomlParser) value() (any, error) {
	switch c := p.peek(); {
	case p.eof():
		return nil, fmt.Errorf("a value is missing")
	case p.has(`"""`):
		return p.multiLine('"')
	case c == '"':
		return p.basicString()
	case p.has(`'''`):
		return p.multiLine('\'')
	case c == '\'':
		return p.literalString()
	case c == '[' || c == '{':
		if p.depth == tomlDepth {
			return nil, fmt.Errorf("lists and tables more than %d deep", tomlDepth)
		}
		p.depth++
		defer func() { p.depth-- }()
		if c == '[' {
			return p.array()
		}
		return p.inlineTable()
	case c == '+' || c == '-' || c >= '0' && c <= '9':
		return p.integer()
	}
	return nil, fmt.Errorf("a value that is no string, integer, list or table")
}

// integer reads an integer and refuses whatever starts like one and
// is a float or a date.
func (p *tomlParser) integer() (any, error) {
	start := p.pos
	for !p.eof() && !strings.ContainsRune(" \t\r\n,]}#", rune(p.src[p.pos])) {
		p.pos++
	}
	text := string(p.src[start:p.pos])
	digits, base := text, 10
	sign := ""
	switch {
	case strings.HasPrefix(text, "0x"):
		digits, base = text[2:], 16
	case strings.HasPrefix(text, "0o"):
		digits, base = text[2:], 8
	case strings.HasPrefix(text, "0b"):
		digits, base = text[2:], 2
	case strings.HasPrefix(text, "+") || strings.HasPrefix(text, "-"):
		sign, digits = text[:1], text[1:]
	}
	if digits == "" || strings.HasPrefix(digits, "_") || strings.HasSuffix(digits, "_") || strings.Contains(digits, "__") {
		return nil, fmt.Errorf("%q is no integer", text)
	}
	plain := strings.ReplaceAll(digits, "_", "")
	for _, c := range []byte(plain) {
		ok := c >= '0' && c <= '9'
		switch base {
		case 16:
			ok = ok || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
		case 8:
			ok = c >= '0' && c <= '7'
		case 2:
			ok = c == '0' || c == '1'
		}
		if !ok {
			return nil, fmt.Errorf("%q is no integer", text)
		}
	}
	if base == 10 && len(plain) > 1 && plain[0] == '0' {
		return nil, fmt.Errorf("%q is no integer", text)
	}
	n, err := strconv.ParseInt(sign+plain, base, 64)
	if err != nil {
		return nil, fmt.Errorf("%q is no integer of 64 bits", text)
	}
	return n, nil
}

func tomlControl(c byte) bool { return c < 0x20 && c != '\t' || c == 0x7f }

// basicString reads "..." on one line.
func (p *tomlParser) basicString() (string, error) {
	p.pos++
	var out strings.Builder
	for {
		if p.eof() {
			return "", fmt.Errorf("a string is not closed")
		}
		c := p.src[p.pos]
		switch {
		case c == '"':
			p.pos++
			return out.String(), nil
		case c == '\\':
			p.pos++
			if err := p.escape(&out); err != nil {
				return "", err
			}
		case tomlControl(c):
			return "", fmt.Errorf("a control character in a string")
		default:
			out.WriteByte(c)
			p.pos++
		}
	}
}

func (p *tomlParser) escape(out *strings.Builder) error {
	if p.eof() {
		return fmt.Errorf("a string is not closed")
	}
	c := p.src[p.pos]
	p.pos++
	switch c {
	case 'b':
		out.WriteByte('\b')
	case 't':
		out.WriteByte('\t')
	case 'n':
		out.WriteByte('\n')
	case 'f':
		out.WriteByte('\f')
	case 'r':
		out.WriteByte('\r')
	case '"':
		out.WriteByte('"')
	case '\\':
		out.WriteByte('\\')
	case 'u', 'U':
		n := 4
		if c == 'U' {
			n = 8
		}
		if p.pos+n > len(p.src) {
			return fmt.Errorf("a short \\%c escape", c)
		}
		text := string(p.src[p.pos : p.pos+n])
		for _, h := range []byte(text) {
			if (h < '0' || h > '9') && (h < 'a' || h > 'f') && (h < 'A' || h > 'F') {
				return fmt.Errorf("%q is no escape", "\\"+string(c)+text)
			}
		}
		code, _ := strconv.ParseUint(text, 16, 32)
		if code > 0x10ffff || code >= 0xd800 && code <= 0xdfff {
			return fmt.Errorf("%q is no character", "\\"+string(c)+text)
		}
		out.WriteRune(rune(code))
		p.pos += n
	default:
		return fmt.Errorf("%q is no escape", "\\"+string(c))
	}
	return nil
}

// literalString reads '...' on one line.
func (p *tomlParser) literalString() (string, error) {
	p.pos++
	start := p.pos
	for {
		if p.eof() {
			return "", fmt.Errorf("a string is not closed")
		}
		c := p.src[p.pos]
		if c == '\'' {
			p.pos++
			return string(p.src[start : p.pos-1]), nil
		}
		if tomlControl(c) {
			return "", fmt.Errorf("a control character in a string")
		}
		p.pos++
	}
}

// multiLine reads a string between three double or three single quotes.
func (p *tomlParser) multiLine(quote byte) (any, error) {
	p.pos += 3
	if !p.newline() && p.peek() == '\r' && !p.eof() {
		return nil, fmt.Errorf("a carriage return without a line feed")
	}
	var out strings.Builder
	for {
		if p.eof() {
			return nil, fmt.Errorf("a string is not closed")
		}
		c := p.src[p.pos]
		switch {
		case c == quote:
			n := 0
			for !p.eof() && p.src[p.pos] == quote {
				n++
				p.pos++
			}
			if n < 3 {
				out.WriteString(strings.Repeat(string(quote), n))
				continue
			}
			// Up to two quotes may stand before the three that close.
			if n > 5 {
				return nil, fmt.Errorf("too many quotes at the end of a string")
			}
			out.WriteString(strings.Repeat(string(quote), n-3))
			return out.String(), nil
		case c == '\n':
			out.WriteByte('\n')
			p.pos++
			p.line++
		case p.has("\r\n"):
			// A line ending is a line feed however the file writes
			// it, so that every reader gets the same string.
			out.WriteByte('\n')
			p.pos += 2
			p.line++
		case c == '\\' && quote == '"':
			p.pos++
			if ok, err := p.lineBackslash(); err != nil {
				return nil, err
			} else if ok {
				continue
			}
			if err := p.escape(&out); err != nil {
				return nil, err
			}
		case tomlControl(c):
			return nil, fmt.Errorf("a control character in a string")
		default:
			out.WriteByte(c)
			p.pos++
		}
	}
}

// lineBackslash handles a backslash at the end of a line in a
// multi-line string: it removes the line end and all space up to the
// next character.
func (p *tomlParser) lineBackslash() (bool, error) {
	save, line := p.pos, p.line
	p.skipSpace()
	if !p.newline() {
		p.pos, p.line = save, line
		return false, nil
	}
	for {
		p.skipSpace()
		if !p.newline() {
			return true, nil
		}
	}
}

// between skips space, line ends and comments inside an array.
func (p *tomlParser) between() error {
	for {
		p.skipSpace()
		if p.newline() {
			continue
		}
		if p.peek() == '#' && !p.eof() {
			if err := p.comment(); err != nil {
				return err
			}
			continue
		}
		return nil
	}
}

func (p *tomlParser) array() (any, error) {
	p.pos++
	list := []any{}
	for {
		if err := p.between(); err != nil {
			return nil, err
		}
		if p.peek() == ']' && !p.eof() {
			p.pos++
			return list, nil
		}
		v, err := p.value()
		if err != nil {
			return nil, err
		}
		list = append(list, v)
		if err := p.between(); err != nil {
			return nil, err
		}
		switch {
		case p.eof():
			return nil, fmt.Errorf("a list is not closed")
		case p.peek() == ',':
			p.pos++
		case p.peek() == ']':
			p.pos++
			return list, nil
		default:
			return nil, fmt.Errorf("unexpected %q in a list", p.peek())
		}
	}
}

func (p *tomlParser) inlineTable() (any, error) {
	p.pos++
	t := p.newTable(tomlDotted)
	p.skipSpace()
	if p.peek() == '}' && !p.eof() {
		p.pos++
		t.seal()
		return t, nil
	}
	for {
		p.skipSpace()
		if err := p.keyValue(t); err != nil {
			return nil, err
		}
		p.skipSpace()
		switch {
		case p.eof():
			return nil, fmt.Errorf("an inline table is not closed")
		case p.peek() == ',':
			p.pos++
		case p.peek() == '}':
			p.pos++
			t.seal()
			return t, nil
		default:
			return nil, fmt.Errorf("unexpected %q in an inline table", p.peek())
		}
	}
}

// seal makes an inline table and the tables its dotted keys made
// closed to later keys.
func (t *tomlTable) seal() {
	t.origin = tomlInline
	for _, v := range t.values {
		if sub, ok := v.(*tomlTable); ok {
			sub.seal()
		}
	}
}
