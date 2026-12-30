package core

import (
	"encoding/base64"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

// What the two reviews of increment 2 found in the parts of the core.

// within fails the test when f does not return in time.
func within(t *testing.T, limit time.Duration, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(limit):
		t.Fatalf("%s did not end within %v", what, limit)
	}
}

func TestTOMLRefusesDeepNesting(t *testing.T) {
	for name, src := range map[string]string{
		"lists":         "x = " + strings.Repeat("[", 8<<20) + "\n",
		"inline tables": "x = " + strings.Repeat("{a = ", 4<<20) + "\n",
		"a dotted key":  "a" + strings.Repeat(".a", 4<<20) + " = 1\n",
		"a header":      "[a" + strings.Repeat(".a", 4<<20) + "]\n",
	} {
		if _, err := parseTOML([]byte(src)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	// What a rule file needs stays readable.
	if _, err := parseTOML([]byte("x = [[[[1]]]]\ny = {a = {b = {c = 1}}}\n[a.b.c.d]\ne.f.g = 1\n")); err != nil {
		t.Errorf("a few levels: %v", err)
	}
}

func TestTOMLErrorsHoldNoControlBytes(t *testing.T) {
	for _, src := range []string{
		"x = \"\\U\x1b[1A\x1b[2K\"\n",
		"x = \"\\u\x1b[1A\"\n",
		"x = \"\\\x1b\"\n",
		"x = \"\\\n\"\n",
		"x = [1 \x1b]\n",
		"x = {a = 1 \x1b}\n",
	} {
		_, err := parseTOML([]byte(src))
		if err == nil {
			t.Errorf("%q: no error", src)
			continue
		}
		for _, c := range []byte(err.Error()) {
			if c < 0x20 || c == 0x7f {
				t.Errorf("%q: the error holds the byte %#x: %q", src, c, err.Error())
				break
			}
		}
	}
}

// A line ending inside a multi-line string is a line feed for every
// reader, however the file writes it.
func TestTOMLLineEndingsInAString(t *testing.T) {
	for _, src := range []string{
		"x = \"\"\"a\r\nb\"\"\"\r\n",
		"x = '''a\r\nb'''\r\n",
	} {
		got, err := parseTOML([]byte(src))
		if err != nil {
			t.Errorf("%q: %v", src, err)
			continue
		}
		if want := map[string]any{"x": "a\nb"}; !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %q", src, got)
		}
	}
}

func TestPatternsMatchInBoundedTime(t *testing.T) {
	p, err := ParsePattern(strings.Repeat("**/", 24) + "x")
	if err != nil {
		t.Fatal(err)
	}
	path := strings.Repeat("a/", 60) + "y"
	within(t, 5*time.Second, "the match", func() {
		if p.Match(path) {
			t.Error("the pattern matches a path that ends in y")
		}
		if !p.Match(strings.Repeat("a/", 60) + "x") {
			t.Error("the pattern does not match a path that ends in x")
		}
	})
}

func skKey(kind, application string) string {
	fields := []string{kind, strings.Repeat("k", 32), application}
	if kind == KeyECDSASK {
		fields = []string{kind, "nistp256", "\x04" + strings.Repeat("k", 64), application}
	}
	return kind + " " + base64.StdEncoding.EncodeToString(pack(fields...))
}

// OpenSSH reads the application of an sk key as a C string.
func TestSignersRefuseAnApplicationWithANul(t *testing.T) {
	for _, kind := range []string{KeyEd25519SK, KeyECDSASK} {
		if _, err := ParseSigners([]byte("a@example.org " + skKey(kind, "ssh:") + "\n")); err != nil {
			t.Errorf("%s with the application ssh: %v", kind, err)
		}
		for _, application := range []string{"ssh:\x00other", "\x00"} {
			_, err := ParseSigners([]byte("a@example.org " + skKey(kind, application) + "\n"))
			refusedBy(t, kind+" "+application, err, "P7")
		}
	}
}

// One key is one key under either type and with any application (P7).
func TestSignersRefuseOneKeyUnderTwoTypes(t *testing.T) {
	plain := "ssh-ed25519 " + base64.StdEncoding.EncodeToString(pack(KeyEd25519, strings.Repeat("k", 32)))
	point := "\x04" + strings.Repeat("k", 64)
	ecdsa := KeyECDSA + " " + base64.StdEncoding.EncodeToString(pack(KeyECDSA, "nistp256", point))
	for name, lines := range map[string][]string{
		"ed25519 plain and sk":   {plain, skKey(KeyEd25519SK, "ssh:")},
		"ed25519 sk twice":       {skKey(KeyEd25519SK, "ssh:"), skKey(KeyEd25519SK, "ssh:other")},
		"ecdsa plain and sk":     {ecdsa, skKey(KeyECDSASK, "ssh:")},
		"ecdsa sk twice":         {skKey(KeyECDSASK, "ssh:"), skKey(KeyECDSASK, "ssh:other")},
		"ed25519 sk, then plain": {skKey(KeyEd25519SK, "ssh:"), plain},
	} {
		_, err := ParseSigners([]byte("a@example.org " + lines[0] + "\nb@example.org " + lines[1] + "\n"))
		refusedBy(t, name, err, "P7")
	}
	// An Ed25519 key and a point of P-256 are never one key.
	if _, err := ParseSigners([]byte("a@example.org " + plain + "\nb@example.org " + ecdsa + "\n")); err != nil {
		t.Errorf("two keys of two curves: %v", err)
	}
}

// Git reads the first tree and the parents that follow it.
func TestCommitsAreReadAsGitReadsThem(t *testing.T) {
	id := strings.Repeat("1", 40)
	a, b, c := strings.Repeat("a", 40), strings.Repeat("b", 40), strings.Repeat("c", 40)
	who := "author A <a@example.org> 1 +0000\ncommitter A <a@example.org> 1 +0000\n"
	for name, tc := range map[string]struct {
		raw     string
		tree    string
		parents []string
		odd     bool
	}{
		"plain":                       {"tree " + a + "\nparent " + b + "\n" + who + "\nm\n", a, []string{b}, false},
		"a second tree":               {"tree " + a + "\n" + who + "tree " + c + "\n\nm\n", a, nil, true},
		"a second tree at once":       {"tree " + a + "\ntree " + c + "\n" + who + "\nm\n", a, nil, true},
		"a late parent":               {"tree " + a + "\nparent " + b + "\n" + who + "parent " + c + "\n\nm\n", a, []string{b}, true},
		"only late parents":           {"tree " + a + "\n" + who + "parent " + b + "\nparent " + c + "\n\nm\n", a, nil, true},
		"in a continued header":       {"tree " + a + "\n" + who + "gpgsig x\n parent " + c + "\n\nm\n", a, nil, false},
		"in the message":              {"tree " + a + "\n" + who + "\nparent " + c + "\n", a, nil, false},
		"a line that goes on between": {"tree " + a + "\n goes on\nparent " + b + "\n" + who + "\nm\n", a, nil, true},
		"another header between":      {"tree " + a + "\nencoding x\nparent " + b + "\n" + who + "\nm\n", a, nil, true},
	} {
		got, err := ParseCommit(id, []byte(tc.raw))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if got.Tree != tc.tree || !reflect.DeepEqual(got.Parents, tc.parents) || (got.Odd != "") != tc.odd {
			t.Errorf("%s: tree %s, parents %v, odd %q", name, got.Tree, got.Parents, got.Odd)
		}
	}
	if _, err := ParseCommit(id, []byte("parent "+b+"\ntree "+a+"\n\nm\n")); err == nil {
		t.Error("a commit that does not start with its tree is read")
	}
	var refusal *Refusal
	if _, err := ParseCommit(id, []byte("x")); errors.As(err, &refusal) {
		t.Error("a commit that cannot be read is refused like a configuration")
	}
}
