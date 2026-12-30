package core

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// The two paths of a configuration (section 1 of docs/rules.md).
const (
	ConfigurationDir = ".synapse"
	RuleFilePath     = ".synapse/rules.toml"
	SignersPath      = ".synapse/allowed_signers"
)

// RuleFileFormat is the format of the rule file that this synapse
// knows: the number the rule file states under the key synapse (P5).
const RuleFileFormat = 1

// newerFormat returns the format a rule file states where it is above
// the one this synapse knows, or an empty string. A format above 1 is
// stated in the first line, as "synapse = <digits>" and nothing else,
// so that it is read without reading the rest, which this synapse may
// not be able to parse.
func newerFormat(ruleFile []byte) string {
	line, _, _ := bytes.Cut(ruleFile, []byte("\n"))
	digits, ok := strings.CutPrefix(string(line), "synapse = ")
	if !ok || digits == "" {
		return ""
	}
	for _, c := range []byte(digits) {
		if c < '0' || c > '9' {
			return ""
		}
	}
	if n, err := strconv.ParseUint(digits, 10, 32); err == nil && n <= RuleFileFormat {
		return ""
	}
	return digits
}

// ApprovalNamespace is the namespace an approval is signed in.
const ApprovalNamespace = "synapse-approval"

// Refusal says why a configuration is refused and by which rule.
type Refusal struct {
	Rule string
	Text string
}

func (r *Refusal) Error() string { return r.Rule + ": " + r.Text }

func refuse(rule, format string, args ...any) *Refusal {
	return &Refusal{Rule: rule, Text: fmt.Sprintf(format, args...)}
}

// Configuration is the rule file and the signers of one commit.
type Configuration struct {
	Check   []string
	Default []string
	Roles   map[string][]string // role -> holders
	Rules   []Rule
	Signers []Signer
}

// Rule maps patterns to roles.
type Rule struct {
	Patterns []Pattern
	Roles    []string
}

// Signer is one line of the signers: a principal and a key.
type Signer struct {
	Principal  string
	Restricted bool     // the line has the option namespaces
	Namespaces []string // of that option
	Key        PublicKey
}

// SignsApprovals says whether the key of this line signs approvals (P7).
func (s Signer) SignsApprovals() bool {
	if !s.Restricted {
		return true
	}
	for _, n := range s.Namespaces {
		if n == ApprovalNamespace {
			return true
		}
	}
	return false
}

// ParseConfiguration reads a rule file and the signers beside it
// strictly (P5, P7, P9). The error is a *Refusal.
func ParseConfiguration(ruleFile, signers []byte) (*Configuration, error) {
	lines, err := ParseSigners(signers)
	if err != nil {
		return nil, err
	}
	c, err := parseRuleFile(ruleFile)
	if err != nil {
		return nil, err
	}
	c.Signers = lines
	signs := map[string]bool{}
	known := map[string]bool{}
	for _, s := range lines {
		known[s.Principal] = true
		if s.SignsApprovals() {
			signs[s.Principal] = true
		}
	}
	for _, role := range c.RoleNames() {
		for _, holder := range c.Roles[role] {
			if !known[holder] {
				return nil, refuse("P5", "the holder %q of the role %s is no principal of the signers", holder, role)
			}
			if !signs[holder] {
				return nil, refuse("P5", "the holder %q of the role %s has no key that signs approvals", holder, role)
			}
		}
	}
	return c, nil
}

