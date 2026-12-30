package main

import (
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/fixture"
)

// What the developer who arrives found in the release review of
// 1.4.0: refusals that named no next step.

// A line that does not hold the kept head is refused by L7. The
// text names the way on for a target that was set back on purpose.
func TestARefusalByTheKeptHeadNamesTheWayOn(t *testing.T) {
	const way = "git config --local --unset synapse." + fixture.Target + ".head"
	w := solo(t)
	one := w.land(w.root, file("a.txt", "a\n"))
	two := w.land(one, file("b.txt", "b\n"))
	w.SetTarget(two)
	if status, out, errs := command("verify", "-C", w.Dir, fixture.Target); status != exitValid || strings.Contains(out, "git config") {
		t.Fatalf("the first run: exit status %d\n%s%s", status, out, errs)
	}

	// The target is behind the kept head.
	w.SetTarget(one)
	status, out, _ := command("verify", "-C", w.Dir, fixture.Target)
	expect(t, "the status of a target that is behind", status, exitRefused)
	says(t, out, "L7: the target is behind", way, "docs/verify.md")

	// The target stands on another line than the kept head.
	w.SetTarget(w.land(one, file("c.txt", "c\n")))
	status, out, _ = command("verify", "-C", w.Dir, fixture.Target)
	expect(t, "the status of a line without the kept head", status, exitRefused)
	says(t, out, "L7: the line does not hold the kept head "+two, way, "docs/verify.md")

	// check and approve say it as well.
	d := newDesk(w)
	tip := d.branch("topic", d.Commit(d.Git("rev-parse", fixture.Target), fixture.File("d.txt", "d\n")))
	a := d.check("topic")
	says(t, a.out+a.errors, way)
	a = d.approve(d.alice, "yes\n", "--root", "", "topic")
	d.nothing(a, exitRefused, "topic", tip, "L7", way)
}

// A target that the clone does not hold as a branch and a remote
// does: check and approve name the option that names it.
func TestATargetOfARemoteNamesTheOption(t *testing.T) {
	d := soloWith(t, "sha1", passes...)
	tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
	d.SetRef("refs/remotes/origin/trunk", d.root)
	const hint = "--target refs/remotes/origin/trunk"

	a := d.check("--target", "refs/heads/trunk", "topic")
	expect(t, "the status of check", a.status, exitError)
	says(t, a.errors, "the repository holds no ref refs/heads/trunk", hint)
	a = d.approve(d.alice, "yes\n", "--target", "refs/heads/trunk", "topic")
	d.nothing(a, exitError, "topic", tip, "the repository holds no ref refs/heads/trunk", hint)

	// A target that nobody holds says what it said.
	a = d.check("--target", "refs/heads/none", "topic")
	says(t, a.errors, "the repository holds no ref refs/heads/none")
	if strings.Contains(a.errors, "--target") {
		t.Errorf("check names an option for a target that no remote holds:\n%s", a.errors)
	}
	// The named remote branch is judged.
	a = d.check("--target", "refs/remotes/origin/trunk", "topic")
	expect(t, "the status with the target of the remote", a.status, wouldBeInvalid)
}

// A check that failed with a file of the target says so in its last
// line: a change of that file takes effect after its merge.
func TestAFailedCheckNamesTheFilesOfTheTarget(t *testing.T) {
	d, tip := limitsDesk(t, "sh", "-c", "exit 1", ".synapse/limits")
	a := d.approve(d.alice, "yes\n", "topic")
	d.nothing(a, exitInvalid, "topic", tip)
	last := strings.TrimSuffix(a.errors, "\n")
	last = last[strings.LastIndex(last, "\n")+1:]
	says(t, last, "nothing is approved: the check failed", `".synapse/limits"`, "of the target", "after its merge")

	// A check that names no such file says what it said.
	d = soloWith(t, "sha1", "sh", "-c", "exit 1")
	tip = d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
	a = d.approve(d.alice, "yes\n", "topic")
	d.nothing(a, exitInvalid, "topic", tip)
	if !strings.HasSuffix(a.errors, "nothing is approved: the check failed\n") {
		t.Errorf("the run ends with\n%s", a.errors)
	}
}

// approve of <remote>/<branch> names the command that makes the
// branch under its own name, not under the name of the remote.
func TestApproveOfARemoteNameMakesTheBranchUnderItsOwnName(t *testing.T) {
	d := soloWith(t, "sha1", passes...)
	d.SetRef("refs/remotes/origin/team/feature", d.Commit(d.root, fixture.File("a.txt", "a\n")))
	a := d.approve(d.alice, "yes\n", "origin/team/feature")
	expect(t, "the status", a.status, exitError)
	says(t, a.errors, "git branch 'team/feature' 'refs/remotes/origin/team/feature'")
	if strings.Contains(a.errors, "'origin/team/feature'") {
		t.Errorf("approve makes a branch with the name of the remote in it:\n%s", a.errors)
	}
}

// Above a commit that is no merge, verify says how its content is
// kept before the line is set back.
func TestTheWayBackKeepsTheCommit(t *testing.T) {
	w := solo(t)
	good := w.land(w.root, file("a.txt", "a\n"))
	plain := w.Commit(good, file("b.txt", "b\n"))
	w.SetTarget(plain)
	_, out, _ := command("verify", "-C", w.Dir, "--root", w.root, fixture.Target)
	says(t, out, "git branch <name> "+plain, "git reset --hard "+good)
}
