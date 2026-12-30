package main

import (
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/fixture"
)

// Three texts that the release review of 1.2.0 left (the plan after
// 1.0.0, E3).

// The line `below` of verify says below what the commits lie and
// what they are.
func TestVerifySaysWhatLiesBelowTheRoot(t *testing.T) {
	w, _, _ := adopted(t)
	w.SetTarget(w.land(w.root, file("a.txt", "a\n")))
	_, out, _ := command("verify", "-C", w.Dir, "--root", w.root, fixture.Target)
	says(t, out, "below  the root: 2 commits of the line, the history from before it, not judged\n")
}

// approve speaks of a push only in a clone that has a remote.
func TestApproveSpeaksOfAPushOnlyWithARemote(t *testing.T) {
	const alone = "nothing is missing: merge it with git merge --no-ff "
	const pushed = "nothing is missing: push the branch and merge it with git merge --no-ff "
	d := soloWith(t, "sha1", passes...)
	tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
	a := d.approve(d.alice, "yes\n", "topic")
	d.written(a, "topic", tip)
	if !strings.Contains(a.out, alone) || strings.Contains(a.out, "push") {
		t.Errorf("a clone without a remote: the run says\n%s", a.out)
	}

	d = soloWith(t, "sha1", passes...)
	d.Git("remote", "add", "origin", "ssh://git@forge.example.org/project.git")
	tip = d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
	a = d.approve(d.alice, "yes\n", "topic")
	d.written(a, "topic", tip)
	says(t, a.out, pushed)
}

// The help of init names both answers of the status 2: the command
// could not run, or verify would give no verdict on the line that the
// branch holds. A line that is founded already is the status 1.
func TestTheHelpOfInitNamesBothAnswersOfTheStatusTwo(t *testing.T) {
	says(t, initUsage, "1 nothing is founded, also where\nthe line is founded already, 2 the command could not run or verify\nwould give no verdict on the branch.\n")
}
