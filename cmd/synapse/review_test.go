package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha512"
	"encoding/hex"
	"math/big"
	"slices"
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/adapter/sshsig"
	"javafreedom.org/synapsdlc/internal/core"
	"javafreedom.org/synapsdlc/internal/fixture"
)

// The histories that the two reviews of increment 2 found: each was
// judged valid, or could not be judged, before its fix.

// names expects a commit of the line to be invalid and to name the
// rule among its reasons.
func names(t *testing.T, o *outcome, id, rule string) {
	t.Helper()
	c := o.commit(id)
	var rules []string
	for _, r := range c.Reasons {
		rules = append(rules, r.Rule)
	}
	if c.Valid || !slices.Contains(rules, rule) {
		t.Errorf("the commit %s names %q, expected %s among them\n%s", id, rules, rule, o.text())
	}
}

func secondParent(w *world, merge string) string {
	return strings.Fields(w.Git("rev-list", "--parents", "-1", merge))[2]
}

// Git reads the first tree header of a commit and no later one.
func TestASecondTreeHeader(t *testing.T) {
	w := solo(t)
	good := w.land(w.root, file("a.txt", "a\n"))
	evil := w.Tree(w.root, file("a.txt", "a\n"), file("evil.txt", "evil\n"))
	h := append(fixture.Headers(evil, w.root, secondParent(w, good)), "tree "+w.TreeOf(good))
	m := w.RawCommit(h, "Merge\n")
	if got := w.Git("rev-parse", m+"^{tree}"); got != evil {
		t.Fatalf("Git reads the tree %s, the history needs %s", got, evil)
	}
	o := w.judge(m, q()).is(core.Invalid)
	names(t, o, m, "L6")
}

// A line that goes on after the tree ends the parents for Git: it
// reads a commit without parents, and so must the judge (L6, O28).
func TestALineThatGoesOnBeforeTheParents(t *testing.T) {
	w := solo(t)
	good := w.land(w.root, file("a.txt", "a\n"))
	h := fixture.Headers(w.TreeOf(good), w.root, secondParent(w, good))
	h = append([]string{h[0], " goes on"}, h[1:]...)
	m := w.RawCommit(h, "Merge\n")
	if got := w.Git("rev-list", "--parents", "-1", m); got != m {
		t.Fatalf("Git reads the parents %q, the history needs a commit without parents", got)
	}
	// The commit is the root of its line, and one that cannot be read in one way.
	o := w.judge(m, q()).is(core.Invalid)
	expect(t, "the root", o.report.Root, m)
	names(t, o, m, "L6")
}

// Git reads the parents that follow the tree and no later ones.
func TestAParentHeaderAfterTheCommitter(t *testing.T) {
	t.Run("a second parent", func(t *testing.T) {
		w := solo(t)
		good := w.land(w.root, file("a.txt", "a\n"))
		h := append(fixture.Headers(w.TreeOf(good), w.root), "parent "+secondParent(w, good))
		m := w.RawCommit(h, "Merge\n")
		o := w.judge(m, q()).is(core.Invalid)
		names(t, o, m, "L6")
	})
	t.Run("both parents", func(t *testing.T) {
		w := solo(t)
		good := w.land(w.root, file("a.txt", "a\n"))
		h := append(fixture.Headers(w.TreeOf(good)), "parent "+w.root, "parent "+secondParent(w, good))
		m := w.RawCommit(h, "Merge\n")
		if got := w.Git("rev-list", "--parents", "-1", m); got != m {
			t.Fatalf("Git reads the parents %q, the history needs a commit without parents", got)
		}
		// The commit is the root of its line, and one that cannot be read in one way.
		o := w.judge(m, q()).is(core.Invalid)
		expect(t, "the root", o.report.Root, m)
		names(t, o, m, "L6")
	})
	t.Run("in the tip", func(t *testing.T) {
		w := solo(t)
		other := w.Commit(w.root, file("b.txt", "b\n"))
		tree := w.Tree(w.root, file("a.txt", "a\n"))
		tip := w.RawCommit(append(fixture.Headers(tree, w.root), "parent "+other), "Change\n")
		m := w.MergeTree(w.root, w.ok(tip, w.root, w.alice), tree)
		o := w.judge(m, q()).is(core.Invalid)
		names(t, o, m, "L6")
	})
}

