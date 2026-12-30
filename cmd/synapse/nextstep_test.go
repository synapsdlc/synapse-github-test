package main

import (
	"encoding/json"
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/fixture"
)

// Texts that left a person without the next step (the plan after
// 1.0.0, H3 and I7).

// verify of an invalid line names the last valid head, and above a
// commit that is no merge the way back.
func TestVerifyNamesTheLastValidHead(t *testing.T) {
	w := solo(t)
	good := w.land(w.root, file("a.txt", "a\n"))
	w.SetTarget(good)
	_, out, _ := command("verify", "-C", w.Dir, "--root", w.root, fixture.Target)
	if strings.Contains(out, "last valid head") {
		t.Errorf("a valid line names a last valid head:\n%s", out)
	}

	// A merge that nobody approved.
	w.SetTarget(w.Merge(good, w.Commit(good, file("b.txt", "b\n"))))
	status, out, _ := command("verify", "-C", w.Dir, "--root", w.root, fixture.Target)
	expect(t, "the status", status, exitInvalid)
	says(t, out, "note: the last valid head of the line is "+good+"\n")
	if strings.Contains(out, "git reset") {
		t.Errorf("verify names the way back of a commit that is no merge, and the line holds none:\n%s", out)
	}

	// A commit that is no merge (L1).
	w.SetTarget(w.Commit(good, file("b.txt", "b\n")))
	status, out, _ = command("verify", "-C", w.Dir, "--root", w.root, fixture.Target)
	expect(t, "the status", status, exitInvalid)
	says(t, out, "note: the last valid head of the line is "+good+"\n", "git reset --hard "+good, "git merge --no-ff")

	// The JSON holds the verdicts and none of this.
	_, out, _ = command("verify", "-C", w.Dir, "--root", w.root, "--json", fixture.Target)
	if strings.Contains(out, "last valid head") || strings.Contains(out, "git reset") {
		t.Errorf("the JSON holds the hint:\n%s", out)
	}
}

// A name that is no branch of the clone and is a branch of a remote:
// check and approve name the full ref.
func TestANameOfARemoteBranchNamesTheFullRef(t *testing.T) {
	d := soloWith(t, "sha1", passes...)
	tip := d.Commit(d.root, fixture.File("a.txt", "a\n"))
	d.SetRef("refs/remotes/origin/feature", tip)
	d.SetRef("refs/remotes/fork/team/feature", tip)
	d.SetRef("refs/remotes/origin/another-feature", tip)

	a := d.check("feature")
	expect(t, "the status of check", a.status, exitError)
	says(t, a.errors, "the repository holds no ref refs/heads/feature", "refs/remotes/origin/feature")
	if strings.Contains(a.errors, "another-feature") || strings.Contains(a.errors, "team/feature") {
		t.Errorf("check names a remote branch of another name:\n%s", a.errors)
	}
	a = d.check("origin/feature")
	expect(t, "the status of check", a.status, exitError)
	says(t, a.errors, "refs/remotes/origin/feature")
	// The full ref is judged.
	a = d.check("refs/remotes/origin/feature")
	expect(t, "the status of check with the full ref", a.status, wouldBeInvalid)

	a = d.approve(d.alice, "yes\n", "feature")
	expect(t, "the status of approve", a.status, exitError)
	says(t, a.errors, "the repository holds no branch feature", "refs/remotes/origin/feature", "git branch ")

	// A name that no remote holds either says what it said.
	a = d.check("none")
	says(t, a.errors, "the repository holds no ref refs/heads/none")
	if strings.Contains(a.errors, "remote") {
		t.Errorf("check speaks of a remote for a name that none holds:\n%s", a.errors)
	}
}

// A commit above an approval is the tip, and the approval below it
// counts for nothing: check says that it lies there.
func TestCheckSaysThatAnApprovalLiesBelowTheTip(t *testing.T) {
	d := soloWith(t, "sha1", passes...)
	approved := d.ok(d.Commit(d.root, fixture.File("a.txt", "a\n")), d.root, d.alice)
	above := d.branch("topic", d.Commit(approved, fixture.File("b.txt", "b\n")))
	text := "the commit " + approved + " below the tip is an approval"

	a := d.check("topic")
	expect(t, "the status", a.status, wouldBeInvalid)
	says(t, a.out, "note     W1: "+text, "approve the tip")
	a = d.check("--json", "topic")
	var got struct {
		Tip  string
		Note *struct{ Rule, Text string }
	}
	if err := json.Unmarshal([]byte(a.out), &got); err != nil {
		t.Fatalf("%v\n%s", err, a.out)
	}
	expect(t, "the tip", got.Tip, above)
	if got.Note == nil || got.Note.Rule != "W1" || !strings.HasPrefix(got.Note.Text, text) {
		t.Errorf("the JSON holds no note by W1:\n%s", a.out)
	}

	// approve shows it and signs: the note refuses nothing.
	ap := d.approve(d.alice, "yes\n", "topic")
	d.written(ap, "topic", above)
	says(t, ap.out, "note     W1: "+text)
	// Approved again, nothing is to be said.
	a = d.check("topic")
	expect(t, "the status once approved", a.status, wouldBeValid)
	if strings.Contains(a.out, "note ") {
		t.Errorf("check holds a note of a tip that is approved:\n%s", a.out)
	}
}

// approve of the target itself says that the branch of the change
// is named.
func TestApproveOfTheTargetAsksForTheBranchOfTheChange(t *testing.T) {
	d := soloWith(t, "sha1", passes...)
	main := strings.TrimPrefix(fixture.Target, "refs/heads/")
	d.nothing(d.approve(d.alice, "yes\n", main), exitInvalid, main, d.root, "M3", "is the target itself", "name the branch of the change")
	// Another branch at the head of the target is not the target.
	d.branch("same", d.root)
	a := d.approve(d.alice, "yes\n", "same")
	d.nothing(a, exitInvalid, "same", d.root, "M3")
	if strings.Contains(a.out+a.errors, "the target itself") {
		t.Errorf("approve takes another branch for the target:\n%s%s", a.out, a.errors)
	}
}

// approve ends with the target that the merge goes into and the
// command of the merge, which stays the last word (I7).
func TestApproveNamesTheTargetOfTheMerge(t *testing.T) {
	d := soloWith(t, "sha1", passes...)
	tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
	a := d.approve(d.alice, "yes\n", "topic")
	d.written(a, "topic", tip)
	if !strings.HasSuffix(a.out, "the merge goes into the target "+fixture.Target+"\nnothing is missing: merge it with git merge --no-ff 'refs/heads/topic'\n") {
		t.Errorf("the run does not end with the target of the merge:\n%s", a.out)
	}
}
