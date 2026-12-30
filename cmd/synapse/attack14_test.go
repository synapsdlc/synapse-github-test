package main

import (
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/fixture"
)

// What the attack on 1.4.0 found (the plan after 1.0.0, section J).

// A word of the check that names the directory .synapse itself, in
// any spelling and after the = of an option, names the directory as
// the target holds it: the check runs, as it ran in 1.3.0, and reads
// there no file of the branch (J2).
func TestAWordThatNamesTheDirectoryIsTakenFromTheTarget(t *testing.T) {
	for _, word := range []string{".synapse", ".synapse/", "--exclude-dir=.synapse", "--skip=./.synapse", "x/../.synapse/."} {
		t.Run(word, func(t *testing.T) {
			d, tip := limitsDesk(t, "sh", "-c", "test $(cat ${0#*=}/limits) = target", word)
			a := d.approve(d.alice, "yes\n", "topic")
			d.written(a, "topic", tip)
			says(t, a.out, `".synapse" is taken from the target, not from the branch`)
		})
	}
}

// So is a directory below it, with the files it holds at any depth;
// a file that only the branch brings is not there.
func TestADirectoryBelowTheConfigurationIsTakenFromTheTarget(t *testing.T) {
	w := newWorld(t)
	cfg := w.one()
	cfg.Check = []string{"sh", "-c", "test $(cat $0/deep/limits) = target && test -x $0/run && ! test -e $0/new", "./.synapse/d"}
	w.found(cfg, fixture.File(".synapse/d/deep/limits", "target\n"), fixture.Edit{Path: ".synapse/d/run", Mode: "100755", Content: "#!/bin/sh\n"})
	w.SetTarget(w.root)
	d := newDesk(w)
	tip := d.branch("topic", d.Commit(d.root, fixture.File(".synapse/d/deep/limits", "branch\n"), fixture.File(".synapse/d/new", "branch\n")))
	a := d.approve(d.alice, "yes\n", "topic")
	d.written(a, "topic", tip)
	says(t, a.out, `".synapse/d" is taken from the target, not from the branch`)
}

// The note by W1 says which commit the approval below the tip
// approves, and an approval there that names another commit is not
// noted: nobody approved what lies below this tip (J5).
func TestTheNoteOfAnApprovalBelowTheTipNamesWhatItApproves(t *testing.T) {
	d := soloWith(t, "sha1", passes...)
	first := d.Commit(d.root, fixture.File("a.txt", "a\n"))
	approved := d.ok(first, d.root, d.alice)
	d.branch("topic", d.Commit(approved, fixture.File("b.txt", "b\n")))
	a := d.check("topic")
	says(t, a.out, "note     W1: the commit "+approved+" below the tip is an approval of "+first)

	other := d.Approve(first, fixture.Approval{By: d.alice, Roles: []string{"maintainer"}, Target: d.root, Tip: d.root})
	d.branch("copied", d.Commit(other, fixture.File("b.txt", "b\n")))
	a = d.check("copied")
	if strings.Contains(a.out, "W1") {
		t.Errorf("check notes an approval that names another commit:\n%s", a.out)
	}
}

// The way back of verify says where its command is run, and names
// none for the branch of a remote, which is pushed (J4).
func TestTheWayBackSaysWhereItIsRun(t *testing.T) {
	w := solo(t)
	good := w.land(w.root, file("a.txt", "a\n"))
	plain := w.Commit(good, file("b.txt", "b\n"))
	w.SetTarget(plain)
	_, out, _ := command("verify", "-C", w.Dir, "--root", w.root, fixture.Target)
	says(t, out, "with the branch of the line checked out and nothing uncommitted", "git reset --hard "+good)

	w.SetRef("refs/remotes/origin/main", plain)
	_, out, _ = command("verify", "-C", w.Dir, "--root", w.root, "refs/remotes/origin/main")
	says(t, out, "note: the last valid head of the line is "+good+"\n", "it is pushed")
	if strings.Contains(out, "git reset") {
		t.Errorf("verify names a reset for the branch of a remote:\n%s", out)
	}
}

// approve of HEAD names no command that makes a branch HEAD from the
// head of a remote (J6).
func TestApproveOfHEADMakesNoBranchOfThatName(t *testing.T) {
	d := soloWith(t, "sha1", passes...)
	d.SetRef("refs/remotes/origin/HEAD", d.root)
	a := d.approve(d.alice, "yes\n", "HEAD")
	expect(t, "the status", a.status, exitError)
	if strings.Contains(a.errors, "git branch") || strings.Contains(a.errors, "origin/HEAD") {
		t.Errorf("approve names the head of a remote as a branch:\n%s", a.errors)
	}
}
