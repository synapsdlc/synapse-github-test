package main

import (
	"bytes"
	"crypto/sha1" //nolint:gosec // G505: the checksum of a commit-graph file is SHA-1.
	"encoding/binary"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"javafreedom.org/synapsdlc/internal/adapter/sshsig"
	"javafreedom.org/synapsdlc/internal/core"
	"javafreedom.org/synapsdlc/internal/fixture"
)

// What increment 2 left open (plan, increment 2a), as histories.

func (b *bothVerifiers) Usable(key core.PublicKey) bool { return sshsig.Verifier{}.Usable(key) }

// --- a commit that is headers alone ---

// Git reads a commit without the empty line as one with an empty
// message. Below a tip it changes no verdict; as a tip or on the line
// it is invalid, since not every reader reads it.
func TestACommitOfHeadersAlone(t *testing.T) {
	t.Run("below a tip", func(t *testing.T) {
		w := solo(t)
		bare := w.BareCommit(fixture.Headers(w.Tree(w.root, file("a.txt", "a\n")), w.root))
		if got := w.Git("log", "-1", "--format=%B", bare); got != "" {
			t.Fatalf("Git reads the message %q, the history needs an empty one", got)
		}
		tip := w.Commit(bare, file("b.txt", "b\n"))
		m := w.Merge(w.root, w.ok(tip, w.root, w.alice))
		w.judge(m, q()).is(core.Valid)
	})
	t.Run("as the tip", func(t *testing.T) {
		w := solo(t)
		bare := w.BareCommit(fixture.Headers(w.Tree(w.root, file("a.txt", "a\n")), w.root))
		m := w.Merge(w.root, w.ok(bare, w.root, w.alice))
		names(t, w.judge(m, q()).is(core.Invalid), m, "L6")
	})
	t.Run("on the line", func(t *testing.T) {
		w := solo(t)
		good := w.land(w.root, file("a.txt", "a\n"))
		m := w.BareCommit(fixture.Headers(w.TreeOf(good), w.root, secondParent(w, good)))
		names(t, w.judge(m, q()).is(core.Invalid), m, "L6")
	})
	t.Run("as the root", func(t *testing.T) {
		w := newWorld(t)
		root := w.BareCommit(fixture.Headers(w.Tree("", w.one().Edits()...)))
		o := w.judge(root, q()).is(core.Invalid)
		names(t, o, root, "L6")
	})
}

// --- a key that can never verify (P7) ---

func offTheCurve(t *testing.T, w *world, kind string) []byte {
	t.Helper()
	f := fixture.Unpack(w.Key(kind).Blob)
	point := f[2]
	point[len(point)-1] ^= 1 // another y for the same x
	return fixture.Pack(f...)
}

// A key under which no signature verifies is no key of the signers:
// with it a role looks held that nobody can use.
func TestAKeyThatCanNeverVerify(t *testing.T) {
	small, _ := hex.DecodeString("c7176a703d4dd84fba3c0b760d10670f2a2053fa2c39ccc64ec7fd7792ac037a")   // order 8
	noPoint, _ := hex.DecodeString("0200000000000000000000000000000000000000000000000000000000000000") // no x for y = 2
	for name, key := range map[string]func(w *world) *fixture.Key{
		"an Ed25519 key of small order": func(w *world) *fixture.Key {
			return &fixture.Key{Type: "ssh-ed25519", Blob: fixture.Pack([]byte("ssh-ed25519"), small)}
		},
		"an Ed25519 key that is no point": func(w *world) *fixture.Key {
			return &fixture.Key{Type: "ssh-ed25519", Blob: fixture.Pack([]byte("ssh-ed25519"), noPoint)}
		},
		"an sk Ed25519 key of small order": func(w *world) *fixture.Key {
			kind := "sk-ssh-ed25519@openssh.com"
			return &fixture.Key{Type: kind, Blob: fixture.Pack([]byte(kind), small, []byte("ssh:"))}
		},
		"an ECDSA key off the curve": func(w *world) *fixture.Key {
			return &fixture.Key{Type: "ecdsa-sha2-nistp256", Blob: offTheCurve(t, w, "ecdsa-sha2-nistp256")}
		},
		"an sk ECDSA key off the curve": func(w *world) *fixture.Key {
			kind := "sk-ecdsa-sha2-nistp256@openssh.com"
			return &fixture.Key{Type: kind, Blob: offTheCurve(t, w, kind)}
		},
	} {
		t.Run(name+" in the root", func(t *testing.T) {
			w := newWorld(t)
			carol := &fixture.Person{Name: "carol@example.org", Keys: []*fixture.Key{key(w)}}
			w.found(config{Roles: roleMap{"maintainer": {w.alice.Name, carol.Name}}, People: people(w.alice, carol)})
			o := w.judge(w.root, q()).is(core.Invalid)
			c := o.commit(w.root)
			if len(c.Reasons) != 1 || c.Reasons[0].Rule != "L2" || !strings.Contains(c.Reasons[0].Text, "P7 refuses") {
				t.Errorf("the root names %v, expected L2 with P7", c.Reasons)
			}
		})
		t.Run(name+" brought by a merge", func(t *testing.T) {
			w := solo(t)
			carol := &fixture.Person{Name: "carol@example.org", Keys: []*fixture.Key{key(w)}}
			cfg := config{Roles: roleMap{"maintainer": {w.alice.Name, carol.Name}}, People: people(w.alice, carol)}
			m := w.land(w.root, cfg.Edits()...)
			w.judge(m, q()).is(core.Invalid).invalid(m, "P7")
		})
	}
}

