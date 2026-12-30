package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/core"
	"javafreedom.org/synapsdlc/internal/fixture"
)

const tagger = "tagger Tester <tester@example.org> 1798372800 +0000"

// A tag states the type of the object it names. Git refuses a tag
// that states another type than the object has, and so verify gives
// no verdict for it (L5; the plan after 1.0.0, A3).
func TestATagThatStatesAnotherType(t *testing.T) {
	w := solo(t)
	m := w.land(w.root, file("a.txt", "a\n"))
	w.SetTarget(m)
	inner := w.Git("rev-parse", tagged(w, "inner", m))
	lying := w.RawTag([]string{"object " + m, "type tree", "tag lying", tagger}, "lying\n")
	for name, c := range map[string]struct {
		headers []string
		says    string
	}{
		"a commit as a tree":   {[]string{"object " + m, "type tree", "tag odd", tagger}, "states that " + m + " is a tree, and it is a commit"},
		"a commit as a blob":   {[]string{"object " + m, "type blob", "tag odd", tagger}, "states that " + m + " is a blob, and it is a commit"},
		"a commit as a tag":    {[]string{"object " + m, "type tag", "tag odd", tagger}, "states that " + m + " is a tag, and it is a commit"},
		"a tag as a commit":    {[]string{"object " + inner, "type commit", "tag odd", tagger}, "states that " + inner + " is a commit, and it is a tag"},
		"no type":              {[]string{"object " + m, "tag odd", tagger}, "states no type"},
		"the type in the end":  {[]string{"object " + m, "tag odd", tagger, "type commit"}, "states no type"},
		"a tag of a lying tag": {[]string{"object " + lying, "type tag", "tag odd", tagger}, "states that " + m + " is a tree, and it is a commit"},
	} {
		t.Run(name, func(t *testing.T) {
			ref := "refs/tags/" + strings.ReplaceAll(name, " ", "-")
			// Git moves no ref to a tag it cannot read, so the ref is written as a file.
			if err := os.WriteFile(w.GitDir(ref), []byte(w.RawTag(c.headers, "odd\n")+"\n"), 0o600); err != nil {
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
			if want := "the tag " + ref + " "; !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), c.says) {
				t.Errorf("the run ends with %q, expected %q and %q", err, want, c.says)
			}
		})
	}
}

// A tag that states the type its object has is judged as before.
func TestATagThatStatesTheTypeOfItsObject(t *testing.T) {
	w := solo(t)
	m := w.land(w.root, file("a.txt", "a\n"))
	w.SetRef("refs/tags/plain", w.RawTag([]string{"object " + m, "type commit", "tag plain", tagger}, "plain\n"))
	o := w.judge(m, core.Query{Tag: "refs/tags/plain"}).is(core.Valid)
	expect(t, "the commit asked for", o.report.Asked, m)
}
