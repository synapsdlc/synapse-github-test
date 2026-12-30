// Package fixture builds the histories that the tests of verify judge
// (ADR-0005). Every history is made anew in a temporary directory,
// with throwaway keys; nothing is stored in the tree. The builder
// writes approvals by its own code and signs with ssh-keygen, so that
// a mistake of the judge cannot hide in its tests.
package fixture

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// Namespace is the namespace an approval is signed in.
const Namespace = "synapse-approval"

// Target is the target every fixture uses unless it says otherwise.
const Target = "refs/heads/main"

// Repo is a repository under construction.
type Repo struct {
	t         testing.TB
	Dir       string
	work      string            // keys and scratch files
	FirstRoot string            // the first root made
	tips      map[string]string // approval commit -> the tip it stands above
	keys      int
}

// New makes an empty repository in the object format sha1.
func New(t testing.TB) *Repo { return NewFormat(t, "sha1") }

// NewFormat makes an empty repository in the named object format.
func NewFormat(t testing.TB, format string) *Repo {
	t.Helper()
	base := t.TempDir()
	r := &Repo{t: t, Dir: filepath.Join(base, "repo"), work: filepath.Join(base, "work"), tips: map[string]string{}}
	if err := os.Mkdir(r.work, 0o700); err != nil {
		t.Fatal(err)
	}
	r.run(nil, nil, "git", "init", "-q", "--object-format="+format, "-b", "main", r.Dir)
	return r
}

var gitEnv = []string{
	"LC_ALL=C",
	"GIT_CONFIG_GLOBAL=" + os.DevNull,
	"GIT_CONFIG_NOSYSTEM=1",
}

// run runs a program and returns what it wrote; the test fails when
// the program fails.
func (r *Repo) run(stdin []byte, env []string, name string, args ...string) string {
	r.t.Helper()
	out, err := r.try(stdin, env, name, args...)
	if err != nil {
		r.t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, out)
	}
	return out
}

func (r *Repo) try(stdin []byte, env []string, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...) //nolint:gosec // G204: the fixtures run git and ssh-keygen with arguments of the tests.
	cmd.Env = append(append([]string{"PATH=" + os.Getenv("PATH"), "HOME=" + r.work, "TMPDIR=" + os.TempDir()}, gitEnv...), env...)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return string(out) + stderr.String(), err
	}
	return string(out), nil
}

// Git runs git in the repository and returns its output without the
// last line feed.
func (r *Repo) Git(args ...string) string {
	r.t.Helper()
	return strings.TrimSuffix(r.run(nil, nil, "git", append([]string{"-C", r.Dir}, args...)...), "\n")
}

// GitDir returns the path of a file in the repository's Git directory.
func (r *Repo) GitDir(name string) string { return filepath.Join(r.Dir, ".git", name) }

// --- trees ---

// Edit is one change of a tree.
type Edit struct {
	Path    string
	Mode    string // "" removes the path
	Content string
	ID      string // an object id in place of Content
}

// File writes a regular file.
func File(path, content string) Edit { return Edit{Path: path, Mode: "100644", Content: content} }

// Exec writes an executable file.
func Exec(path, content string) Edit { return Edit{Path: path, Mode: "100755", Content: content} }

// Link writes a symbolic link.
func Link(path, to string) Edit { return Edit{Path: path, Mode: "120000", Content: to} }

// Module writes a submodule that names a commit.
func Module(path, commit string) Edit { return Edit{Path: path, Mode: "160000", ID: commit} }

// Remove deletes a path.
func Remove(path string) Edit { return Edit{Path: path} }

// Blob stores content and returns its id.
func (r *Repo) Blob(content string) string {
	r.t.Helper()
	return strings.TrimSpace(r.run([]byte(content), nil, "git", "-C", r.Dir, "hash-object", "-w", "--stdin"))
}