// --- the signers as OpenSSH reads them ---

// openssh asks ssh-keygen -Y verify whether the signature of an
// approval verifies for the principal under the signers.
func (w *world) openssh(signers, approval, principal string, signed []byte) bool {
	w.t.Helper()
	dir := w.t.TempDir()
	message := w.Git("cat-file", "commit", approval)
	armour := message[strings.Index(message, "-----BEGIN SSH SIGNATURE-----"):] + "\n"
	for name, text := range map[string]string{"signers": signers, "sig": armour} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			w.t.Fatal(err)
		}
	}
	//nolint:gosec // G204: ssh-keygen with files of the test.
	cmd := exec.Command("ssh-keygen", "-Y", "verify", "-f", filepath.Join(dir, "signers"), "-I", principal,
		"-n", fixture.Namespace, "-s", filepath.Join(dir, "sig"))
	cmd.Stdin = bytes.NewReader(signed)
	return cmd.Run() == nil
}

// An approval counts by its signature exactly where
// ssh-keygen -Y verify accepts it with the same signers: the judge
// reads the signers (P7) and the signature (A3) as OpenSSH does.
func TestTheSignersAsOpenSSHReadsThem(t *testing.T) {
	type setup struct {
		// second is a second key of alice in the signers, with its
		// namespaces; she signs with it.
		second, namespaces string
		// by and key say who approves with which key; alice with her
		// own where nil.
		by     func(w *world) *fixture.Person
		key    func(w *world) *fixture.Key
		change func(a *fixture.Approval)
		counts bool
	}
	bob := func(w *world) *fixture.Person { return w.bob }
	carol := func(w *world) *fixture.Person { return &fixture.Person{Name: "carol@example.org"} }
	ofAlice := func(w *world) *fixture.Key { return w.alice.Keys[0] }
	unnamed := func(w *world) *fixture.Key { return w.Key("ssh-ed25519") }
	for name, s := range map[string]setup{
		"a plain key":                   {counts: true},
		"an ECDSA key":                  {second: "ecdsa-sha2-nistp256", counts: true},
		"an sk key":                     {second: "sk-ssh-ed25519@openssh.com", counts: true},
		"the namespace of approvals":    {second: "ssh-ed25519", namespaces: "synapse-approval", counts: true},
		"two namespaces":                {second: "ssh-ed25519", namespaces: "git,synapse-approval", counts: true},
		"another namespace alone":       {second: "ssh-ed25519", namespaces: "git"},
		"the key of another principal":  {by: bob, key: ofAlice},
		"a principal the signers lack":  {by: carol, key: ofAlice},
		"a key the signers do not name": {key: unnamed},
		"other bytes than the approval states": {change: func(a *fixture.Approval) {
			a.Signed = func(b []byte) []byte { return bytes.Replace(b, []byte("check pass"), []byte("check none"), 1) }
		}},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			by, key := w.alice, w.alice.Keys[0]
			if s.second != "" {
				key = w.Key(s.second)
				key.Namespaces = s.namespaces
				w.alice.Keys = append(w.alice.Keys, key)
			}
			w.found(w.two())
			if s.by != nil {
				by = s.by(w)
			}
			if s.key != nil {
				key = s.key(w)
			}
			tip := w.Commit(w.root, file("a.txt", "a\n"))
			a := fixture.Approval{By: by, Key: key, Roles: []string{"maintainer"}, Target: w.root}
			if s.change != nil {
				s.change(&a)
			}
			approval := w.Approve(tip, a)
			m := w.Merge(w.root, approval)
			o := w.judge(m, q())
			reports := o.commit(m).Approval
			if len(reports) != 1 {
				t.Fatalf("the merge has %d approvals\n%s", len(reports), o.text())
			}
			signed := fixture.Statement(w.root, tip, w.root, []string{"maintainer"}, "pass", by.Name)
			theirs := w.openssh(w.cfg.SignersFile(), approval, by.Name, signed)
			if reports[0].Counts != s.counts || theirs != s.counts {
				t.Errorf("the approval counts: %v, ssh-keygen verifies: %v, expected %v\n%s", reports[0].Counts, theirs, s.counts, o.text())
			}
		})
	}
}

// --- the sizes that had no fixture ---

func TestADeepTree(t *testing.T) {
	w := solo(t)
	m := w.land(w.root, file(strings.Repeat("d/", 400)+"leaf.txt", "deep\n"))
	o := w.judge(m, q()).is(core.Valid)
	if paths := o.commit(m).Paths; len(paths) != 1 || strings.Count(paths[0], "/") != 400 {
		t.Errorf("the paths of the change: %d", len(paths))
	}
}