// RoleNames returns every role the rule file names, in order.
func (c *Configuration) RoleNames() []string {
	names := make([]string, 0, len(c.Roles))
	for name := range c.Roles {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// People returns the principals that hold a role, in order (F1).
func (c *Configuration) People() []string {
	seen := map[string]bool{}
	for _, holders := range c.Roles {
		for _, h := range holders {
			seen[h] = true
		}
	}
	people := make([]string, 0, len(seen))
	for p := range seen {
		people = append(people, p)
	}
	sort.Strings(people)
	return people
}

// Holds says whether the person holds the role.
func (c *Configuration) Holds(person, role string) bool {
	for _, h := range c.Roles[role] {
		if h == person {
			return true
		}
	}
	return false
}

// RolesOf returns the roles a path needs (P2, P3, P4).
func (c *Configuration) RolesOf(path string) []string {
	if path == RuleFilePath || path == SignersPath {
		return c.RoleNames()
	}
	set := map[string]bool{}
	for _, rule := range c.Rules {
		for _, pattern := range rule.Patterns {
			if pattern.Match(path) {
				for _, role := range rule.Roles {
					set[role] = true
				}
				break
			}
		}
	}
	if len(set) == 0 {
		return append([]string(nil), c.Default...)
	}
	roles := make([]string, 0, len(set))
	for role := range set {
		roles = append(roles, role)
	}
	sort.Strings(roles)
	return roles
}

// IsRoleName says whether s is a role name (section 3).
func IsRoleName(s string) bool {
	if s == "" || s[0] == '-' {
		return false
	}
	for _, c := range []byte(s) {
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '-' {
			return false
		}
	}
	return true
}

func parseRuleFile(src []byte) (*Configuration, error) {
	data, err := parseTOML(src)
	if err != nil {
		return nil, refuse("P5", "the rule file does not parse: %v", err)
	}
	for key := range data {
		switch key {
		case "synapse", "check", "default", "roles", "rule":
		default:
			return nil, refuse("P5", "the rule file holds the unknown key %q", key)
		}
	}
	for _, key := range []string{"synapse", "check", "default", "roles"} {
		if _, ok := data[key]; !ok {
			return nil, refuse("P5", "the rule file lacks the key %s", key)
		}
	}
	if n, ok := data["synapse"].(int64); !ok || n != RuleFileFormat {
		return nil, refuse("P5", "synapse is not the integer %d", RuleFileFormat)
	}
	c := &Configuration{Roles: map[string][]string{}}
	if c.Check, err = stringList(data["check"], "check", false); err != nil {
		return nil, err
	}
	if c.Check[0] == "" {
		return nil, refuse("P5", "the first string of check is empty")
	}
	roles, ok := data["roles"].(map[string]any)
	if !ok {
		return nil, refuse("P5", "roles is no table")
	}
	if len(roles) == 0 {
		return nil, refuse("P5", "roles names no role")
	}
	for name, v := range roles {
		if !IsRoleName(name) {
			return nil, refuse("P5", "%q is no role name", name)
		}
		holders, err := stringList(v, "roles."+name, true)
		if err != nil {
			return nil, err
		}
		c.Roles[name] = holders
	}
	if c.Default, err = c.roleList(data["default"], "default"); err != nil {
		return nil, err
	}
	if rules, ok := data["rule"]; ok {
		list, ok := rules.([]any)
		if !ok {
			return nil, refuse("P5", "rule is no list of tables")
		}
		for i, v := range list {
			table, ok := v.(map[string]any)
			if !ok {
				return nil, refuse("P5", "rule %d is no table", i+1)
			}
			for key := range table {
				if key != "paths" && key != "roles" {
					return nil, refuse("P5", "rule %d holds the unknown key %q", i+1, key)
				}
			}
			paths, err := stringList(table["paths"], fmt.Sprintf("paths of rule %d", i+1), true)
			if err != nil {
				return nil, err
			}
			rule := Rule{}
			for _, text := range paths {
				pattern, err := ParsePattern(text)
				if err != nil {
					return nil, err
				}
				rule.Patterns = append(rule.Patterns, pattern)
			}
			if rule.Roles, err = c.roleList(table["roles"], fmt.Sprintf("roles of rule %d", i+1)); err != nil {
				return nil, err
			}
			c.Rules = append(c.Rules, rule)
		}
	}
	return c, nil
}

// stringList reads a list of one or more strings; a value named twice
// counts once when unique is set.
func stringList(v any, name string, unique bool) ([]string, error) {
	list, ok := v.([]any)
	if !ok {
		return nil, refuse("P5", "%s is no list", name)
	}
	if len(list) == 0 {
		return nil, refuse("P5", "%s is empty", name)
	}
	out := make([]string, 0, len(list))
	seen := map[string]bool{}
	for _, e := range list {
		s, ok := e.(string)
		if !ok {
			return nil, refuse("P5", "%s holds a value that is no string", name)
		}
		if unique && seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out, nil
}

func (c *Configuration) roleList(v any, name string) ([]string, error) {
	list, err := stringList(v, name, true)
	if err != nil {
		return nil, err
	}
	for _, role := range list {
		if !IsRoleName(role) {
			return nil, refuse("P5", "%s names %q, which is no role name", name, role)
		}
		if _, ok := c.Roles[role]; !ok {
			return nil, refuse("P5", "%s names the role %s, which roles does not define", name, role)
		}
	}
	sort.Strings(list)
	return list, nil
}

// Pattern is a parsed pattern of a rule (P9).
type Pattern struct {
	segments []string
}

// ParsePattern reads a pattern or refuses it by P9.
func ParsePattern(text string) (Pattern, error) {
	if text == "" {
		return Pattern{}, refuse("P9", "a pattern is empty")
	}
	for _, c := range []byte(text) {
		if c < 0x20 || strings.IndexByte("?[]!\\", c) >= 0 {
			return Pattern{}, refuse("P9", "the pattern %q holds %q", text, string(c))
		}
	}
	segments := strings.Split(text, "/")
	for _, s := range segments {
		if s == "" {
			return Pattern{}, refuse("P9", "the pattern %q starts or ends with / or holds an empty segment", text)
		}
		if s != "**" && strings.Contains(s, "**") {
			return Pattern{}, refuse("P9", "the pattern %q holds ** beside other bytes in one segment", text)
		}
	}
	return Pattern{segments: segments}, nil
}

// Match says whether the pattern matches the whole path.
func (p Pattern) Match(path string) bool {
	return matchSegments(p.segments, strings.Split(path, "/"))
}

// matchSegments walks the pattern once and keeps, for every length of
// the path, whether the pattern so far matches that much of it. The
// cost is the product of the two lengths, whatever the pattern.
func matchSegments(pattern, path []string) bool {
	reach := make([]bool, len(path)+1) // reach[n]: the pattern so far matches path[:n]
	reach[0] = true
	for _, segment := range pattern {
		next := make([]bool, len(path)+1)
		if segment == "**" {
			// ** stands for any number of segments, also for none.
			some := false
			for n := range reach {
				some = some || reach[n]
				next[n] = some
			}
		} else {
			for n := 1; n <= len(path); n++ {
				next[n] = reach[n-1] && matchSegment(segment, path[n-1])
			}
		}
		reach = next
	}
	return reach[len(path)]
}

// matchSegment matches one segment, in which * stands for any run of
// bytes.
func matchSegment(pattern, name string) bool {
	parts := strings.Split(pattern, "*")
	if len(parts) == 1 {
		return pattern == name
	}
	if !strings.HasPrefix(name, parts[0]) {
		return false
	}
	name = name[len(parts[0]):]
	last := parts[len(parts)-1]
	for _, part := range parts[1 : len(parts)-1] {
		i := strings.Index(name, part)
		if i < 0 {
			return false
		}
		name = name[i+len(part):]
	}
	return strings.HasSuffix(name, last)
}

// The types of key that count (P7).
const (
	KeyEd25519   = "ssh-ed25519"
	KeyEd25519SK = "sk-ssh-ed25519@openssh.com"
	KeyECDSA     = "ecdsa-sha2-nistp256"
	KeyECDSASK   = "sk-ecdsa-sha2-nistp256@openssh.com"
)

// PublicKey is a key in OpenSSH's encoding.
type PublicKey struct {
	Type  string
	Blob  []byte // the whole encoded key, as the signers hold it in base64
	point []byte // the key itself, without its type and its application
}

// SecurityKey says whether the key is of an sk type.
func (k PublicKey) SecurityKey() bool { return k.Type == KeyEd25519SK || k.Type == KeyECDSASK }

// Equal compares two keys by their bytes (P7).
func (k PublicKey) Equal(other PublicKey) bool { return bytes.Equal(k.Blob, other.Blob) }

// SameKey says whether two keys are one key pair: the same point of
// the same curve, whatever the type and the application say. One
// private key signs for both (P7).
func (k PublicKey) SameKey(other PublicKey) bool {
	ed := func(kind string) bool { return kind == KeyEd25519 || kind == KeyEd25519SK }
	return ed(k.Type) == ed(other.Type) && bytes.Equal(k.point, other.point)
}

// String returns the key as a line of the signers names it.
func (k PublicKey) String() string {
	return k.Type + " " + base64.StdEncoding.EncodeToString(k.Blob)
}

// wire reads the length-prefixed fields of OpenSSH's encoding.
type wire struct {
	rest []byte
	bad  bool
}

func (w *wire) bytes(n int) []byte {
	if w.bad || n < 0 || len(w.rest) < n {
		w.bad = true
		return nil
	}
	out := w.rest[:n]
	w.rest = w.rest[n:]
	return out
}

func (w *wire) uint32() uint32 {
	b := w.bytes(4)
	if b == nil {
		return 0
	}
	return binary.BigEndian.Uint32(b)
}

func (w *wire) string() []byte {
	n := w.uint32()
	if n > 1<<20 {
		w.bad = true
		return nil
	}
	return w.bytes(int(n))
}

func (w *wire) done() bool { return !w.bad && len(w.rest) == 0 }

// ParsePublicKey reads an encoded key of one of the four types and
// refuses every other form.
func ParsePublicKey(blob []byte) (PublicKey, error) {
	w := &wire{rest: blob}
	kind := string(w.string())
	var point []byte
	switch kind {
	case KeyEd25519, KeyEd25519SK:
		if point = w.string(); len(point) != 32 {
			w.bad = true
		}
	case KeyECDSA, KeyECDSASK:
		if string(w.string()) != "nistp256" {
			w.bad = true
		}
		if point = w.string(); len(point) != 65 || point[0] != 4 {
			w.bad = true
		}
	default:
		return PublicKey{}, fmt.Errorf("a key of the type %q", kind)
	}
	if kind == KeyEd25519SK || kind == KeyECDSASK {
		// OpenSSH reads the application as a string that ends at its
		// first zero byte.
		if application := w.string(); bytes.IndexByte(application, 0) >= 0 {
			return PublicKey{}, fmt.Errorf("a key of the type %s whose application holds a zero byte", kind)
		}
	}
	if !w.done() {
		return PublicKey{}, fmt.Errorf("a key of the type %s in another form", kind)
	}
	return PublicKey{Type: kind, Blob: blob, point: point}, nil
}

// IsPrincipal says whether s has the form of a principal (P7).
func IsPrincipal(s string) bool {
	if s == "" || s[0] == '#' {
		return false
	}
	for _, c := range []byte(s) {
		if c < 0x21 || c > 0x7e || strings.IndexByte(",\"'\\*?!", c) >= 0 {
			return false
		}
	}
	return true
}

// isKeyType says whether a field of a signers line has the form of
// the type of a key, as every type of OpenSSH has it.
func isKeyType(field string) bool {
	return strings.HasPrefix(field, "ssh-") || strings.HasPrefix(field, "sk-") || strings.HasPrefix(field, "ecdsa-")
}

// ParseSigners reads the signers strictly (P7).
func ParseSigners(src []byte) ([]Signer, error) {
	if bytes.IndexByte(src, '\r') >= 0 {
		return nil, refuse("P7", "the signers hold a carriage return")
	}
	if len(src) > 0 && src[len(src)-1] != '\n' {
		return nil, refuse("P7", "the last line of the signers does not end with a line feed")
	}
	var signers []Signer
	text := strings.TrimSuffix(string(src), "\n")
	if len(src) == 0 {
		return nil, nil
	}
	for i, line := range strings.Split(text, "\n") {
		n := i + 1
		if line == "" || line[0] == '#' {
			continue
		}
		fields := strings.Split(line, " ")
		// The line ends with its key. What follows it, such as the
		// comment of a .pub file, is named as what it is.
		at := 1
		if len(fields) > 1 && strings.Contains(fields[1], "=") {
			at = 2
		}
		if len(fields) > at+2 && isKeyType(fields[at]) {
			return nil, refuse("P7", "line %d of the signers holds %q after the key: a line ends with its key, and a comment has no place there", n, strings.Join(fields[at+2:], " "))
		}
		if len(fields) != 3 && len(fields) != 4 {
			return nil, refuse("P7", "line %d of the signers is no principal, an optional namespaces and one key", n)
		}
		s := Signer{Principal: fields[0]}
		if !IsPrincipal(s.Principal) {
			return nil, refuse("P7", "line %d of the signers names no single literal principal", n)
		}
		if len(fields) == 4 {
			option := fields[1]
			if !strings.HasPrefix(option, `namespaces="`) || !strings.HasSuffix(option, `"`) || len(option) < len(`namespaces=""`) {
				return nil, refuse("P7", "line %d of the signers holds another option than namespaces", n)
			}
			s.Restricted = true
			for _, name := range strings.Split(option[len(`namespaces="`):len(option)-1], ",") {
				if !IsPrincipal(name) {
					return nil, refuse("P7", "line %d of the signers names a namespace that is empty or a pattern", n)
				}
				s.Namespaces = append(s.Namespaces, name)
			}
		}
		kind, encoded := fields[len(fields)-2], fields[len(fields)-1]
		blob, err := base64.StdEncoding.Strict().DecodeString(encoded)
		if err != nil {
			return nil, refuse("P7", "line %d of the signers holds a key that is not canonical base64", n)
		}
		key, err := ParsePublicKey(blob)
		if err != nil {
			return nil, refuse("P7", "line %d of the signers holds %v", n, err)
		}
		if key.Type != kind {
			return nil, refuse("P7", "line %d of the signers states the type %q and holds a key of the type %s", n, kind, key.Type)
		}
		for _, other := range signers {
			if other.Key.SameKey(key) {
				return nil, refuse("P7", "line %d of the signers holds a key that stands on another line", n)
			}
		}
		s.Key = key
		signers = append(signers, s)
	}
	return signers, nil
}
