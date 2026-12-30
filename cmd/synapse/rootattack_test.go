package main

import (
	"bytes"
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/core"
	"javafreedom.org/synapsdlc/internal/fixture"
)

// TestALineWithoutTheKeptRootIsRefused holds verify to the refusal of
// T3 where the line does not hold the root that is named or kept,
// also where the search for the root of that line ends without an
// answer. The commit of the fast forward around the root is written
// by whoever can push: a rule file of a higher format in it, or a
// header that readers do not read alike, must not turn the refusal
// into "could not judge", which a job may take for a fault of its own
// and run again.
func TestALineWithoutTheKeptRootIsRefused(t *testing.T) {
	for name, around := range map[string]func(w *world, below, head string) string{
		"a rule file of a higher format": func(w *world, below, head string) string {
			return w.RawCommit(fixture.Headers(w.Tree(head, file(core.RuleFilePath, "synapse = 2\n")), below, head), "Merge the target\n")
		},
		"a header that is read in two ways": func(w *world, below, head string) string {
			other := w.Root(file("other.txt", "other\n"))
			headers := append(fixture.Headers(w.Tree(head, file(core.RuleFilePath, "none\n")), below, head), "parent "+other)
			return w.RawCommit(headers, "Merge the target\n")
		},
	} {
		t.Run(name+", the root is kept", func(t *testing.T) {
			w, _, below := adopted(t)
			head := w.land(w.root, file("a.txt", "a\n"))
			w.judge(head, q()).is(core.Valid)
			o := w.judge(around(w, below, head), q()).refused(core.Refused, "T3")
			says(t, texts(o.report.Reasons), w.root)
			// The line is not searched for a root of its own.
			expect(t, "the root of the report", o.report.Root, "")
			expect(t, "the exit status", exitStatus(o.report), exitRefused)
			expectList(t, "the kept root after the refusal", w.Kept("synapse.root"), w.root)
			expectList(t, "the kept head after the refusal", w.Kept(fixture.HeadKey(fixture.Target)), head)
		})
		t.Run(name+", the root is named", func(t *testing.T) {
			w, _, below := adopted(t)
			head := w.land(w.root, file("a.txt", "a\n"))
			o := w.judge(around(w, below, head), core.Query{Root: w.root}).refused(core.Refused, "T3")
			says(t, texts(o.report.Reasons), w.root)
			expectList(t, "the kept root", w.Kept("synapse.root"))
		})
	}
}

// TestALineWithoutARootHasNoRootToCompare holds the refusal of T3 on a
// line without a root to say so, and not to call the lowest commit
// the root of the line (L2).
func TestALineWithoutARootHasNoRootToCompare(t *testing.T) {
	w := newWorld(t)
	bottom := w.Root(file("README.md", "read me\n"))
	bad := w.Commit(bottom, file(core.RuleFilePath, "an earlier attempt\n"))
	top := w.Commit(bad, file("a.txt", "a\n"))
	o := w.judge(top, core.Query{Root: bad}).refused(core.Refused, "T3")
	says(t, texts(o.report.Reasons), "has no root", bad)
	if said := texts(o.report.Reasons); strings.Contains(said, "above the root") {
		t.Errorf("the refusal names a root of the line: %s", said)
	}
}

// TestAnEntryOfTheConfigurationThatIsNoTreeEndsTheRun holds verify to
// give no verdict where a commit below the root holds the rule file
// or the signers as a directory whose object is no tree: a reader
// that looks the path up without the mode finds a file there, which
// may be a configuration, and another root (L6).
func TestAnEntryOfTheConfigurationThatIsNoTreeEndsTheRun(t *testing.T) {
	for name, inside := range map[string]func(w *world, rule, signers string) []fixture.RawEntry{
		"the rule file": func(_ *world, rule, signers string) []fixture.RawEntry {
			return []fixture.RawEntry{{Mode: "100644", Name: "allowed_signers", ID: signers}, {Mode: "40000", Name: "rules.toml", ID: rule}}
		},
		"the rule file of a higher format": func(w *world, _, signers string) []fixture.RawEntry {
			return []fixture.RawEntry{{Mode: "100644", Name: "allowed_signers", ID: signers}, {Mode: "40000", Name: "rules.toml", ID: w.Blob("synapse = 2\n")}}
		},
		"the signers": func(_ *world, rule, signers string) []fixture.RawEntry {
			return []fixture.RawEntry{{Mode: "40000", Name: "allowed_signers", ID: signers}, {Mode: "100644", Name: "rules.toml", ID: rule}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			bottom := w.Root(file("README.md", "read me\n"))
			w.cfg = w.one()
			entries := inside(w, w.Blob(w.cfg.RuleFile()), w.Blob(w.cfg.SignersFile()))
			tree := w.TreeWith(bottom, fixture.RawEntry{Mode: "40000", Name: ".synapse", ID: w.RawTree(entries...)})
			below := w.RawCommit(fixture.Headers(tree, bottom), "A directory that is a file\n")
			plain := w.RawCommit(fixture.Headers(w.TreeOf(bottom), below), "Without it\n")
			w.root = w.RawCommit(fixture.Headers(w.Tree(bottom, w.cfg.Edits()...), plain), "Found the line\n")
			w.FirstRoot = w.root
			tip := w.RawCommit(fixture.Headers(w.Tree(w.root, file("a.txt", "a\n")), w.root), "A change\n")
			w.SetTarget(w.Merge(w.root, w.ok(tip, w.root, w.alice)))
			if report, err := verify(w.Dir, core.Query{Target: fixture.Target}); err == nil {
				var text bytes.Buffer
				writeText(&text, report)
				t.Errorf("verify gives a verdict:\n%s", text.String())
			}
			var stdout, stderr bytes.Buffer
			if status := run([]string{"verify", "-C", w.Dir, "--root", w.root, fixture.Target}, &stdout, &stderr); status != exitError || stdout.Len() != 0 {
				t.Errorf("exit status %d, expected %d\n%s%s", status, exitError, stdout.String(), stderr.String())
			}
			says(t, stderr.String(), below, "another reader")
			if kept := append(w.Kept("synapse.root"), w.Kept(fixture.HeadKey(fixture.Target))...); len(kept) != 0 {
				t.Errorf("the run kept %v", kept)
			}
		})
	}
}
