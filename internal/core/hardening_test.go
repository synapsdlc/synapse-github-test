package core

import (
	"crypto/ed25519"
	"crypto/sha1" //nolint:gosec // G505: the ids of Git's objects are SHA-1.
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/rand"
	"strings"
	"testing"
	"time"
)

// What increment 2 left open (plan, increment 2a), in the parts of the
// core.

// A commit that is headers alone has an empty message, as Git reads
// it, and no other reader has to agree.
func TestACommitOfHeadersAloneIsRead(t *testing.T) {
	id := strings.Repeat("1", 40)
	a, b := strings.Repeat("a", 40), strings.Repeat("b", 40)
	who := "author A <a@example.org> 1 +0000\ncommitter A <a@example.org> 1 +0000"
	for name, raw := range map[string]string{
		"headers alone":          "tree " + a + "\nparent " + b + "\n" + who + "\n",
		"a tree and one byte":    "tree " + a + "\nx",
		"a last line without LF": "tree " + a + "\nparent " + b + "\n" + who,
	} {
		c, err := ParseCommit(id, []byte(raw))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if c.Tree != a || len(c.Message) != 0 {
			t.Errorf("%s: tree %s, message %q", name, c.Tree, c.Message)
		}
		if c.Odd == "" {
			t.Errorf("%s: read as a commit that every reader reads alike", name)
		}
	}
	// Git needs the line feed after the tree and after a parent, and
	// a byte after it: a commit that ends there is none to Git.
	for name, raw := range map[string]string{
		"a tree without LF":      "tree " + a,
		"a parent without LF":    "tree " + a + "\nparent " + b,
		"nothing":                "",
		"a tree alone":           "tree " + a + "\n",
		"a tree and a parent":    "tree " + a + "\nparent " + b + "\n",
		"a tree and two parents": "tree " + a + "\nparent " + b + "\nparent " + a + "\n",
		"a second parent, no LF": "tree " + a + "\nparent " + b + "\nparent " + a,
	} {
		if _, err := ParseCommit(id, []byte(raw)); err == nil {
			t.Errorf("%s: read as a commit", name)
		}
	}
	// With the empty line, an empty message is nothing odd.
	c, err := ParseCommit(id, []byte("tree "+a+"\n"+who+"\n\n"))
	if err != nil || c.Odd != "" {
		t.Errorf("an empty message after the empty line: %v, odd %q", err, c.Odd)
	}
}

// --- a history in memory ---

// memory is a repository of objects that the test writes, with the
// ids Git would give them.
type memory struct {
	objects map[string][2]string // id -> kind, bytes
	head    string
	tree    string // the tree every commit holds
	count   int
}

func (m *memory) Refused() (string, error) { return "", nil }
func (m *memory) IDLength() (int, error)   { return 40, nil }
func (m *memory) Ref(string) (string, bool, error) {
	return m.head, m.head != "", nil
}
func (m *memory) Object(id string) (string, []byte, bool, error) {
	o, ok := m.objects[id]
	return o[0], []byte(o[1]), ok, nil
}
func (m *memory) Strict(string, []byte) (string, error) { return "", nil }

func (m *memory) put(kind, data string) string {
	sum := sha1.Sum([]byte(fmt.Sprintf("%s %d\x00%s", kind, len(data), data))) //nolint:gosec // G401: the id Git gives the object.
	id := hex.EncodeToString(sum[:])
	m.objects[id] = [2]string{kind, data}
	return id
}

func entry(mode, name, id string) string {
	raw, _ := hex.DecodeString(id)
	return mode + " " + name + "\x00" + string(raw)
}

