package core

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

// Repository is the port through which the judge reads a history. An
// adapter reads the objects as they are (L6).
type Repository interface {
	// Refused names why the repository cannot be judged, such as
	// grafts or a shallow clone, or returns an empty string.
	Refused() (string, error)
	// IDLength is the length of an id in the object format.
	IDLength() (int, error)
	// Ref returns the id a full ref name stands for, read exactly.
	Ref(name string) (id string, found bool, err error)
	// Object returns the kind and the bytes of an object.
	Object(id string) (kind string, data []byte, found bool, err error)
	// Strict returns what the strict checks of the installed Git say
	// against an object, or an empty string.
	Strict(kind string, data []byte) (string, error)
}

// Verifier is the port that verifies the signature of an approval
// over the signed bytes.
type Verifier interface {
	Verify(sig Signature, signed []byte) (bool, error)
	// Usable says whether any signature can verify under the key: a
	// point of its curve, and of prime order where the curve has
	// others (P7).
	Usable(key PublicKey) bool
}

// Entry is one entry of a tree.
type Entry struct {
	Mode string
	ID   string
}

const modeDirectory = "40000"

// Directory says whether the entry is a directory; every other entry
// is a leaf (P1).
func (e Entry) Directory() bool { return e.Mode == modeDirectory }

// Regular says whether the entry is a regular file.
func (e Entry) Regular() bool { return e.Mode == "100644" || e.Mode == "100755" }

type namedEntry struct {
	Name string
	Entry
}

// Change is one path of a change with its entry on both sides; nil
// where the side holds no leaf at the path (P1).
type Change struct {
	Old, New *Entry
}

// store reads and keeps the objects of one run.
type store struct {
	repo     Repository
	idLength int
	commits  map[string]*Commit
	trees    map[string]readTree
	odd      map[string]oddness
	gens     map[string]int // commit id -> the longest way down to a root
	// standings keeps how the two entries of a configuration stand to
	// the search for the root.
	standings map[string]standing
	// held keeps for a top tree whether it holds the rule file: many
	// commits of a history hold the same one.
	held map[string]heldRuleFile
}

// heldRuleFile is what holdsRuleFile found in a top tree.
type heldRuleFile struct {
	holds   bool
	unclear string
}

func newStore(repo Repository) (*store, error) {
	n, err := repo.IDLength()
	if err != nil {
		return nil, err
	}
	return &store{
		repo: repo, idLength: n,
		commits:   map[string]*Commit{},
		trees:     map[string]readTree{},
		odd:       map[string]oddness{},
		gens:      map[string]int{},
		standings: map[string]standing{},
		held:      map[string]heldRuleFile{},
	}, nil
}

func (s *store) object(id, kind string) ([]byte, error) {
	got, data, found, err := s.repo.Object(id)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf("the repository lacks the object %s", id)
	}
	if got != kind {
		return nil, fmt.Errorf("%s is a %s, not a %s", id, got, kind)
	}
	return data, nil
}

func (s *store) commit(id string) (*Commit, error) {
	if c, ok := s.commits[id]; ok {
		return c, nil
	}
	raw, err := s.object(id, "commit")
	if err != nil {
		return nil, err
	}
	c, err := ParseCommit(id, raw)
	if err != nil {
		return nil, err
	}
	for _, named := range append([]string{c.Tree}, c.Parents...) {
		if len(named) != s.idLength {
			// Git reads an id of the repository's object format alone.
			return nil, fmt.Errorf("the commit %s names %s, which is no id of this repository, and Git reads no commit", id, named)
		}
	}
	// The run keeps no message: a long history has as many of them as
	// commits, and the judge asks for few (message).
	c.Message = nil
	s.commits[id] = c
	return c, nil
}

// message reads the message of a commit again from its object.
func (s *store) message(id string) ([]byte, error) {
	raw, err := s.object(id, "commit")
	if err != nil {
		return nil, err
	}
	c, err := ParseCommit(id, raw)
	if err != nil {
		return nil, err
	}
	return c.Message, nil
}

// generation returns the length of the longest way from a commit down
// to a commit without parents. Every ancestor of a commit has a lower
// generation.
func (s *store) generation(id string) (int, error) {
	if g, ok := s.gens[id]; ok {
		return g, nil
	}
	stack := []string{id}
	for len(stack) > 0 {
		top := stack[len(stack)-1]
		if _, ok := s.gens[top]; ok {
			stack = stack[:len(stack)-1]
			continue
		}
		c, err := s.commit(top)
		if err != nil {
			return 0, err
		}
		g, ready := 0, true
		for _, p := range c.Parents {
			pg, ok := s.gens[p]
			if !ok {
				stack = append(stack, p)
				ready = false
			} else if pg+1 > g {
				g = pg + 1
			}
		}
		if ready {
			s.gens[top] = g
			stack = stack[:len(stack)-1]
		}
	}
	return s.gens[id], nil
}