// Tree returns the tree of base, a commit or a tree or "", with the
// edits put in place.
func (r *Repo) Tree(base string, edits ...Edit) string {
	r.t.Helper()
	index := filepath.Join(r.work, "index")
	_ = os.Remove(index) // there may be none
	env := []string{"GIT_INDEX_FILE=" + index}
	if base == "" {
		r.run(nil, env, "git", "-C", r.Dir, "read-tree", "--empty")
	} else {
		r.run(nil, env, "git", "-C", r.Dir, "read-tree", base)
	}
	var info bytes.Buffer
	zero := strings.Repeat("0", r.IDLength())
	for _, e := range edits {
		id := e.ID
		switch {
		case e.Mode == "":
			id = zero
			fmt.Fprintf(&info, "0 %s\t%s\x00", id, e.Path)
			continue
		case id == "":
			id = r.Blob(e.Content)
		}
		fmt.Fprintf(&info, "%s %s\t%s\x00", e.Mode, id, e.Path)
	}
	if info.Len() > 0 {
		r.run(info.Bytes(), env, "git", "-C", r.Dir, "update-index", "-z", "--index-info")
	}
	return strings.TrimSpace(r.run(nil, env, "git", "-C", r.Dir, "write-tree"))
}

// RawEntry is one entry of a tree written byte by byte.
type RawEntry struct {
	Mode, Name, ID string
}

// RawTree writes a tree exactly as given, also one that Git refuses.
func (r *Repo) RawTree(entries ...RawEntry) string {
	r.t.Helper()
	var raw bytes.Buffer
	for _, e := range entries {
		id, err := hexDecode(e.ID)
		if err != nil {
			r.t.Fatal(err)
		}
		fmt.Fprintf(&raw, "%s %s\x00", e.Mode, e.Name)
		raw.Write(id)
	}
	return r.object("tree", raw.Bytes())
}

// TreeWith returns the top tree of a commit or tree with more
// entries, written byte by byte in Git's order: also an entry that
// Git would not write.
func (r *Repo) TreeWith(base string, more ...RawEntry) string {
	r.t.Helper()
	var entries []RawEntry
	for name, meta := range r.Entries(base) {
		mode, id, _ := strings.Cut(meta, " ")
		entries = append(entries, RawEntry{Mode: strings.TrimPrefix(mode, "0"), Name: name, ID: id})
	}
	entries = append(entries, more...)
	key := func(e RawEntry) string {
		if strings.TrimPrefix(e.Mode, "0") == "40000" {
			return e.Name + "/"
		}
		return e.Name
	}
	sort.Slice(entries, func(i, k int) bool { return key(entries[i]) < key(entries[k]) })
	return r.RawTree(entries...)
}

func hexDecode(s string) ([]byte, error) { return hex.DecodeString(s) }

// Entries returns the entries of the tree of a commit or tree, as
// git ls-tree names them: path -> "mode id".
func (r *Repo) Entries(treeish string) map[string]string {
	r.t.Helper()
	out := map[string]string{}
	for _, line := range strings.Split(strings.TrimSuffix(r.run(nil, nil, "git", "-C", r.Dir, "ls-tree", "-z", treeish), "\x00"), "\x00") {
		if line == "" {
			continue
		}
		meta, path, _ := strings.Cut(line, "\t")
		fields := strings.Fields(meta)
		out[path] = fields[0] + " " + fields[2]
	}
	return out
}

// object writes an object without Git's checks.
func (r *Repo) object(kind string, raw []byte) string {
	r.t.Helper()
	if raw == nil {
		raw = []byte{}
	}
	return strings.TrimSpace(r.run(raw, nil, "git", "-C", r.Dir, "hash-object", "-t", kind, "-w", "--literally", "--stdin"))
}

// IDLength returns the length of an id of the repository.
func (r *Repo) IDLength() int {
	if r.Git("rev-parse", "--show-object-format") == "sha256" {
		return 64
	}
	return 40
}

// --- commits ---

const person = "Tester <tester@example.org> 1798372800 +0000"

// Headers returns the header lines of a commit with this tree and
// these parents.
func Headers(tree string, parents ...string) []string {
	lines := []string{"tree " + tree}
	for _, p := range parents {
		lines = append(lines, "parent "+p)
	}
	return append(lines, "author "+person, "committer "+person)
}