// newMemory makes a repository whose one tree holds a configuration
// in which alice alone holds the role maintainer.
func newMemory(t *testing.T) *memory {
	t.Helper()
	public, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	blob := binary.BigEndian.AppendUint32(nil, 11)
	blob = append(blob, "ssh-ed25519"...)
	blob = binary.BigEndian.AppendUint32(blob, 32)
	blob = append(blob, public...)
	m := &memory{objects: map[string][2]string{}}
	signers := m.put("blob", "alice@example.org ssh-ed25519 "+base64.StdEncoding.EncodeToString(blob)+"\n")
	rules := m.put("blob", "synapse = 1\ncheck = [\"true\"]\ndefault = [\"maintainer\"]\n\n[roles]\nmaintainer = [\"alice@example.org\"]\n")
	dir := m.put("tree", entry("100644", "allowed_signers", signers)+entry("100644", "rules.toml", rules))
	m.tree = m.put("tree", entry("40000", ".synapse", dir))
	return m
}

// commit writes a commit that no other equals.
func (m *memory) commit(parents ...string) string {
	m.count++
	var b strings.Builder
	b.WriteString("tree " + m.tree + "\n")
	for _, p := range parents {
		b.WriteString("parent " + p + "\n")
	}
	fmt.Fprintf(&b, "author A <a@example.org> 1 +0000\ncommitter A <a@example.org> 1 +0000\n\ncommit %d\n", m.count)
	return m.put("commit", b.String())
}

// nobody verifies no signature.
type nobody struct{}

func (nobody) Verify(Signature, []byte) (bool, error) { return false, nil }
func (nobody) Usable(PublicKey) bool                  { return true }

func (m *memory) judge(t *testing.T, head string) *Report {
	t.Helper()
	m.head = head
	rep, err := Judge(m, nobody{}, Query{Target: "refs/heads/main"})
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Commits[0].Valid {
		t.Fatalf("the root is invalid: %v", rep.Commits[0].Reasons)
	}
	return rep
}

// baseOf returns the base the report names for a commit of the line,
// or the text of its reason by M3.
func baseOf(rep *Report, id string) string {
	for _, c := range rep.Commits {
		if c.ID != id {
			continue
		}
		for _, r := range c.Reasons {
			if r.Rule == "M3" {
				return r.Text
			}
		}
		return c.Base
	}
	return "not on the line"
}

const severalBases = "the tip and the first parent have more than one merge base"

// The base of a tip with several ancestors on the side of the line,
// on the line and off it.
func TestTheMergeBaseAmongSeveralAncestors(t *testing.T) {
	t.Run("the first parent reaches a commit off the line", func(t *testing.T) {
		m := newMemory(t)
		root := m.commit()
		a := m.commit(root)
		l1 := m.commit(root, a)
		l2 := m.commit(l1, m.commit(a, l1))
		if got := baseOf(m.judge(t, l2), l2); got != l1 {
			t.Errorf("the base is %s, expected the first parent %s", got, l1)
		}
	})
	t.Run("a commit off the line reaches one on it", func(t *testing.T) {
		m := newMemory(t)
		root := m.commit()
		l1 := m.commit(root, m.commit(root))
		a := m.commit(l1)
		l2 := m.commit(l1, a)
		l3 := m.commit(l2, m.commit(l1, root, a))
		if got := baseOf(m.judge(t, l3), l3); got != a {
			t.Errorf("the base is %s, expected %s", got, a)
		}
	})
	t.Run("a commit off the line reaches another", func(t *testing.T) {
		m := newMemory(t)
		root := m.commit()
		a := m.commit(root)
		a2 := m.commit(a)
		l1 := m.commit(root, a2)
		l2 := m.commit(l1, m.commit(a, a2))
		if got := baseOf(m.judge(t, l2), l2); got != a2 {
			t.Errorf("the base is %s, expected %s", got, a2)
		}
	})
	t.Run("two commits off the line", func(t *testing.T) {
		m := newMemory(t)
		root := m.commit()
		a, b := m.commit(root), m.commit(root)
		l1 := m.commit(root, a)
		l2 := m.commit(l1, b)
		l3 := m.commit(l2, m.commit(a, b))
		if got := baseOf(m.judge(t, l3), l3); got != severalBases {
			t.Errorf("the base is %s, expected none: two commits reach each other not", got)
		}
	})
	t.Run("a commit off the line that came later and one on the line", func(t *testing.T) {
		m := newMemory(t)
		root := m.commit()
		l1 := m.commit(root, m.commit(root))
		a := m.commit(root)
		l2 := m.commit(l1, a)
		l3 := m.commit(l2, m.commit(l1, a))
		if got := baseOf(m.judge(t, l3), l3); got != severalBases {
			t.Errorf("the base is %s, expected none: neither reaches the other", got)
		}
	})
	t.Run("a commit off the line below a later one of the line", func(t *testing.T) {
		m := newMemory(t)
		root := m.commit()
		a := m.commit(root)
		l1 := m.commit(root, a)
		l2 := m.commit(l1, m.commit(root))
		l3 := m.commit(l2, m.commit(a, l1, root))
		if got := baseOf(m.judge(t, l3), l3); got != l1 {
			t.Errorf("the base is %s, expected %s", got, l1)
		}
	})
}