// tree returns the entries of a tree; the id "" is a tree without
// entries.
func (s *store) tree(id string) ([]namedEntry, error) {
	if id == "" {
		return nil, nil
	}
	entries, _, err := s.readTree(id)
	return entries, err
}

// readTree is a tree object as the run read it once.
type readTree struct {
	entries []namedEntry
	problem string
}

// readTree reads the entries of a tree object. Where the object is no
// tree or cannot be read as one, it says so and returns no entries:
// P8 refuses such a tree, and every other reader of the run takes it
// for a tree without entries.
func (s *store) readTree(id string) ([]namedEntry, string, error) {
	if t, ok := s.trees[id]; ok {
		return t.entries, t.problem, nil
	}
	entries, problem, err := s.parseTree(id)
	if err == nil {
		s.trees[id] = readTree{entries, problem}
	}
	return entries, problem, err
}

func (s *store) parseTree(id string) (entries []namedEntry, problem string, err error) {
	kind, raw, found, err := s.repo.Object(id)
	if err != nil {
		return nil, "", err
	}
	if !found {
		return nil, "", fmt.Errorf("the repository lacks the object %s", id)
	}
	if kind != "tree" {
		return nil, "is a " + kind + ", not a tree", nil
	}
	rest := raw
	for len(rest) > 0 {
		space := bytes.IndexByte(rest, ' ')
		if space < 0 {
			return nil, "cannot be read", nil
		}
		zero := bytes.IndexByte(rest[space:], 0)
		if zero < 0 || len(rest) < space+zero+1+s.idLength/2 {
			return nil, "cannot be read", nil
		}
		end := space + zero + 1 + s.idLength/2
		entries = append(entries, namedEntry{
			Name: string(rest[space+1 : space+zero]),
			Entry: Entry{
				Mode: string(rest[:space]),
				ID:   hex.EncodeToString(rest[space+zero+1 : end]),
			},
		})
		rest = rest[end:]
	}
	if problem, err := s.repo.Strict("tree", raw); err != nil {
		return nil, "", err
	} else if problem != "" {
		return entries, "fails the strict checks of Git: " + problem, nil
	}
	return entries, "", nil
}

// oddness is what P8 has against a tree or a tree below it. Readers
// disagree about the leaves of an unclear tree: it fails the strict
// checks of Git, or is no tree. The names are what P8 refuses in a
// tree that every reader reads alike.
type oddness struct {
	unclear string
	names   string
}

// oddTree says what P8 has against the tree with this id or a tree
// below it, or returns an empty string.
func (s *store) oddTree(id string) (string, error) {
	o, err := s.judgeTree(id, nil)
	if o.unclear != "" {
		return o.unclear, err
	}
	return o.names, err
}

// unclearTree says why readers disagree about the leaves of the tree
// with this id, or returns an empty string.
func (s *store) unclearTree(id string) (string, error) {
	o, err := s.judgeTree(id, nil)
	return o.unclear, err
}

// judgeTree holds a tree to P8. The path is the names of the
// directories above it; it is joined only where a text names it, so
// that a deep tree costs no more than its entries. What it keeps for
// a tree holds wherever the tree stands: that a directory has no
// entry is asked where the directory is named, since the top of a
// tree may be without entries and a directory may not.
func (s *store) judgeTree(id string, path []string) (oddness, error) {
	if o, ok := s.odd[id]; ok {
		return o, nil
	}
	here := func(name string) string { return strings.Join(append(path[:len(path):len(path)], name), "/") }
	var o oddness
	entries, problem, err := s.readTree(id)
	switch {
	case err != nil:
		return o, err
	case problem != "":
		o.unclear = fmt.Sprintf("the tree of %q %s", strings.Join(path, "/"), problem)
	}
	folded := map[string]string{}
	for _, e := range entries {
		if o.unclear != "" || o.names != "" {
			break
		}
		if !utf8.ValidString(e.Name) {
			o.names = fmt.Sprintf("the path %q is not valid UTF-8", here(e.Name))
			break
		}
		for _, c := range []byte(e.Name) {
			if c < 0x20 || c == 0x7f {
				o.names = fmt.Sprintf("the path %q holds a control byte", here(e.Name))
				break
			}
		}
		fold := foldASCII(e.Name)
		if other, ok := folded[fold]; ok && o.names == "" {
			o.names = fmt.Sprintf("the paths %q and %q differ only in the case of their letters", here(other), here(e.Name))
		}
		folded[fold] = e.Name
	}
	for _, e := range entries {
		if o.unclear != "" {
			break
		}
		if !e.Directory() {
			continue
		}
		below, err := s.judgeTree(e.ID, append(path, e.Name))
		if err != nil {
			return o, err
		}
		o.unclear = below.unclear
		if o.names == "" {
			o.names = below.names
		}
		if o.unclear == "" && o.names == "" {
			if inside, _, err := s.readTree(e.ID); err != nil {
				return o, err
			} else if len(inside) == 0 {
				o.names = fmt.Sprintf("the directory %q holds no entry", here(e.Name))
			}
		}
	}
	s.odd[id] = o
	return o, nil
}

