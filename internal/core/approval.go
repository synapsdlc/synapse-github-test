package core

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"strings"
)

// Commit is a commit as its object states it (L6), read as Git reads
// it: the tree is the first header, and the parents are the headers
// that follow it directly.
type Commit struct {
	ID      string
	Tree    string
	Parents []string
	// Odd says what the object holds that another reader could take
	// for a tree or a parent, or is empty.
	Odd     string
	headers []string // the names of the headers, in order
	Message []byte
}

// ParseCommit reads the tree, the parents and the message from the
// bytes of a commit object.
func ParseCommit(id string, raw []byte) (*Commit, error) {
	c := &Commit{ID: id}
	rest := raw
	parents := true // the headers so far are the tree and parents
	for {
		end := bytes.IndexByte(rest, '\n')
		ended := end >= 0
		if !ended {
			// The headers end without the empty line: Git reads an
			// empty message, and not every reader agrees.
			if c.Odd == "" {
				c.Odd = "it has no empty line before a message"
			}
			if len(rest) == 0 {
				break
			}
			end = len(rest)
		}
		line := rest[:end]
		rest = rest[min(end+1, len(rest)):]
		if ended && len(line) == 0 {
			break
		}
		if line[0] == ' ' {
			if len(c.headers) == 0 {
				// Git needs the tree in the first line.
				return nil, fmt.Errorf("the commit %s names no tree", id)
			}
			c.headers = append(c.headers, " ") // a header goes on
			// Git reads no parent after it, also where it follows the tree.
			parents = false
			continue
		}
		name, value, _ := strings.Cut(string(line), " ")
		c.headers = append(c.headers, name)
		switch {
		case len(c.headers) == 1:
			if name != "tree" || !isHex(strings.ToLower(value)) || !ended {
				return nil, fmt.Errorf("the commit %s names no tree", id)
			}
			c.Tree = c.lower(value)
			if len(rest) == 0 {
				// Git needs a byte after the line of the tree.
				return nil, fmt.Errorf("the commit %s ends after its tree, and Git reads no commit", id)
			}
		case name == "parent" && parents:
			if !isHex(strings.ToLower(value)) || !ended {
				return nil, fmt.Errorf("the commit %s names a parent that is no id", id)
			}
			c.Parents = append(c.Parents, c.lower(value))
			if len(rest) == 0 {
				// Git needs a byte after the line of a parent.
				return nil, fmt.Errorf("the commit %s ends after a parent, and Git reads no commit", id)
			}
		case name == "tree" || name == "parent":
			parents = false
			if c.Odd == "" {
				c.Odd = fmt.Sprintf("it holds a %s header where Git does not read one", name)
			}
		default:
			parents = false
		}
	}
	if len(c.headers) == 0 {
		return nil, fmt.Errorf("the commit %s names no tree", id)
	}
	c.Message = rest
	return c, nil
}

// lower returns an id of a header in lower case. Git reads an id in
// upper case as well, and not every reader does: such a commit
// cannot be read in one way (L6).
func (c *Commit) lower(id string) string {
	low := strings.ToLower(id)
	if low != id && c.Odd == "" {
		c.Odd = "it names an id in upper case"
	}
	return low
}