// RawCommit writes a commit from its header lines and its message,
// exactly as given.
func (r *Repo) RawCommit(headers []string, message string) string {
	r.t.Helper()
	return r.object("commit", []byte(strings.Join(headers, "\n")+"\n\n"+message))
}

// RawTag writes a tag object from its header lines and its message,
// exactly as given.
func (r *Repo) RawTag(headers []string, message string) string {
	r.t.Helper()
	return r.object("tag", []byte(strings.Join(headers, "\n")+"\n\n"+message))
}

// BareCommit writes a commit that is its header lines alone, without
// the empty line before a message.
func (r *Repo) BareCommit(headers []string) string {
	r.t.Helper()
	return r.object("commit", []byte(strings.Join(headers, "\n")+"\n"))
}

// Root writes a commit without parents that holds the edits.
func (r *Repo) Root(edits ...Edit) string {
	r.t.Helper()
	id := r.RawCommit(Headers(r.Tree("", edits...)), "Found the line\n")
	if r.FirstRoot == "" {
		r.FirstRoot = id
	}
	return id
}

// Commit writes a commit on parent that changes its tree by the edits.
func (r *Repo) Commit(parent string, edits ...Edit) string {
	r.t.Helper()
	r.keys++
	return r.RawCommit(Headers(r.Tree(parent, edits...), parent), fmt.Sprintf("Change %d\n", r.keys))
}

// TreeOf returns the tree of a commit.
func (r *Repo) TreeOf(commit string) string {
	r.t.Helper()
	return r.Git("rev-parse", commit+"^{tree}")
}

// Merge writes a merge of second into first with the tree that Git's
// own merge gives.
func (r *Repo) Merge(first, second string) string {
	r.t.Helper()
	tree := strings.TrimSpace(r.run(nil, nil, "git", "-C", r.Dir, "merge-tree", "--write-tree", first, second))
	return r.MergeTree(first, second, tree)
}

// MergeTree writes a merge of second into first with the given tree.
func (r *Repo) MergeTree(first, second, tree string) string {
	r.t.Helper()
	return r.RawCommit(Headers(tree, first, second), "Merge\n")
}

// Tip returns the tip below the approvals this builder wrote on top
// of a commit.
func (r *Repo) Tip(commit string) string {
	if tip, ok := r.tips[commit]; ok {
		return tip
	}
	return commit
}

// SetTarget moves the target to a commit.
func (r *Repo) SetTarget(commit string) { r.SetRef(Target, commit) }

// SetRef moves a ref to an object.
func (r *Repo) SetRef(name, id string) {
	r.t.Helper()
	r.Git("update-ref", name, id)
}

// --- what the clone keeps ---

// Keep sets what the clone keeps under a key, any number of values.
func (r *Repo) Keep(key string, values ...string) {
	r.t.Helper()
	_, _ = r.try(nil, nil, "git", "-C", r.Dir, "config", "--local", "--unset-all", key) // the key may be unset
	for _, v := range values {
		r.Git("config", "--local", "--add", key, v)
	}
}

// Kept returns the values the clone keeps under a key.
func (r *Repo) Kept(key string) []string {
	out, err := r.try(nil, nil, "git", "-C", r.Dir, "config", "--local", "--get-all", key)
	if err != nil || strings.TrimSpace(out) == "" {
		return nil
	}
	return strings.Split(strings.TrimSpace(out), "\n")
}

// HeadKey is the key of the kept head of a target.
func HeadKey(target string) string { return "synapse." + target + ".head" }

// Lock holds the lock of the clone's configuration file, which makes
// it unwritable, and returns what releases it.
func (r *Repo) Lock() func() {
	r.t.Helper()
	lock := r.GitDir("config.lock")
	if err := os.WriteFile(lock, nil, 0o600); err != nil {
		r.t.Fatal(err)
	}
	return func() {
		if err := os.Remove(lock); err != nil {
			r.t.Error(err)
		}
	}
}

// --- people and keys ---

