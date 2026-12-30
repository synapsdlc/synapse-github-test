package core

import (
	"encoding/base64"
	"encoding/binary"
	"errors"
	"strconv"
	"strings"
	"testing"
)

func pack(fields ...string) []byte {
	var out []byte
	for _, f := range fields {
		out = binary.BigEndian.AppendUint32(out, uint32(len(f))) //nolint:gosec // G115: a field of a test.
		out = append(out, f...)
	}
	return out
}

// testKey returns a key of the type ssh-ed25519 as the signers hold
// it; n tells the keys apart.
func testKey(n byte) string {
	return "ssh-ed25519 " + base64.StdEncoding.EncodeToString(pack("ssh-ed25519", strings.Repeat(string(rune(n)), 32)))
}

func refusedBy(t *testing.T, name string, err error, rule string) {
	t.Helper()
	var refusal *Refusal
	if !errors.As(err, &refusal) {
		t.Errorf("%s: not refused (%v)", name, err)
	} else if refusal.Rule != rule {
		t.Errorf("%s: refused by %s, expected %s: %s", name, refusal.Rule, rule, refusal.Text)
	}
}

func TestPatterns(t *testing.T) {
	cases := []struct {
		pattern, path string
		want          bool
	}{
		{"*.md", "README.md", true},
		{"*.md", "docs/a.md", false},
		{"**/*.md", "README.md", true},
		{"**/*.md", "docs/deep/a.md", true},
		{"docs/**", "docs/a.md", true},
		{"docs/**", "docs/deep/a.md", true},
		{"docs/**", "docs", true},
		{"docs/**", "docs2/a.md", false},
		{"docs/**", "a/docs/x", false},
		{"**", "anything/at/all", true},
		{"a/**/b", "a/b", true},
		{"a/**/b", "a/x/y/b", true},
		{"a/**/b", "a/x/y/c", false},
		{"a/*/b", "a/x/b", true},
		{"a/*/b", "a/b", false},
		{"a/*/b", "a/x/y/b", false},
		{"*", "file", true},
		{"*", "dir/file", false},
		{"a*b*c", "abc", true},
		{"a*b*c", "aXbYc", true},
		{"a*b*c", "aXbY", false},
		{"a*a", "a", false},
		{"a*a", "aa", true},
		{"*.tar.gz", "x.tar.gz", true},
		{"docs", "docs", true},
		{"docs", "Docs", false},
		{"docs", "docs/a.md", false},
		{"ä/*", "ä/ö", true},
	}
	for _, c := range cases {
		p, err := ParsePattern(c.pattern)
		if err != nil {
			t.Errorf("%q: %v", c.pattern, err)
			continue
		}
		if got := p.Match(c.path); got != c.want {
			t.Errorf("%q matches %q: %v, expected %v", c.pattern, c.path, got, c.want)
		}
	}
}

func TestPatternsRefused(t *testing.T) {
	for _, pattern := range []string{"", "/docs", "docs/", "a//b", "a**", "**a", "a/**b/c", "***", "a?", "[a]", "a]", "!a", `a\b`, "a\tb", "a\nb"} {
		_, err := ParsePattern(pattern)
		refusedBy(t, pattern, err, "P9")
	}
}

const (
	alice = "alice@example.org"
	bob   = "bob@example.org"
)

