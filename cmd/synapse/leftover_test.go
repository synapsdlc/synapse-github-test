package main

import (
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/core"
	"javafreedom.org/synapsdlc/internal/fixture"
)

// What the review before release 1.0.0 left without a test (the plan
// after 1.0.0, A2).

// tagged writes an annotated tag of an object and returns its ref name.
func tagged(w *world, name, object string) string {
	w.t.Helper()
	w.Git("-c", "user.name=Tester", "-c", "user.email=tester@example.org", "tag", "-a", "-m", name, name, object)
	return "refs/tags/" + name
}

// A tag is judged by the commit it names (L5). A tag that names no
// commit gets no verdict: the run ends, and says of which tag.
func TestATagThatNamesNoCommit(t *testing.T) {
	w := solo(t)
	m := w.land(w.root, file("a.txt", "a\n"))
	w.SetTarget(m)
	w.SetRef("refs/tags/tree", w.TreeOf(m))
	w.SetRef("refs/tags/blob", w.Blob("no commit\n"))
	for _, tag := range []string{"refs/tags/tree", "refs/tags/blob", tagged(w, "of-a-tree", w.TreeOf(m)), tagged(w, "of-a-blob", w.Blob("no commit\n"))} {
		report, err := verify(w.Dir, core.Query{Target: fixture.Target, Tag: tag})
		if err == nil {
			t.Errorf("%s: the verdict %q for a tag that names no commit", tag, report.Verdict)
			continue
		}
		if want := "the tag " + tag + " names no commit"; !strings.Contains(err.Error(), want) {
			t.Errorf("%s: the run ends with %q, expected %q", tag, err, want)
		}
	}
	if kept := w.Kept("synapse.root"); len(kept) != 0 {
		t.Errorf("the runs without a verdict kept the root %v", kept)
	}
}

// A tag of a tag names the commit that the inner tag names.
func TestATagOfATag(t *testing.T) {
	w := solo(t)
	m := w.land(w.root, file("a.txt", "a\n"))
	inner := tagged(w, "inner", m)
	o := w.judge(w.land(m, file("b.txt", "b\n")), core.Query{Tag: tagged(w, "outer", inner)}).is(core.Valid)
	expect(t, "the commit asked for", o.report.Asked, m)
}