// Key is a throwaway key.
type Key struct {
	Type string
	Blob []byte // the public key in OpenSSH's encoding
	file string // the private key, for ssh-keygen
	ed   ed25519.PrivateKey
	ec   *ecdsa.PrivateKey
	// Namespaces is written as the option of the key's line of the
	// signers where it is not empty.
	Namespaces string
}

// Person is a principal with keys.
type Person struct {
	Name string
	Keys []*Key
}

// Person makes a principal with one key of the type ssh-ed25519.
func (r *Repo) Person(name string) *Person {
	r.t.Helper()
	return &Person{Name: name, Keys: []*Key{r.Key("ssh-ed25519")}}
}

// Key makes a key of one of the four types. The keys of the sk types
// are made in software: their signatures are what a security key
// writes.
func (r *Repo) Key(kind string) *Key {
	r.t.Helper()
	r.keys++
	k := &Key{Type: kind}
	switch kind {
	case "ssh-ed25519", "ecdsa-sha2-nistp256", "ssh-rsa":
		k.file = filepath.Join(r.work, fmt.Sprintf("key%d", r.keys))
		short := map[string]string{"ssh-ed25519": "ed25519", "ecdsa-sha2-nistp256": "ecdsa", "ssh-rsa": "rsa"}[kind]
		r.run(nil, nil, "ssh-keygen", "-q", "-t", short, "-N", "", "-C", "", "-f", k.file)
		pub, err := os.ReadFile(k.file + ".pub")
		if err != nil {
			r.t.Fatal(err)
		}
		blob, err := base64.StdEncoding.DecodeString(strings.Fields(string(pub))[1])
		if err != nil {
			r.t.Fatal(err)
		}
		k.Blob = blob
	case "sk-ssh-ed25519@openssh.com":
		pub, private, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			r.t.Fatal(err)
		}
		k.ed = private
		k.Blob = Pack([]byte(kind), pub, []byte("ssh:"))
	case "sk-ecdsa-sha2-nistp256@openssh.com":
		private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			r.t.Fatal(err)
		}
		point, err := private.PublicKey.Bytes()
		if err != nil {
			r.t.Fatal(err)
		}
		k.ec = private
		k.Blob = Pack([]byte(kind), []byte("nistp256"), point, []byte("ssh:"))
	default:
		r.t.Fatalf("no key of the type %s", kind)
	}
	return k
}

// Line returns the key as a line of the signers names it.
func (k *Key) Line() string { return k.Type + " " + base64.StdEncoding.EncodeToString(k.Blob) }

// Pack joins fields in OpenSSH's encoding, each with its length.
func Pack(fields ...[]byte) []byte {
	var out []byte
	for _, f := range fields {
		out = binary.BigEndian.AppendUint32(out, uint32(len(f))) //nolint:gosec // G115: a field of a fixture.
		out = append(out, f...)
	}
	return out
}

// Unpack splits bytes into their length-prefixed fields.
func Unpack(b []byte) [][]byte {
	var fields [][]byte
	for len(b) >= 4 {
		n := int(binary.BigEndian.Uint32(b))
		if len(b)-4 < n {
			break
		}
		fields = append(fields, b[4:4+n])
		b = b[4+n:]
	}
	return fields
}

// --- the configuration ---

// Rule maps patterns to roles.
type Rule struct {
	Paths []string
	Roles []string
}

// Config describes a rule file and the signers beside it.
type Config struct {
	Check   []string            // make check where empty
	Default []string            // maintainer where empty
	Roles   map[string][]string // role -> principals
	Rules   []Rule
	People  []*Person // one line of the signers per key
}