func TestSigners(t *testing.T) {
	src := "# the people\n\n" +
		alice + " " + testKey(1) + "\n" +
		alice + ` namespaces="git,synapse-approval" ` + testKey(2) + "\n" +
		bob + ` namespaces="git" ` + testKey(3) + "\n"
	signers, err := ParseSigners([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(signers) != 3 {
		t.Fatalf("%d lines read, expected 3", len(signers))
	}
	for i, want := range []bool{true, true, false} {
		if got := signers[i].SignsApprovals(); got != want {
			t.Errorf("line %d signs approvals: %v, expected %v", i+1, got, want)
		}
	}
	if signers, err := ParseSigners(nil); err != nil || len(signers) != 0 {
		t.Errorf("empty signers: %v, %v", signers, err)
	}
}

func TestSignersRefused(t *testing.T) {
	key := testKey(1)
	blob, _ := base64.StdEncoding.DecodeString(strings.Fields(key)[1])
	cases := map[string]string{
		"a carriage return":             alice + " " + key + "\r\n",
		"no line feed at the end":       alice + " " + key,
		"a comment after the key":       alice + " " + key + " alice's key\n",
		"two spaces":                    alice + "  " + key + "\n",
		"a tab":                         alice + "\t" + key + "\n",
		"a space in front":              " " + alice + " " + key + "\n",
		"a space at the end":            alice + " " + key + " \n",
		"a list of principals":          alice + "," + bob + " " + key + "\n",
		"a pattern":                     "*@example.org " + key + "\n",
		"a negated pattern":             "!" + alice + " " + key + "\n",
		"a quoted principal":            `"` + alice + `" ` + key + "\n",
		"a principal of other bytes":    "älice@example.org " + key + "\n",
		"a certificate authority":       alice + " cert-authority " + key + "\n",
		"a date of validity":            alice + ` valid-before="20300101" ` + key + "\n",
		"two options":                   alice + ` namespaces="git",cert-authority ` + key + "\n",
		"namespaces without quotes":     alice + " namespaces=git " + key + "\n",
		"an empty namespace":            alice + ` namespaces="" ` + key + "\n",
		"a namespace that is a pattern": alice + ` namespaces="synapse-*" ` + key + "\n",
		"an empty name in the list":     alice + ` namespaces="git,,synapse-approval" ` + key + "\n",
		"a key of another type":         alice + " ssh-rsa " + base64.StdEncoding.EncodeToString(pack("ssh-rsa", "\x01\x00\x01", "\x00\xff")) + "\n",
		"a type that the key is not":    alice + " ecdsa-sha2-nistp256 " + strings.Fields(key)[1] + "\n",
		"base64 without padding":        alice + " ssh-ed25519 " + strings.TrimRight(base64.StdEncoding.EncodeToString(append(blob, 0)), "=") + "\n",
		"bytes after the key":           alice + " ssh-ed25519 " + base64.StdEncoding.EncodeToString(append(blob, 0)) + "\n",
		"a short key":                   alice + " ssh-ed25519 " + base64.StdEncoding.EncodeToString(pack("ssh-ed25519", "short")) + "\n",
		"no key":                        alice + "\n",
		"one key on two lines":          alice + " " + key + "\n" + bob + " " + key + "\n",
		"one key twice for one person":  alice + " " + key + "\n" + alice + " " + key + "\n",
	}
	for name, src := range cases {
		_, err := ParseSigners([]byte(src))
		refusedBy(t, name, err, "P7")
	}

	// One key in two spellings of base64: the last character before the
	// padding holds two bits that a lax reader ignores.
	sk := base64.StdEncoding.EncodeToString(pack(KeyEd25519SK, strings.Repeat("k", 32), "ssh:"))
	if !strings.HasSuffix(sk, "=") || strings.HasSuffix(sk, "==") {
		t.Fatalf("the key does not end in one padding character: %s", sk)
	}
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	last := len(sk) - 2
	other := sk[:last] + string(alphabet[strings.IndexByte(alphabet, sk[last])^1]) + "="
	if _, err := ParseSigners([]byte(alice + " " + KeyEd25519SK + " " + sk + "\n")); err != nil {
		t.Errorf("a key of a security key: %v", err)
	}
	_, err := ParseSigners([]byte(alice + " " + KeyEd25519SK + " " + other + "\n"))
	refusedBy(t, "a key in another spelling of base64", err, "P7")
}

func TestTheHeadersOfAnApproval(t *testing.T) {
	const id = "1111111111111111111111111111111111111111"
	four := "tree " + id + "\nparent " + id + "\nauthor A <a@example.org> 1 +0000\ncommitter A <a@example.org> 1 +0000\n"
	cases := map[string]struct {
		raw  string
		want bool
	}{
		"the four headers":      {four + "\nmessage\n", true},
		"a header that goes on": {four + " and more\n\nmessage\n", false},
		"another header":        {four + "encoding UTF-8\n\nmessage\n", false},
		"a header twice":        {four + "committer A <a@example.org> 1 +0000\n\nmessage\n", false},
		"another order":         {"tree " + id + "\nauthor A <a@example.org> 1 +0000\nparent " + id + "\ncommitter A <a@example.org> 1 +0000\n\nmessage\n", false},
		"no parent":             {"tree " + id + "\nauthor A <a@example.org> 1 +0000\ncommitter A <a@example.org> 1 +0000\n\nmessage\n", false},
	}
	for name, c := range cases {
		commit, err := ParseCommit(id, []byte(c.raw))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if got := commit.hasApprovalHeaders(); got != c.want {
			t.Errorf("%s: the headers of an approval: %v, expected %v", name, got, c.want)
		}
	}
	for name, raw := range map[string]string{
		"no tree":        "parent " + id + "\n\nmessage\n",
		"a short tree":   "tree 1111\n\nmessage\n",
		"a short parent": "tree " + id + "\nparent 1111\n\nmessage\n",
	} {
		if _, err := ParseCommit(id, []byte(raw)); err == nil {
			t.Errorf("%s: read as a commit", name)
		}
	}
}

// ruleFile is a rule file that is read; every refused case changes it.
const ruleFile = `synapse = 1
check = ["make", "check"]
default = ["maintainer"]

[roles]
maintainer = ["alice@example.org", "bob@example.org"]
docs = ["bob@example.org"]

[[rule]]
paths = ["docs/**", "*.md"]
roles = ["docs"]
`

func testSigners() []byte {
	return []byte(alice + " " + testKey(1) + "\n" + bob + ` namespaces="synapse-approval" ` + testKey(2) + "\n")
}

func TestConfiguration(t *testing.T) {
	c, err := ParseConfiguration([]byte(ruleFile), testSigners())
	if err != nil {
		t.Fatal(err)
	}
	roles := func(path string) string { return strings.Join(c.RolesOf(path), " ") }
	for path, want := range map[string]string{
		"main.go":                  "maintainer",
		"docs/a.md":                "docs",
		"README.md":                "docs",
		"src/README.md":            "maintainer",
		"docs":                     "docs",
		".synapse/rules.toml":      "docs maintainer",
		".synapse/allowed_signers": "docs maintainer",
	} {
		if got := roles(path); got != want {
			t.Errorf("%s needs %q, expected %q", path, got, want)
		}
	}
	if got := strings.Join(c.People(), " "); got != alice+" "+bob {
		t.Errorf("the people are %q", got)
	}
	if !c.Holds(bob, "docs") || c.Holds(alice, "docs") || c.Holds(alice, "ops") {
		t.Error("the holders of docs are wrong")
	}
}

func TestConfigurationInAnotherSpelling(t *testing.T) {
	// The same data as ruleFile (O20).
	other := `rule = [{roles = ["docs", "docs"], paths = ['docs/**', "*.md", "*.md"]}]
"default" = ["maintainer"]
roles = {docs = ["bob@example.org"], maintainer = ["alice@example.org", "bob@example.org", "alice@example.org"]}
check = ["make", "check"]
synapse = 0b1
`
	a, err := ParseConfiguration([]byte(ruleFile), testSigners())
	if err != nil {
		t.Fatal(err)
	}
	b, err := ParseConfiguration([]byte(other), testSigners())
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"main.go", "docs/a.md", "README.md"} {
		if x, y := strings.Join(a.RolesOf(path), " "), strings.Join(b.RolesOf(path), " "); x != y {
			t.Errorf("%s needs %q in one spelling and %q in the other", path, x, y)
		}
	}
	if x, y := strings.Join(a.Roles["maintainer"], " "), strings.Join(b.Roles["maintainer"], " "); x != y {
		t.Errorf("the maintainers are %q in one spelling and %q in the other", x, y)
	}
	if _, err := ParseConfiguration([]byte(strings.Replace(ruleFile, "\n[[rule]]\npaths = [\"docs/**\", \"*.md\"]\nroles = [\"docs\"]\n", "", 1)), testSigners()); err != nil {
		t.Errorf("a rule file without a rule: %v", err)
	}
}

func TestConfigurationRefused(t *testing.T) {
	change := func(old, new string) string {
		if !strings.Contains(ruleFile, old) {
			t.Fatalf("the rule file does not hold %q", old)
		}
		return strings.Replace(ruleFile, old, new, 1)
	}
	cases := map[string]struct{ src, rule string }{
		"no TOML":                           {"synapse = \n", "P5"},
		"synapse is missing":                {change("synapse = 1\n", ""), "P5"},
		"synapse is 2":                      {change("synapse = 1", "synapse = 2"), "P5"},
		"synapse is a string":               {change("synapse = 1", `synapse = "1"`), "P5"},
		"synapse is a float":                {change("synapse = 1", "synapse = 1.0"), "P5"},
		"check is missing":                  {change("check = [\"make\", \"check\"]\n", ""), "P5"},
		"check is a string":                 {change(`["make", "check"]`, `"make check"`), "P5"},
		"check is empty":                    {change(`["make", "check"]`, `[]`), "P5"},
		"check starts with an empty string": {change(`["make", "check"]`, `["", "check"]`), "P5"},
		"check holds a number":              {change(`["make", "check"]`, `["make", 1]`), "P5"},
		"default is missing":                {change("default = [\"maintainer\"]\n", ""), "P5"},
		"default is empty":                  {change(`default = ["maintainer"]`, `default = []`), "P5"},
		"default names an unknown role":     {change(`default = ["maintainer"]`, `default = ["ops"]`), "P5"},
		"default is a string":               {change(`default = ["maintainer"]`, `default = "maintainer"`), "P5"},
		"roles is missing":                  {"synapse = 1\ncheck = [\"x\"]\ndefault = [\"maintainer\"]\n", "P5"},
		"roles is empty":                    {"synapse = 1\ncheck = [\"x\"]\ndefault = [\"maintainer\"]\n[roles]\n", "P5"},
		"roles is a list":                   {"synapse = 1\ncheck = [\"x\"]\ndefault = [\"maintainer\"]\nroles = [\"maintainer\"]\n", "P5"},
		"a role without a holder":           {change(`docs = ["bob@example.org"]`, `docs = []`), "P5"},
		"a role that is no role name":       {change(`docs = ["bob@example.org"]`, `Docs = ["bob@example.org"]`), "P5"},
		"a role that starts with a hyphen":  {change(`docs = ["bob@example.org"]`, `-docs = ["bob@example.org"]`), "P5"},
		"a holder who is no string":         {change(`docs = ["bob@example.org"]`, `docs = [1]`), "P5"},
		"a holder the signers do not name":  {change(`docs = ["bob@example.org"]`, `docs = ["carol@example.org"]`), "P5"},
		"another key at the top":            {change("synapse = 1\n", "synapse = 1\nversion = 1\n"), "P5"},
		"another table":                     {ruleFile + "\n[forge]\nurl = \"x\"\n", "P5"},
		"another key in a rule":             {ruleFile + "comment = \"x\"\n", "P5"},
		"a rule without paths":              {change("paths = [\"docs/**\", \"*.md\"]\n", ""), "P5"},
		"a rule without roles":              {change("roles = [\"docs\"]\n", ""), "P5"},
		"a rule with no path":               {change(`paths = ["docs/**", "*.md"]`, `paths = []`), "P5"},
		"a rule with no role":               {change(`roles = ["docs"]`, `roles = []`), "P5"},
		"a rule with an unknown role":       {change(`roles = ["docs"]`, `roles = ["ops"]`), "P5"},
		"rule is a table":                   {change("[[rule]]", "[rule]"), "P5"},
		"rule is a list of strings":         {change("[[rule]]\npaths = [\"docs/**\", \"*.md\"]\nroles = [\"docs\"]\n", ""), "P5"},
		"a pattern that P9 refuses":         {change(`"*.md"`, `"*.m?"`), "P9"},
		"a pattern that ends with a slash":  {change(`"docs/**"`, `"docs/"`), "P9"},
	}
	// The case "rule is a list of strings" needs the list at the top.
	c := cases["rule is a list of strings"]
	c.src = "rule = [\"docs/**\"]\n" + c.src
	cases["rule is a list of strings"] = c
	for name, c := range cases {
		_, err := ParseConfiguration([]byte(c.src), testSigners())
		refusedBy(t, name, err, c.rule)
	}

	_, err := ParseConfiguration([]byte(ruleFile), []byte(alice+" "+testKey(1)+"\n"+bob+` namespaces="git" `+testKey(2)+"\n"))
	refusedBy(t, "a holder without a key that signs approvals", err, "P5")
	_, err = ParseConfiguration([]byte(ruleFile), []byte(alice+" "+testKey(1)+"\n"+bob+" "+testKey(1)+"\n"))
	refusedBy(t, "signers that P7 refuses", err, "P7")
}

func TestShortestNumber(t *testing.T) {
	for _, c := range []struct {
		number string
		want   bool
	}{
		{"\x01", true}, {"\x7f\xff", true}, {"\x00\x80", true}, {"\x00\xff\x00", true},
		{"", false}, {"\x00", false}, {"\x00\x01", false}, {"\x00\x7f", false}, {"\x80", false}, {"\x00\x00\x80", false},
	} {
		if got := shortestNumber([]byte(c.number)); got != c.want {
			t.Errorf("%x in its shortest form: %v, expected %v", c.number, got, c.want)
		}
	}
}

func TestSignedBytes(t *testing.T) {
	st := Statement{Approves: "a1", Target: "b2", Roles: []string{"docs", "maintainer"}, Check: "pass", Approver: alice}
	want := "synapse-approval 1\nroot c3\napproves a1\ntarget b2\nrole docs\nrole maintainer\ncheck pass\napprover alice@example.org\n"
	if got := string(st.SignedBytes("c3")); got != want {
		t.Errorf("the signed bytes are\n%s\nexpected\n%s", got, want)
	}
}

// A line with a comment after the key holds no option: the text
// names what stands after the key (the plan after 1.0.0, H2).
func TestSignersNameWhatStandsAfterTheKey(t *testing.T) {
	key := testKey(1)
	for comment, src := range map[string]string{
		"alice":            alice + " " + key + " alice\n",
		"alice's key":      alice + " " + key + " alice's key\n",
		"me@host":          alice + ` namespaces="git" ` + key + " me@host\n",
		"namespaces=\"x\"": alice + " " + key + ` namespaces="x"` + "\n",
	} {
		_, err := ParseSigners([]byte(src))
		refusedBy(t, comment, err, "P7")
		if err == nil || !strings.Contains(err.Error(), "after the key") || !strings.Contains(err.Error(), strconv.Quote(comment)) || strings.Contains(err.Error(), "another option") {
			t.Errorf("a line with %q after the key: %v", comment, err)
		}
	}
	// Another option before the key is still named as one.
	_, err := ParseSigners([]byte(alice + ` cert-authority ` + key + "\n"))
	if err == nil || !strings.Contains(err.Error(), "another option than namespaces") {
		t.Errorf("another option: %v", err)
	}
}
