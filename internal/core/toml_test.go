package core

import (
	"reflect"
	"testing"
)

type table = map[string]any

func list(values ...any) []any { return append([]any{}, values...) }

func TestTOMLReadsTheData(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want table
	}{
		{"empty", "", table{}},
		{"comments and space", "# one\n\n  \t# two\na = 1 # three\n", table{"a": int64(1)}},
		{"line ends of both kinds", "a = 1\r\nb = 2\n", table{"a": int64(1), "b": int64(2)}},
		{"no line end at the end", "a = 1", table{"a": int64(1)}},
		{"integers", "a = +1\nb = -0\nc = 1_000\nd = 0x1F\ne = 0o17\nf = 0b101\ng = 0xdead_beef\n",
			table{"a": int64(1), "b": int64(0), "c": int64(1000), "d": int64(31), "e": int64(15), "f": int64(5), "g": int64(0xdeadbeef)}},
		{"basic strings", `a = "x\ty\n\"\\ \u00e4 \U0001F600"` + "\n", table{"a": "x\ty\n\"\\ ä 😀"}},
		{"literal strings", `a = 'C:\dir\"x"'` + "\n", table{"a": `C:\dir\"x"`}},
		{"a multi-line basic string", "a = \"\"\"\nfirst\nsecond \\\n     third\\n\"\"\"\n", table{"a": "first\nsecond third\n"}},
		{"quotes inside a multi-line string", "a = \"\"\"one \" two \"\" \"\"\"\"\"\n", table{"a": `one " two "" ""`}},
		{"a multi-line literal string", "a = '''\n[roles]\nx = \\\n'''\n", table{"a": "[roles]\nx = \\\n"}},
		{"quotes at the end of a literal string", "a = '''it''s'''''\n", table{"a": "it''s''"}},
		{"keys of every kind", "a-b_1 = 1\n\"a b\" = 2\n'c.d' = 3\n\"\" = 4\n1 = 5\n",
			table{"a-b_1": int64(1), "a b": int64(2), "c.d": int64(3), "": int64(4), "1": int64(5)}},
		{"dotted keys", "a.b = 1\na . c = 2\n\"x\".'y'.z = 3\n",
			table{"a": table{"b": int64(1), "c": int64(2)}, "x": table{"y": table{"z": int64(3)}}}},
		{"lists", "a = [1, 2,\n  3, # the last\n]\nb = []\nc = [[\"x\"], [1, \"y\"]]\n",
			table{"a": list(int64(1), int64(2), int64(3)), "b": list(), "c": list(list("x"), list(int64(1), "y"))}},
		{"tables", "[a]\nx = 1\n[b.c]\ny = 2\n[b]\nz = 3\n",
			table{"a": table{"x": int64(1)}, "b": table{"c": table{"y": int64(2)}, "z": int64(3)}}},
		{"a table below a dotted table", "[a]\nb.c = 1\n[a.b.d]\ne = 2\n",
			table{"a": table{"b": table{"c": int64(1), "d": table{"e": int64(2)}}}}},
		{"inline tables", "a = {x = 1, y.z = \"s\"}\nb = {}\n",
			table{"a": table{"x": int64(1), "y": table{"z": "s"}}, "b": table{}}},
		{"lists of tables", "[[r]]\nx = 1\n[[r]]\nx = 2\n[r.sub]\ny = 3\n",
			table{"r": list(table{"x": int64(1)}, table{"x": int64(2), "sub": table{"y": int64(3)}})}},
		{"a list of inline tables", "r = [{x = 1}, {x = 2}]\n", table{"r": list(table{"x": int64(1)}, table{"x": int64(2)})}},
		{"a header with space and quotes", "[ a . \"b c\" ]\nx = 1\n", table{"a": table{"b c": table{"x": int64(1)}}}},
	}
	for _, c := range cases {
		got, err := parseTOML([]byte(c.src))
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n got %#v\nwant %#v", c.name, got, c.want)
		}
	}
}