// RuleFile returns the rule file.
func (c Config) RuleFile() string {
	list := func(values []string) string {
		quoted := make([]string, len(values))
		for i, v := range values {
			quoted[i] = `"` + v + `"`
		}
		return "[" + strings.Join(quoted, ", ") + "]"
	}
	check, def := c.Check, c.Default
	if len(check) == 0 {
		check = []string{"make", "check"}
	}
	if len(def) == 0 {
		def = []string{"maintainer"}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "synapse = 1\n\ncheck = %s\n\ndefault = %s\n\n[roles]\n", list(check), list(def))
	roles := make([]string, 0, len(c.Roles))
	for role := range c.Roles {
		roles = append(roles, role)
	}
	sort.Strings(roles)
	for _, role := range roles {
		fmt.Fprintf(&b, "%s = %s\n", role, list(c.Roles[role]))
	}
	for _, rule := range c.Rules {
		fmt.Fprintf(&b, "\n[[rule]]\npaths = %s\nroles = %s\n", list(rule.Paths), list(rule.Roles))
	}
	return b.String()
}

// SignersFile returns the signers.
func (c Config) SignersFile() string {
	var b strings.Builder
	for _, p := range c.People {
		for _, k := range p.Keys {
			b.WriteString(p.Name + " ")
			if k.Namespaces != "" {
				b.WriteString(`namespaces="` + k.Namespaces + `" `)
			}
			b.WriteString(k.Line() + "\n")
		}
	}
	return b.String()
}

// Edits returns the two files of the configuration.
func (c Config) Edits() []Edit {
	return []Edit{
		File(".synapse/rules.toml", c.RuleFile()),
		File(".synapse/allowed_signers", c.SignersFile()),
	}
}

// --- signatures ---

// Sig is a signature as its armour holds it.
type Sig struct {
	Version   uint32
	Key       []byte
	Namespace string
	Reserved  []byte
	Hash      string
	Value     []byte // the type and the signature, and of an sk key its flags and counter
}

// Blob returns the bytes inside the armour.
func (s Sig) Blob() []byte {
	out := []byte("SSHSIG")
	out = binary.BigEndian.AppendUint32(out, s.Version)
	return append(out, Pack(s.Key, []byte(s.Namespace), s.Reserved, []byte(s.Hash), s.Value)...)
}

// Armour returns the bytes in base64 between the two lines, in lines
// of the given width.
func Armour(blob []byte, width int) string {
	text := base64.StdEncoding.EncodeToString(blob)
	var b strings.Builder
	b.WriteString("-----BEGIN SSH SIGNATURE-----\n")
	for len(text) > width {
		b.WriteString(text[:width] + "\n")
		text = text[width:]
	}
	b.WriteString(text + "\n-----END SSH SIGNATURE-----\n")
	return b.String()
}

// Sign signs the message with the key in the namespace. Flags are the
// flags of an sk key; 1 states that the user was present.
func (r *Repo) Sign(k *Key, namespace string, message []byte, flags byte) Sig {
	r.t.Helper()
	if k.file != "" {
		armour := r.run(message, []string{"SSH_AUTH_SOCK="}, "ssh-keygen", "-Y", "sign", "-f", k.file, "-n", namespace)
		lines := strings.Split(strings.TrimSpace(armour), "\n")
		blob, err := base64.StdEncoding.DecodeString(strings.Join(lines[1:len(lines)-1], ""))
		if err != nil || len(blob) < 10 {
			r.t.Fatalf("ssh-keygen wrote no signature: %v", err)
		}
		f := Unpack(blob[10:])
		return Sig{Version: binary.BigEndian.Uint32(blob[6:10]), Key: f[0], Namespace: string(f[1]), Reserved: f[2], Hash: string(f[3]), Value: f[4]}
	}
	digest := sha512.Sum512(message)
	signed := append([]byte("SSHSIG"), Pack([]byte(namespace), nil, []byte("sha512"), digest[:])...)
	application := sha256.Sum256([]byte("ssh:"))
	inner := sha256.Sum256(signed)
	const counter = 7
	data := append(application[:], flags)
	data = binary.BigEndian.AppendUint32(data, counter)
	data = append(data, inner[:]...)
	var value []byte
	if k.ed != nil {
		value = ed25519.Sign(k.ed, data)
	} else {
		hash := sha256.Sum256(data)
		rr, ss, err := ecdsa.Sign(rand.Reader, k.ec, hash[:])
		if err != nil {
			r.t.Fatal(err)
		}
		value = Pack(Number(rr.Bytes()), Number(ss.Bytes()))
	}
	tail := append([]byte{flags}, binary.BigEndian.AppendUint32(nil, counter)...)
	return Sig{Version: 1, Key: k.Blob, Namespace: namespace, Hash: "sha512", Value: append(Pack([]byte(k.Type), value), tail...)}
}