// A tip whose tree holds one name twice shows the approver one file
// and the judge another.
func TestATipTreeWithOneNameTwice(t *testing.T) {
	w := solo(t)
	benign, evil := w.Blob("benign\n"), w.Blob("evil\n")
	tree := w.TreeWith(w.root,
		fixture.RawEntry{Mode: "100644", Name: "a.txt", ID: benign},
		fixture.RawEntry{Mode: "100644", Name: "a.txt", ID: evil})
	tip := w.RawCommit(fixture.Headers(tree, w.root), "Change\n")
	for _, id := range []string{benign, evil} {
		m := w.MergeTree(w.root, w.ok(tip, w.root, w.alice), w.Tree(w.root, fixture.Edit{Path: "a.txt", Mode: "100644", ID: id}))
		o := w.judge(m, q()).is(core.Invalid)
		names(t, o, m, "P8")
	}
}

// A base whose tree holds one name twice: a branch brought it below
// its tip, and a later branch starts from it.
func TestABaseTreeWithOneNameTwice(t *testing.T) {
	w := solo(t)
	twice := w.TreeWith(w.root,
		fixture.RawEntry{Mode: "100644", Name: "a.txt", ID: w.Blob("one\n")},
		fixture.RawEntry{Mode: "100644", Name: "a.txt", ID: w.Blob("two\n")})
	odd := w.RawCommit(fixture.Headers(twice, w.root), "Twice\n")
	clean := w.RawCommit(fixture.Headers(w.TreeOf(w.root), odd), "Clean again\n")
	first := w.MergeTree(w.root, w.ok(clean, w.root, w.alice), w.TreeOf(w.root))
	w.judge(first, q()).is(core.Valid)

	tip := w.Commit(odd, file("b.txt", "b\n"))
	m := w.MergeTree(first, w.ok(tip, first, w.alice), w.Tree(first, file("b.txt", "b\n")))
	o := w.judge(m, q()).is(core.Invalid)
	names(t, o, m, "P8")
}

// A directory entry that names a blob makes the merge invalid; the
// run does not end without a verdict.
func TestADirectoryThatIsABlob(t *testing.T) {
	w := solo(t)
	tree := w.TreeWith(w.root, fixture.RawEntry{Mode: "40000", Name: "zdir", ID: w.Blob("no tree\n")})
	o := w.landTree(tree)
	names(t, o, o.alias["merge"], "P8")

	// A repair above it is judged as well.
	m := o.alias["merge"]
	repair := w.MergeTree(m, w.ok(w.Commit(w.root, file("a.txt", "a\n")), m, w.alice), w.Tree(w.root, file("a.txt", "a\n")))
	w.SetTarget(repair)
	if _, err := verify(w.Dir, core.Query{Target: fixture.Target}); err != nil {
		t.Errorf("verify above the merge: %v", err)
	}
}

// The base of a tip may be reached from the line only through second
// parents: the second parent of a merge that a tip brought.
func TestABaseBelowTwoSecondParents(t *testing.T) {
	w := solo(t)
	x := w.Commit(w.root, file("x.txt", "x\n"))
	y := w.Commit(w.root, file("y.txt", "y\n"))
	both := w.Tree(x, file("y.txt", "y\n"))
	inner := w.MergeTree(x, y, both)
	first := w.MergeTree(w.root, w.ok(inner, w.root, w.alice), both)
	w.judge(first, q()).is(core.Valid)

	tip := w.Commit(y, file("z.txt", "z\n"))
	m := w.MergeTree(first, w.ok(tip, first, w.alice), w.Tree(first, file("z.txt", "z\n")))
	o := w.judge(m, q()).is(core.Valid)
	if got := o.commit(m).Base; got != y {
		t.Errorf("the base is %s, expected %s", got, y)
	}
	expectList(t, "the paths of the change", o.commit(m).Paths, "z.txt")
}

// --- signatures ---

var orderOfEd25519, _ = new(big.Int).SetString("7237005577332262213973186563042994240857116359379907606001950938285454250989", 10)