func foldASCII(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

// diff returns the leaves in which two trees differ, entry by entry,
// without rename detection (P1).
func (s *store) diff(a, b string) (map[string]Change, error) {
	out := map[string]Change{}
	if err := s.diffInto(a, b, nil, out); err != nil {
		return nil, err
	}
	return out, nil
}

// diffInto keeps the path above it in one buffer that every level
// writes on, so that a deep tree costs no more than its entries.
func (s *store) diffInto(a, b string, prefix []byte, out map[string]Change) error {
	if a == b {
		return nil
	}
	left, err := s.tree(a)
	if err != nil {
		return err
	}
	right, err := s.tree(b)
	if err != nil {
		return err
	}
	olds := map[string]Entry{}
	for _, e := range left {
		olds[e.Name] = e.Entry
	}
	news := map[string]Entry{}
	for _, e := range right {
		news[e.Name] = e.Entry
	}
	names := map[string]bool{}
	for name := range olds {
		names[name] = true
	}
	for name := range news {
		names[name] = true
	}
	for name := range names {
		o, hasOld := olds[name]
		n, hasNew := news[name]
		if hasOld && hasNew && o == n {
			continue
		}
		oldDir, newDir := "", ""
		var c Change
		if hasOld {
			if o.Directory() {
				oldDir = o.ID
			} else {
				c.Old = &Entry{Mode: o.Mode, ID: o.ID}
			}
		}
		if hasNew {
			if n.Directory() {
				newDir = n.ID
			} else {
				c.New = &Entry{Mode: n.Mode, ID: n.ID}
			}
		}
		if c.Old != nil || c.New != nil {
			out[string(prefix)+name] = c
		}
		if oldDir != "" || newDir != "" {
			if err := s.diffInto(oldDir, newDir, append(append(prefix, name...), '/'), out); err != nil {
				return err
			}
		}
	}
	return nil
}

// entryAt returns the entry a tree holds at a path.
func (s *store) entryAt(tree, path string) (Entry, bool, error) {
	current := Entry{Mode: modeDirectory, ID: tree}
	for _, name := range strings.Split(path, "/") {
		if !current.Directory() {
			return Entry{}, false, nil
		}
		entries, err := s.tree(current.ID)
		if err != nil {
			return Entry{}, false, err
		}
		found := false
		for _, e := range entries {
			if e.Name == name {
				current, found = e.Entry, true
				break
			}
		}
		if !found {
			return Entry{}, false, nil
		}
	}
	return current, true, nil
}

// configuration reads the configuration a tree holds (section 1, P5).
func (s *store) configuration(tree string) (*Configuration, error) {
	var files [2][]byte
	for i, path := range []string{RuleFilePath, SignersPath} {
		e, found, err := s.entryAt(tree, path)
		if err != nil {
			return nil, err
		}
		if !found {
			return nil, refuse("P5", "%s is missing", path)
		}
		if !e.Regular() {
			return nil, refuse("P5", "%s is no regular file", path)
		}
		kind, data, held, err := s.repo.Object(e.ID)
		if err != nil {
			return nil, err
		}
		if !held {
			return nil, fmt.Errorf("the repository lacks the object %s", e.ID)
		}
		if kind != "blob" {
			// The entry is that of a file, and Git finds no file there.
			return nil, refuse("P5", "%s is no regular file: its entry names a %s", path, kind)
		}
		files[i] = data
	}
	return ParseConfiguration(files[0], files[1])
}

func sortedPaths(changes map[string]Change) []string {
	paths := make([]string, 0, len(changes))
	for p := range changes {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	return paths
}
