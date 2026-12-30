package core

import (
	"fmt"
	"strings"
)

// Founding is what the root of a new line states (T1, PDR-0005): the
// first person with their keys, the one role they hold, which every
// path needs, and the check.
type Founding struct {
	Principal string
	Keys      []PublicKey
	Role      string
	Check     []string
}

// RuleFile returns the rule file of the root.
func (f Founding) RuleFile() []byte {
	check := make([]string, len(f.Check))
	for i, word := range f.Check {
		check[i] = quoteTOML(word)
	}
	return fmt.Appendf(nil, "synapse = 1\n\ncheck = [%s]\n\ndefault = [%s]\n\n[roles]\n%s = [%s]\n",
		strings.Join(check, ", "), quoteTOML(f.Role), f.Role, quoteTOML(f.Principal))
}

// Signers returns the signers of the root: one line per key, each for
// Git's signatures and for approvals.
func (f Founding) Signers() []byte {
	var b strings.Builder
	for _, key := range f.Keys {
		fmt.Fprintf(&b, "%s namespaces=\"git,%s\" %s\n", f.Principal, ApprovalNamespace, key)
	}
	return []byte(b.String())
}

// Configuration reads the two files back as the judge will, and says
// by a *Refusal what the rules refuse in them.
func (f Founding) Configuration() (*Configuration, error) {
	switch {
	case !IsPrincipal(f.Principal):
		return nil, refuse("P7", "%q has not the form of a principal", f.Principal)
	case !IsRoleName(f.Role):
		return nil, refuse("P5", "%q is no role name", f.Role)
	case len(f.Keys) == 0:
		return nil, refuse("P5", "the person has no key")
	case len(f.Check) == 0:
		return nil, refuse("P5", "the rule file names no check")
	}
	cfg, err := ParseConfiguration(f.RuleFile(), f.Signers())
	if err != nil {
		return nil, err
	}
	if len(cfg.Check) != len(f.Check) {
		return nil, refuse("P5", "the check does not stand in the rule file as it was given")
	}
	for i := range f.Check {
		if cfg.Check[i] != f.Check[i] {
			return nil, refuse("P5", "the word %q of the check does not stand in the rule file as it was given", f.Check[i])
		}
	}
	return cfg, nil
}

// BelowConfiguration says whether a word of a check names a path
// below the directory of the configuration, in any spelling: with
// ./ before it, with a doubled slash, by a way through .., or after
// the = of an option.
func BelowConfiguration(word string) bool {
	_, _, below := configurationPath(word)
	return below
}

// configurationPath reads a word of a check as a path from the
// directory the check starts in. Where what follows its first =, or
// else the word as a whole, leads to the directory of the
// configuration or below it, it returns that path from the top in
// its plain spelling and what stands before it in the word: the
// option with its =, or nothing. The option is read first: a word
// such as X=x/../.synapse/f leads there in both readings, and a
// program that reads it the other way gets a path that names no
// file, so its check fails and reads nothing of the branch.
func configurationPath(word string) (before, plain string, below bool) {
	if name, value, option := strings.Cut(word, "="); option {
		if plain, below = plainBelow(value); below {
			return name + "=", plain, true
		}
	}
	plain, below = plainBelow(word)
	return "", plain, below
}

// plainBelow returns the plain spelling of a path that leads to the
// directory of the configuration or below it.
func plainBelow(name string) (string, bool) {
	if strings.HasPrefix(name, "/") {
		return "", false
	}
	var parts []string
	for _, part := range strings.Split(name, "/") {
		switch {
		case part == "" || part == ".":
		case part == ".." && len(parts) > 0 && parts[len(parts)-1] != "..":
			parts = parts[:len(parts)-1]
		default:
			parts = append(parts, part)
		}
	}
	if len(parts) == 0 || parts[0] != ConfigurationDir {
		return "", false
	}
	return strings.Join(parts, "/"), true
}

// quoteTOML writes a string as a basic string of the rule file.
func quoteTOML(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, c := range s {
		switch {
		case c == '"' || c == '\\':
			b.WriteByte('\\')
			b.WriteRune(c)
		case c < 0x20 || c == 0x7f:
			fmt.Fprintf(&b, "\\u%04X", c)
		default:
			b.WriteRune(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// RootOf returns the commit that the judge takes for the root of the
// line of a head (L2): the lowest whose configuration is accepted, or
// an empty string where the line has none. It fails where the judge
// would give no verdict.
func RootOf(repo Repository, verifier Verifier, head string) (string, error) {
	s, err := newStore(repo)
	if err != nil {
		return "", err
	}
	line, err := s.lineOf(head)
	if err != nil {
		return "", err
	}
	found, err := s.rootOf(line, verifier)
	if err != nil || found.at < 0 {
		return "", err
	}
	return line[found.at], nil
}

// Founds holds a commit to what the rules ask of a root (L2), and
// returns what they refuse in it.
func Founds(repo Repository, verifier Verifier, id string) ([]Reason, error) {
	s, err := newStore(repo)
	if err != nil {
		return nil, err
	}
	c, err := s.commit(id)
	if err != nil {
		return nil, err
	}
	j := &judge{store: s, verifier: verifier, root: id}
	cr, err := j.judgeRoot(c)
	return cr.Reasons, err
}