func littleEndian(b []byte) *big.Int {
	r := slices.Clone(b)
	slices.Reverse(r)
	return new(big.Int).SetBytes(r)
}

// forge signs data under an Ed25519 key of small order without any
// private key: R = [a]B and S = a, tried until the hash that the
// verifier multiplies the key with is a multiple of eight.
func forge(t *testing.T, key, data []byte) []byte {
	t.Helper()
	for range 10000 {
		seed := make([]byte, 32)
		rand.Read(seed)
		r := []byte(ed25519.NewKeyFromSeed(seed).Public().(ed25519.PublicKey))
		h := sha512.Sum512(seed)
		h[0] &= 248
		h[31] &= 127
		h[31] |= 64
		a := new(big.Int).Mod(littleEndian(h[:32]), orderOfEd25519)
		k := sha512.New()
		k.Write(r)
		k.Write(key)
		k.Write(data)
		if new(big.Int).Mod(new(big.Int).Mod(littleEndian(k.Sum(nil)), orderOfEd25519), big.NewInt(8)).Sign() == 0 {
			s := a.FillBytes(make([]byte, 32))
			slices.Reverse(s)
			return append(r, s...)
		}
	}
	t.Fatal("no signature found")
	return nil
}

// A key of small order verifies signatures that anyone can write. An
// approval under such a key does not count.
func TestAKeyOfSmallOrder(t *testing.T) {
	for _, point := range []string{
		"0100000000000000000000000000000000000000000000000000000000000000", // order 1
		"ecffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f", // order 2
		"0000000000000000000000000000000000000000000000000000000000000080", // order 4
		"c7176a703d4dd84fba3c0b760d10670f2a2053fa2c39ccc64ec7fd7792ac037a", // order 8
		"eeffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f", // order 1, y = 1 + p
	} {
		t.Run(point[:8], func(t *testing.T) {
			key, _ := hex.DecodeString(point)
			w := newWorld(t)
			carol := w.Person("carol@example.org")
			carol.Keys[0].Blob = fixture.Pack([]byte("ssh-ed25519"), key)
			w.found(config{Roles: roleMap{"maintainer": {carol.Name}}, People: people(carol)})
			tip := w.Commit(w.root, file("evil.txt", "nobody approved this\n"))
			var wrapped, forged []byte
			approval := w.Approve(tip, fixture.Approval{By: carol, Roles: []string{"maintainer"}, Target: w.root,
				Sig: func(s *fixture.Sig) {
					signed := fixture.Statement(w.root, tip, w.root, []string{"maintainer"}, "pass", carol.Name)
					digest := sha512.Sum512(signed)
					wrapped = append([]byte("SSHSIG"), fixture.Pack([]byte(fixture.Namespace), nil, []byte("sha512"), digest[:])...)
					forged = forge(t, key, wrapped)
					s.Key = carol.Keys[0].Blob
					s.Value = fixture.Pack([]byte("ssh-ed25519"), forged)
				}})
			// The signature is one that verifies by the arithmetic alone.
			if !ed25519.Verify(key, wrapped, forged) {
				t.Fatal("the forged signature does not verify, the history needs one that does")
			}
			m := w.Merge(w.root, approval)
			// P7 refuses the key, and with it the configuration of the root.
			o := w.judge(m, q()).is(core.Invalid)
			names(t, o, w.root, "L2")
			if text := o.commit(w.root).Reasons[0].Text; !strings.Contains(text, "P7 refuses: no signature can verify under the key") {
				t.Errorf("the root is invalid because %q, expected the key that P7 refuses", text)
			}
			names(t, o, m, "L4")
			// And the signature does not verify (A3), whatever the signers hold.
			_, message, _ := strings.Cut(w.Git("cat-file", "commit", approval)+"\n", "\n\n")
			st, sig, err := core.ParseApproval([]byte(message), 40)
			if err != nil {
				t.Fatalf("the approval has not its form: %v", err)
			}
			if ok, err := (sshsig.Verifier{}).Verify(sig, st.SignedBytes(w.root)); ok || err != nil {
				t.Errorf("the adapter says verified=%v with the error %v, expected a signature that does not verify", ok, err)
			}
		})
	}
}