func isHex(s string) bool {
	if len(s) != 40 && len(s) != 64 {
		return false
	}
	for _, c := range []byte(s) {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// Statement is what an approval states: its trailers (section 3).
type Statement struct {
	Approves string
	Target   string
	Roles    []string
	Check    string
	Approver string
}

// SignedBytes builds the bytes an approval signs, for the line of the
// given root (section 3).
func (s Statement) SignedBytes(root string) []byte {
	var b strings.Builder
	b.WriteString("synapse-approval 1\n")
	b.WriteString("root " + root + "\n")
	b.WriteString("approves " + s.Approves + "\n")
	b.WriteString("target " + s.Target + "\n")
	for _, role := range s.Roles {
		b.WriteString("role " + role + "\n")
	}
	b.WriteString("check " + s.Check + "\n")
	b.WriteString("approver " + s.Approver + "\n")
	return []byte(b.String())
}

// Signature is the signature of an approval, taken apart (A2).
type Signature struct {
	Key       PublicKey
	Namespace string
	Hash      string
	Value     []byte // the signature itself, without its type
	Flags     byte   // of a key of an sk type
	Counter   uint32 // of a key of an sk type
	Armour    []byte // as the message holds it
}

// UserPresent says whether the flags of an sk signature state that
// the user was present (A3).
func (s Signature) UserPresent() bool { return s.Flags&1 != 0 }

const (
	armourBegin = "-----BEGIN SSH SIGNATURE-----\n"
	armourEnd   = "-----END SSH SIGNATURE-----\n"
)

// notApproval says by which rule a commit is no approval (A5).
func notApproval(rule, format string, args ...any) *Refusal {
	return refuse(rule, format, args...)
}

// ParseApproval reads the message of an approval in its one form (A2).
// idLength is the length of an id in the repository's object format.
func ParseApproval(message []byte, idLength int) (Statement, Signature, error) {
	var st Statement
	var sig Signature
	fail := func(format string, args ...any) (Statement, Signature, error) {
		return st, sig, notApproval("A2", format, args...)
	}
	if bytes.IndexByte(message, '\r') >= 0 {
		return fail("the message holds a carriage return")
	}
	text := string(message)
	next := func(prefix string) (string, bool) {
		if !strings.HasPrefix(text, prefix) {
			return "", false
		}
		end := strings.IndexByte(text, '\n')
		if end < 0 {
			return "", false
		}
		value := text[len(prefix):end]
		text = text[end+1:]
		return value, true
	}
	isID := func(s string) bool { return len(s) == idLength && isHex(s) }

	subject, ok := next("Approve ")
	if !ok || !isID(subject) {
		return fail("the subject is not Approve and a full id")
	}
	if blank, ok := next(""); !ok || blank != "" {
		return fail("no empty line follows the subject")
	}
	if st.Approves, ok = next("Approves: "); !ok || !isID(st.Approves) {
		return fail("Approves is missing or names no full id")
	}
	if st.Approves != subject {
		return fail("the subject and Approves name different ids")
	}
	if st.Target, ok = next("Target: "); !ok || !isID(st.Target) {
		return fail("Target is missing or names no full id")
	}
	for {
		role, ok := next("Role: ")
		if !ok {
			break
		}
		if !IsRoleName(role) {
			return fail("%q is no role name", role)
		}
		if n := len(st.Roles); n > 0 && st.Roles[n-1] >= role {
			return fail("the roles do not stand in ascending order, each once")
		}
		st.Roles = append(st.Roles, role)
	}
	if len(st.Roles) == 0 {
		return fail("Role is missing")
	}
	if st.Check, ok = next("Check: "); !ok || st.Check != "pass" && st.Check != "none" {
		return fail("Check is missing or neither pass nor none")
	}
	if st.Approver, ok = next("Approver: "); !ok || !IsPrincipal(st.Approver) {
		return fail("Approver is missing or has not the form of a principal")
	}
	if blank, ok := next(""); !ok || blank != "" {
		return fail("no empty line follows the trailers")
	}
	if !strings.HasPrefix(text, armourBegin) || !strings.HasSuffix(text, armourEnd) || len(text) < len(armourBegin)+len(armourEnd) {
		return fail("the signature does not stand in its armour at the end of the message")
	}
	body := text[len(armourBegin) : len(text)-len(armourEnd)]
	if body == "" || !strings.HasSuffix(body, "\n") {
		return fail("the armour holds no signature")
	}
	lines := strings.Split(strings.TrimSuffix(body, "\n"), "\n")
	for i, line := range lines {
		if len(line) == 0 || len(line) > 70 || len(line) != 70 && i != len(lines)-1 {
			return fail("the armour does not stand in lines of 70 characters")
		}
	}
	blob, err := base64.StdEncoding.Strict().DecodeString(strings.Join(lines, ""))
	if err != nil {
		return fail("the armour is not canonical base64")
	}
	sig, err = parseSignature(blob)
	if err != nil {
		return fail("%v", err)
	}
	sig.Armour = []byte(text)
	return st, sig, nil
}

// parseSignature reads the fields inside the armour and holds them to
// their one form (A2, O18).
func parseSignature(blob []byte) (Signature, error) {
	var sig Signature
	w := &wire{rest: blob}
	if string(w.bytes(6)) != "SSHSIG" || w.uint32() != 1 {
		return sig, fmt.Errorf("the signature is not of the version 1")
	}
	keyBlob := w.string()
	sig.Namespace = string(w.string())
	reserved := w.string()
	sig.Hash = string(w.string())
	value := w.string()
	if !w.done() {
		return sig, fmt.Errorf("the signature has another form or bytes after its end")
	}
	key, err := ParsePublicKey(keyBlob)
	if err != nil {
		return sig, fmt.Errorf("the signature holds %w", err)
	}
	sig.Key = key
	if sig.Namespace != ApprovalNamespace {
		return sig, fmt.Errorf("the signature is of the namespace %q", sig.Namespace)
	}
	if len(reserved) != 0 {
		return sig, fmt.Errorf("the field reserved of the signature is not empty")
	}
	if sig.Hash != "sha512" {
		return sig, fmt.Errorf("the signature uses the hash %q", sig.Hash)
	}
	v := &wire{rest: value}
	if string(v.string()) != key.Type {
		return sig, fmt.Errorf("the value of the signature is not of the type of its key")
	}
	sig.Value = v.string()
	if key.SecurityKey() {
		if flags := v.bytes(1); flags != nil {
			sig.Flags = flags[0]
		}
		sig.Counter = v.uint32()
	}
	if !v.done() {
		return sig, fmt.Errorf("the value of the signature has another form or bytes after its end")
	}
	switch key.Type {
	case KeyEd25519, KeyEd25519SK:
		if len(sig.Value) != 64 {
			return sig, fmt.Errorf("the value of the signature has not 64 bytes")
		}
	default:
		n := &wire{rest: sig.Value}
		r, s := n.string(), n.string()
		if !n.done() || !shortestNumber(r) || !shortestNumber(s) {
			return sig, fmt.Errorf("a number of the signature does not stand in its shortest form")
		}
	}
	return sig, nil
}

// shortestNumber says whether b is a positive number in the shortest
// form of OpenSSH's encoding: no byte more than needed, and a zero
// byte in front only where the next byte has its highest bit set.
func shortestNumber(b []byte) bool {
	if len(b) == 0 || b[0]&0x80 != 0 {
		return false
	}
	if b[0] == 0 {
		return len(b) > 1 && b[1]&0x80 != 0
	}
	return true
}

// approvalHeaders are the headers of an approval commit, in order (A1).
var approvalHeaders = []string{"tree", "parent", "author", "committer"}

// hasApprovalHeaders says whether the commit has exactly the headers
// of an approval (A1).
func (c *Commit) hasApprovalHeaders() bool {
	if len(c.headers) != len(approvalHeaders) {
		return false
	}
	for i, name := range approvalHeaders {
		if c.headers[i] != name {
			return false
		}
	}
	return true
}