// Where every tip has the root as a second ancestor on the side of
// the line, the base is found without a walk down to the root: the
// cost of the line grows with its length, not with its square.
func TestTheMergeBaseDoesNotWalkToTheRoot(t *testing.T) {
	const merges = 12000
	m := newMemory(t)
	root := m.commit()
	line := []string{root}
	for range merges {
		first := line[len(line)-1]
		line = append(line, m.commit(first, m.commit(m.commit(root), first)))
	}
	m.head = line[merges]
	var rep *Report
	var err error
	within(t, 5*time.Second, fmt.Sprintf("judging %d merges that each reach the root on a second way", merges), func() {
		rep, err = Judge(m, nobody{}, Query{Target: "refs/heads/main"})
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, place := range []int{1, 2, merges / 2, merges} {
		if got := baseOf(rep, line[place]); got != line[place-1] {
			t.Errorf("the base of the merge %d is %s, expected its first parent %s", place, got, line[place-1])
		}
	}
}

// The base the judge names is the one that the definition gives: the
// common ancestors of the tip and the first parent that no other of
// them reaches. Histories by chance, with tips of several parents on
// the line and off it.
func TestTheMergeBaseIsTheOneOfTheDefinition(t *testing.T) {
	random := rand.New(rand.NewSource(1)) //nolint:gosec // G404: the same histories at every run.
	for history := range 300 {
		m := newMemory(t)
		parents := map[string][]string{}
		commit := func(of ...string) string {
			id := m.commit(of...)
			parents[id] = of
			return id
		}
		root := commit()
		all, line := []string{root}, []string{root}
		some := func() []string {
			var of []string
			for range 1 + random.Intn(3) {
				p := all[random.Intn(len(all))]
				if random.Intn(3) == 0 {
					p = line[random.Intn(len(line))]
				}
				of = append(of, p)
			}
			return of
		}
		tips := map[string]string{}
		for range 4 + random.Intn(20) {
			side := commit(some()...)
			all = append(all, side)
			if random.Intn(2) == 0 {
				first := line[len(line)-1]
				merge := commit(first, side)
				tips[merge] = side
				all, line = append(all, merge), append(line, merge)
			}
		}
		ancestors := func(of string) map[string]bool {
			set := map[string]bool{}
			stack := []string{of}
			for len(stack) > 0 {
				id := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				if !set[id] {
					set[id] = true
					stack = append(stack, parents[id]...)
				}
			}
			return set
		}
		rep := m.judge(t, line[len(line)-1])
		for place := 1; place < len(line); place++ {
			first, tip := ancestors(line[place-1]), ancestors(tips[line[place]])
			want := ""
			if first[tips[line[place]]] {
				want = "the tip is an ancestor of the first parent"
			} else {
				below := map[string]bool{}
				for id := range tip {
					if first[id] {
						for a := range ancestors(id) {
							below[a] = below[a] || a != id
						}
					}
				}
				for id := range tip {
					switch {
					case !first[id] || below[id]:
					case want == "":
						want = id
					default:
						want = severalBases
					}
				}
			}
			if got := baseOf(rep, line[place]); got != want {
				t.Fatalf("history %d, merge %d of %d: the base is %s, expected %s", history, place, len(line)-1, got, want)
			}
		}
	}
}