// Number returns a positive number in the shortest form of OpenSSH's
// encoding.
func Number(b []byte) []byte {
	for len(b) > 0 && b[0] == 0 {
		b = b[1:]
	}
	if len(b) > 0 && b[0]&0x80 != 0 {
		return append([]byte{0}, b...)
	}
	return b
}

// --- approvals ---

// Approval describes an approval commit. The zero value of every
// field but By and Roles gives the form of the rules; the other
// fields are for the histories that break a rule.
type Approval struct {
	By    *Person
	Key   *Key     // the first key of By where nil
	Roles []string // in the order given
	Check string   // pass where empty

	Target string // the commit the approval names as its target
	Tip    string // the tip below the commit it stands on, where empty
	Root   string // the first root of the repository where empty

	Namespace string                    // of the signing
	Flags     *byte                     // of an sk key; user present where nil
	Signed    func(bytes []byte) []byte // changes the bytes that are signed
	Sig       func(sig *Sig)            // changes the signature before it is armoured
	Width     int                       // of the armour's lines, 70 where 0
	Armour    func(armour string) string
	Message   func(message string) string
	Headers   func(headers []string) []string
	Tree      string // another tree than the parent's
}

// Statement returns the bytes an approval signs.
func Statement(root, tip, target string, roles []string, check, approver string) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "synapse-approval 1\nroot %s\napproves %s\ntarget %s\n", root, tip, target)
	for _, role := range roles {
		fmt.Fprintf(&b, "role %s\n", role)
	}
	fmt.Fprintf(&b, "check %s\napprover %s\n", check, approver)
	return []byte(b.String())
}

// Approve writes an approval commit on top of a commit of the branch.
func (r *Repo) Approve(on string, a Approval) string {
	r.t.Helper()
	tip, root, check, key, namespace, width := a.Tip, a.Root, a.Check, a.Key, a.Namespace, a.Width
	if tip == "" {
		tip = r.Tip(on)
	}
	if root == "" {
		root = r.FirstRoot
	}
	if check == "" {
		check = "pass"
	}
	if key == nil {
		key = a.By.Keys[0]
	}
	if namespace == "" {
		namespace = Namespace
	}
	if width == 0 {
		width = 70
	}
	flags := byte(1)
	if a.Flags != nil {
		flags = *a.Flags
	}
	signed := Statement(root, tip, a.Target, a.Roles, check, a.By.Name)
	if a.Signed != nil {
		signed = a.Signed(signed)
	}
	sig := r.Sign(key, namespace, signed, flags)
	if a.Sig != nil {
		a.Sig(&sig)
	}
	armour := Armour(sig.Blob(), width)
	if a.Armour != nil {
		armour = a.Armour(armour)
	}
	var m strings.Builder
	fmt.Fprintf(&m, "Approve %s\n\nApproves: %s\nTarget: %s\n", tip, tip, a.Target)
	for _, role := range a.Roles {
		fmt.Fprintf(&m, "Role: %s\n", role)
	}
	fmt.Fprintf(&m, "Check: %s\nApprover: %s\n\n%s", check, a.By.Name, armour)
	message := m.String()
	if a.Message != nil {
		message = a.Message(message)
	}
	tree := a.Tree
	if tree == "" {
		tree = r.TreeOf(on)
	}
	headers := Headers(tree, on)
	if a.Headers != nil {
		headers = a.Headers(headers)
	}
	id := r.RawCommit(headers, message)
	r.tips[id] = r.Tip(on)
	return id
}

// File returns the path of the private key, for a command that signs
// with it; its public key stands beside it with the ending .pub.
func (k *Key) File() string { return k.file }