func TestALongLine(t *testing.T) {
	w := solo(t)
	head := w.root
	const merges = 40
	for i := range merges {
		head = w.land(head, file("notes.txt", strings.Repeat("line\n", i+1)))
	}
	o := w.judge(head, q()).is(core.Valid)
	if len(o.report.Commits) != merges+1 || o.report.LastValid != head {
		t.Errorf("%d commits on the line, the last valid is %s", len(o.report.Commits), o.report.LastValid)
	}
}

// A repair in a sha256 repository.
func TestARepairInASha256Repository(t *testing.T) {
	w := newWorldIn(t, "sha256")
	w.found(w.one())
	bad := w.Merge(w.root, w.Commit(w.root, file("a.txt", "a\n")))
	repair := w.land(bad, file("b.txt", "b\n"))
	o := w.judge(repair, q()).is(core.Valid).invalid(bad, "M4", "M5")
	if !o.commit(repair).Repair {
		t.Errorf("the merge above is no repair\n%s", o.text())
	}
}

// --- a commit-graph file that lies ---

// lie rewrites the commit-graph file so that it gives a commit
// another first parent, and returns what Git then reads.
func lie(t *testing.T, w *world, commit, parent string) {
	t.Helper()
	w.Git("commit-graph", "write", "--reachable")
	path := w.GitDir("objects/info/commit-graph")
	g, err := os.ReadFile(path) //nolint:gosec // G304: a file of the test's repository.
	if err != nil {
		t.Fatal(err)
	}
	if string(g[:4]) != "CGPH" || g[4] != 1 || g[5] != 1 {
		t.Fatalf("no commit-graph file of version 1 with sha1: % x", g[:8])
	}
	chunks := map[string]int{}
	for i := 0; i <= int(g[6]); i++ {
		row := g[8+12*i:]
		chunks[string(row[:4])] = int(binary.BigEndian.Uint64(row[4:12])) //nolint:gosec // G115: an offset in a small file.
	}
	count := (chunks["CDAT"] - chunks["OIDL"]) / 20
	place := func(id string) uint32 {
		for i := range count {
			if hex.EncodeToString(g[chunks["OIDL"]+20*i:][:20]) == id {
				return uint32(i)
			}
		}
		t.Fatalf("the commit-graph file holds no commit %s", id)
		return 0
	}
	binary.BigEndian.PutUint32(g[chunks["CDAT"]+36*int(place(commit))+20:], place(parent))
	sum := sha1.Sum(g[:len(g)-20]) //nolint:gosec // G401: the checksum Git expects.
	copy(g[len(g)-20:], sum[:])
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, g, 0o600); err != nil { //nolint:gosec // G703: a file of the test's repository.
		t.Fatal(err)
	}
	if got := w.Git("rev-list", "--first-parent", "--max-count=2", commit); got != commit+"\n"+parent {
		t.Fatalf("Git does not read the lie:\n%s", got)
	}
}

// The judge reads every commit from its object, so a commit-graph
// file that names other parents changes nothing (L6).
func TestACommitGraphThatLies(t *testing.T) {
	w := solo(t)
	bad := w.Merge(w.root, w.Commit(w.root, file("evil.txt", "evil\n")))
	top := w.land(bad, file("a.txt", "a\n"))
	line := func(o *outcome) string {
		var b strings.Builder
		for _, c := range o.report.Commits {
			b.WriteString(c.ID + " " + boolText(c.Valid) + " " + rulesOf(c.Reasons) + "\n")
		}
		return b.String() + o.report.Verdict
	}
	before := line(w.judge(top, q()).invalid(bad, "M4", "M5"))
	// With the lie, Git walks from the top to the root and never
	// meets the merge that nobody approved.
	lie(t, w, top, w.root)
	if after := line(w.again(q()).invalid(bad, "M4", "M5")); before != after {
		t.Errorf("the report changed with the commit-graph file\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

// --- runs at once ---

// Runs of verify at the same time on one clone all give the verdict,
// and the clone keeps the root and the head of the line afterwards
// (T3, L7).
func TestRunsAtOnce(t *testing.T) {
	w := solo(t)
	head := w.land(w.land(w.root, file("a.txt", "a\n")), file("b.txt", "b\n"))
	w.SetTarget(head)
	const runs = 8
	var wg sync.WaitGroup
	statuses := make([]int, runs)
	outputs := make([]string, runs)
	for i := range runs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var stderr string
			statuses[i], outputs[i], stderr = command("verify", "-C", w.Dir, fixture.Target)
			outputs[i] += stderr
		}()
	}
	wg.Wait()
	for i, status := range statuses {
		if status != exitValid {
			t.Errorf("run %d: exit status %d\n%s", i, status, outputs[i])
		}
	}
	expectList(t, "the kept root", w.Kept("synapse.root"), w.root)
	expectList(t, "the kept head", w.Kept(fixture.HeadKey(fixture.Target)), head)
}
