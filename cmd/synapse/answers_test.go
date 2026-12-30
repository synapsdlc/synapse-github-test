package main

import (
	"encoding/json"
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/fixture"
)

// The maintainer's answers of 2026-12-29 to the choices of A4 (the
// plan after 1.0.0).

// The hint for the merge names every branch in one form: its full ref
// name in single quotes. No name is treated apart.
func TestTheHintForTheMergeHasOneForm(t *testing.T) {
	for name, word := range map[string]string{
		"topic":    `'refs/heads/topic'`,
		"it's;odd": `'refs/heads/it'\''s;odd'`,
	} {
		d := soloWith(t, "sha1", passes...)
		tip := d.branch(name, d.Commit(d.root, fixture.File("a.txt", "a\n")))
		a := d.approve(d.alice, "yes\n", name)
		d.written(a, name, tip)
		says(t, a.out, "merge it with git merge --no-ff "+word+"\n")
	}
}

// Above an invalid root no configuration judges the change, so check
// judged no merge: it says refused, in the text and in the JSON. The
// exit status stays that of an invalid line.
func TestCheckSaysRefusedAboveAnInvalidRoot(t *testing.T) {
	w := newWorld(t)
	root := w.Root(file("README.md", "read me\n"))
	w.SetTarget(root)
	d := newDesk(w)
	d.branch("topic", d.Commit(root, fixture.File("a.txt", "a\n")))
	a := d.check("topic")
	if a.status != exitInvalid || !strings.HasSuffix(a.out, "topic: refused\n") || strings.Contains(a.out, "would be") {
		t.Errorf("exit status %d\n%s%s", a.status, a.out, a.errors)
	}
	says(t, a.out, "refused:\n    L4: ")
	a = d.check("--json", "topic")
	var got struct{ Verdict string }
	if err := json.Unmarshal([]byte(a.out), &got); err != nil || got.Verdict != "refused" || a.status != exitInvalid {
		t.Errorf("exit status %d, the verdict %q, %v\n%s", a.status, got.Verdict, err, a.out)
	}
}