func TestTOMLRefuses(t *testing.T) {
	cases := map[string]string{
		"not UTF-8":                             "a = \"\xff\"\n",
		"a key twice":                           "a = 1\na = 2\n",
		"a key twice, quoted":                   "a = 1\n\"a\" = 2\n",
		"a table twice":                         "[a]\n[a]\n",
		"a table over a value":                  "a = 1\n[a]\n",
		"a table over a dotted table":           "a.b = 1\n[a]\n",
		"a dotted key into a table of a header": "[a.b]\nx = 1\n[a]\nb.y = 2\n",
		"a dotted key into a table above":       "[a.b.c]\nz = 9\n[a]\nb.c.t = 1\n",
		"a dotted key over a value":             "a = 1\na.b = 2\n",
		"an inline table extended by a key":     "a = {x = 1}\na.y = 2\n",
		"an inline table extended by a header":  "a = {x = 1}\n[a.b]\n",
		"an inline table below, extended":       "a = {x.y = 1}\n[a.x.z]\n",
		"a list extended by a header":           "a = []\n[[a]]\n",
		"a list of tables as a table":           "[[a]]\n[a]\n",
		"a table as a list of tables":           "[a]\n[[a]]\n",
		"two expressions on a line":             "a = 1 b = 2\n",
		"text after a header":                   "[a] x = 1\n",
		"a key without a value":                 "a =\n",
		"a value without a key":                 "= 1\n",
		"a bare word":                           "a\n",
		"a header that is not closed":           "[a\n",
		"an empty header":                       "[]\n",
		"a key with a dot at the end":           "a. = 1\n",
		"a bare key of other characters":        "ä = 1\n",
		"a multi-line string as a key":          "\"\"\"a\"\"\" = 1\n",
		"a float":                               "a = 1.0\n",
		"an exponent":                           "a = 1e3\n",
		"infinity":                              "a = inf\n",
		"a boolean":                             "a = true\n",
		"a date":                                "a = 1979-05-27\n",
		"a time":                                "a = 07:32:00\n",
		"an integer with a leading zero":        "a = 01\n",
		"an integer with a sign and a prefix":   "a = +0x1\n",
		"an underscore at the end":              "a = 1_\n",
		"two underscores":                       "a = 1__0\n",
		"a prefix in upper case":                "a = 0X1\n",
		"an integer beyond 64 bits":             "a = 9223372036854775808\n",
		"a string that is not closed":           "a = \"x\n",
		"a line end in a basic string":          "a = \"x\ny\"\n",
		"a control character in a string":       "a = \"x\x01y\"\n",
		"a delete character in a string":        "a = 'x\x7fy'\n",
		"a control character in a comment":      "# x\x01\n",
		"a carriage return alone":               "a = 1\rb = 2\n",
		"a carriage return in a long string":    "a = '''x\ry'''\n",
		"an unknown escape":                     "a = \"\\q\"\n",
		"the escape of a later version: e":      "a = \"\\e\"\n",
		"the escape of a later version: x":      "a = \"\\x41\"\n",
		"a surrogate":                           "a = \"\\ud800\"\n",
		"a character beyond Unicode":            "a = \"\\U00110000\"\n",
		"a short escape":                        "a = \"\\u12\"\n",
		"a backslash before other space":        "a = \"\"\"x \\ y\"\"\"\n",
		"three quotes inside a long string":     "a = \"\"\"x\"\"\"y\"\"\"\n",
		"six quotes at the end":                 "a = '''x''''''\n",
		"a list that is not closed":             "a = [1, 2\n",
		"a list with two commas":                "a = [1,,2]\n",
		"a list without commas":                 "a = [1 2]\n",
		"an inline table over two lines":        "a = {x = 1,\ny = 2}\n",
		"an inline table with a last comma":     "a = {x = 1,}\n",
		"an inline table with a key twice":      "a = {x = 1, x = 2}\n",
		"an inline table that is not closed":    "a = {x = 1\n",
		"a null byte":                           "a = 1\x00\n",
	}
	for name, src := range cases {
		if got, err := parseTOML([]byte(src)); err == nil {
			t.Errorf("%s: read as %#v", name, got)
		}
	}
}
