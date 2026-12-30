package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/core"
	"javafreedom.org/synapsdlc/internal/fixture"
)

// What the attack on the judge before release 1.1.0 found: two
// histories that left the line without a verdict where a repair has
// to be possible, and a tag that Git refuses.

// Git reads an id in upper case. A commit of the line that names its
// tree or a parent so is read as Git reads it and is invalid (L6):
// not every reader takes such an id. A repair above it makes the line
// valid again (I3).
func TestAnIDInUpperCase(t *testing.T) {
	for name, headers := range map[string]func(tree, parent string) []string{
		"the tree":   func(tree, parent string) []string { return fixture.Headers(strings.ToUpper(tree), parent) },
		"the parent": func(tree, parent string) []string { return fixture.Headers(tree, strings.ToUpper(parent)) },
	} {
		t.Run(name, func(t *testing.T) {
			w := solo(t)
			m := w.land(w.root, file("a.txt", "a\n"))
			pushed := w.RawCommit(headers(w.TreeOf(m), m), "pushed\n")
			if got := w.Git("rev-list", "--parents", "-1", pushed); got != pushed+" "+m {
				t.Fatalf("Git reads the parents %q, the history needs a commit it reads", got)
			}
			o := w.judge(pushed, q()).is(core.Invalid)
			names(t, o, pushed, "L6")

			tip := w.Commit(pushed, file("b.txt", "b\n"))
			repair := w.Merge(pushed, w.ok(tip, pushed, w.alice))
			o = w.judge(repair, q()).is(core.Valid)
			names(t, o, pushed, "L6")
		})
	}
	// A merge with every approval is invalid as well where it names its
	// tree in upper case.
	t.Run("a merge", func(t *testing.T) {
		w := solo(t)
		good := w.land(w.root, file("c.txt", "c\n"))
		odd := w.RawCommit(fixture.Headers(strings.ToUpper(w.TreeOf(good)), w.root, secondParent(w, good)), "Merge\n")
		names(t, w.judge(odd, q()).is(core.Invalid), odd, "L6")
	})
}

// A rule file whose entry is that of a file and names a tree is no
// regular file (P5): the merge that brings it is invalid, and the run
// does not end without a verdict.
func TestARuleFileThatIsATree(t *testing.T) {
	w := solo(t)
	entries := w.Entries(w.TreeOf(w.root) + ":.synapse")
	var inner []fixture.RawEntry
	for name, meta := range entries {
		mode, id, _ := strings.Cut(meta, " ")
		if name == "rules.toml" {
			id = w.Tree(w.root, file("x.txt", "x\n"))
		}
		inner = append(inner, fixture.RawEntry{Mode: strings.TrimPrefix(mode, "0"), Name: name, ID: id})
	}
	if inner[0].Name > inner[1].Name {
		inner[0], inner[1] = inner[1], inner[0]
	}
	var top []fixture.RawEntry
	for name, meta := range w.Entries(w.TreeOf(w.root)) {
		mode, id, _ := strings.Cut(meta, " ")
		if name == ".synapse" {
			id = w.RawTree(inner...)
		}
		top = append(top, fixture.RawEntry{Mode: strings.TrimPrefix(mode, "0"), Name: name, ID: id})
	}
	tree := w.TreeWith(w.RawTree(), top...)
	tip := w.RawCommit(fixture.Headers(tree, w.root), "Change\n")
	m := w.MergeTree(w.root, w.ok(tip, w.root, w.alice), tree)
	o := w.judge(m, q()).is(core.Invalid)
	names(t, o, m, "P5")
}

// Git reads no tag without the line that names it. verify gives no
// verdict for such a tag, as for every tag that Git refuses (L5).
func TestATagWithoutItsName(t *testing.T) {
	w := solo(t)
	m := w.land(w.root, file("a.txt", "a\n"))
	w.SetTarget(m)
	for name, headers := range map[string][]string{
		"no line of the name":       {"object " + m, "type commit"},
		"the tagger in its place":   {"object " + m, "type commit", tagger},
		"the name after the tagger": {"object " + m, "type commit", tagger, "tag late"},
	} {
		t.Run(name, func(t *testing.T) {
			ref := "refs/tags/" + strings.ReplaceAll(name, " ", "-")
			// Git moves no ref to a tag it cannot read, so the ref is written as a file.
			if err := os.WriteFile(w.GitDir(ref), []byte(w.RawTag(headers, "odd\n")+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			//nolint:gosec // G204: git on the test's repository.
			if out, err := exec.Command("git", "-C", w.Dir, "rev-parse", "--verify", ref+"^{commit}").CombinedOutput(); err == nil {
				t.Fatalf("Git takes the tag for the commit %s, the history needs a tag it refuses", out)
			}
			report, err := verify(w.Dir, core.Query{Target: fixture.Target, Tag: ref})
			if err == nil {
				t.Fatalf("the verdict %q for a tag that Git refuses", report.Verdict)
			}
			if want := "the tag " + ref + " does not state its name"; !strings.Contains(err.Error(), want) {
				t.Errorf("the run ends with %q, expected %q", err, want)
			}
		})
	}
}
