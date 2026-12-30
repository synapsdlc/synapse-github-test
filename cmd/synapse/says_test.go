package main

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/fixture"
)

// What the commands say (the plan after 1.0.0, A4).

// A wrong use names its reason before the usage.
func TestAWrongUseNamesItsReason(t *testing.T) {
	for _, c := range []struct {
		args []string
		says string
	}{
		{nil, "synapse: no command is named\n"},
		{[]string{"frobnicate"}, "synapse: \"frobnicate\" is no command\n"},
		{[]string{"verify", "--force", "refs/heads/main"}, "synapse verify: flag provided but not defined: -force\n"},
		{[]string{"verify"}, "synapse verify: exactly one target is named, not 0\n"},
		{[]string{"verify", "refs/heads/main", "refs/heads/other"}, "synapse verify: exactly one target is named, not 2\n"},
		{[]string{"verify", "--commit", "a", "--tag", "b", "refs/heads/main"}, "synapse verify: --commit and --tag are not named together\n"},
		{[]string{"approve", "topic"}, "synapse approve: --key is missing\n"},
		{[]string{"approve", "--key", "k"}, "synapse approve: exactly one branch is named, not 0\n"},
		{[]string{"approve", "--sign", "topic"}, "synapse approve: flag provided but not defined: -sign\n"},
		{[]string{"approve", "--check-only", "--key", "k", "topic"}, "synapse approve: --check-only takes no key\n"},
		{[]string{"approve", "--check-only", "--no-check", "topic"}, "synapse approve: --check-only and --no-check are not named together\n"},
		{[]string{"check"}, "synapse check: exactly one branch is named, not 0\n"},
		{[]string{"check", "a", "b"}, "synapse check: exactly one branch is named, not 2\n"},
		{[]string{"check", "--force", "topic"}, "synapse check: flag provided but not defined: -force\n"},
		{[]string{"init", "--principal", "p", "--key", "k"}, "synapse init: no check is named\n"},
		{[]string{"init", "--key", "k", "--", "true"}, "synapse init: --principal is missing\n"},
		{[]string{"init", "--principal", "p", "--", "true"}, "synapse init: --key is missing\n"},
		{[]string{"init", "--principal", "p", "--key", "k", "--", ""}, "synapse init: the check names no program\n"},
	} {
		status, stdout, stderr := command(c.args...)
		if status != exitError || stdout != "" {
			t.Errorf("%q: exit status %d and the output %q", c.args, status, stdout)
		}
		if !strings.HasPrefix(stderr, c.says+"\nusage: synapse verify ") {
			t.Errorf("%q: the command says %q, expected %q and then the usage", c.args, strings.SplitN(stderr, "\n", 2)[0], c.says)
		}
	}
}

// Where the kept root or the named root refuses the line, check judged
// no merge: it says refused, not that the merge would be invalid.
func TestCheckSaysRefusedWhereTheRunIsRefused(t *testing.T) {
	d := soloWith(t, "sha1", passes...)
	d.branch("topic", d.ok(d.Commit(d.root, fixture.File("a.txt", "a\n")), d.root, d.alice))
	other := d.Commit(d.root, fixture.File("b.txt", "b\n"))
	a := d.check("--root", other, "topic")
	if a.status != exitRefused || !strings.HasSuffix(a.out, "topic: refused\n") || strings.Contains(a.out, "would be") {
		t.Errorf("exit status %d\n%s", a.status, a.out)
	}
	says(t, a.out, "refused:\n    T3: ")
	a = d.check("--root", other, "--json", "topic")
	var got struct{ Verdict string }
	if err := json.Unmarshal([]byte(a.out), &got); err != nil || got.Verdict != "refused" || a.status != exitRefused {
		t.Errorf("exit status %d, the verdict %q, %v\n%s", a.status, got.Verdict, err, a.out)
	}
	// A merge that the rules refuse was judged: it would be invalid.
	if a := d.check(d.root); a.status != wouldBeInvalid || !strings.Contains(a.out, "refused, whoever approves:\n    M3: ") || !strings.HasSuffix(a.out, ": would be invalid\n") {
		t.Errorf("the head of the target: exit status %d\n%s", a.status, a.out)
	}
}

// A run with a named root keeps nothing; the note names the kept root
// only where the clone keeps one.
func TestTheNoteOfANamedRoot(t *testing.T) {
	w := solo(t)
	w.SetTarget(w.land(w.root, file("a.txt", "a\n")))
	_, out, _ := command("verify", "-C", w.Dir, "--root", w.root, fixture.Target)
	says(t, out, "note: nothing is kept in this clone: a root is named and the clone keeps none\n")
	if strings.Contains(out, "kept root") {
		t.Errorf("the note speaks of a kept root where none is kept\n%s", out)
	}
	w.Keep("synapse.root", w.Commit(w.root, file("b.txt", "b\n")))
	_, out, _ = command("verify", "-C", w.Dir, "--root", w.root, fixture.Target)
	says(t, out, "note: nothing is kept in this clone: the named root is not the kept root\n")
	w.Keep("synapse.root", w.root)
	if _, out, _ = command("verify", "-C", w.Dir, "--root", w.root, fixture.Target); strings.Contains(out, "nothing is kept") {
		t.Errorf("the named root is the kept root, and the run says that nothing is kept\n%s", out)
	}
}

// One merge and one parent are named as one.
func TestOneIsNotSeveral(t *testing.T) {
	w := solo(t)
	m := w.land(w.root, file("a.txt", "a\n"))
	w.SetTarget(w.Commit(m, file("b.txt", "b\n")))
	_, out, _ := command("verify", "-C", w.Dir, "--root", w.root, "--key", w.alice.Keys[0].Line(), fixture.Target)
	says(t, out, "the key took part in 1 merge: "+m+"\n", "L1: a commit on the line with 1 parent is no merge\n")
	_, out, _ = command("verify", "-C", w.Dir, "--root", w.root, "--key", w.bob.Keys[0].Line(), fixture.Target)
	says(t, out, "the key took part in 0 merges\n")
}

// approve shows the words of the check so that a word with a space is
// one word, and names a submodule as one.
func TestApproveShowsTheCheckQuotedAndASubmoduleAsOne(t *testing.T) {
	d := soloWith(t, "sha1", "sh", "-c", "exit 0 # two words")
	tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n"), fixture.Module("vendor/lib", d.root)))
	a := d.approve(d.alice, "yes\n", "topic")
	d.written(a, "topic", tip)
	says(t, a.out, "check    \"sh\" \"-c\" \"exit 0 # two words\"\n", "    \"a.txt\"\n", "    \"vendor/lib\", a submodule\n")
}

// The hint for the merge names the branch in a form that the shell
// hands to Git as this branch.
func TestTheHintForTheMergeNamesTheBranchAsGitTakesIt(t *testing.T) {
	for _, name := range []string{"topic", "feature/a-b_c.1", "it's;odd", "a$HOME", "v1&v2"} {
		d := soloWith(t, "sha1", passes...)
		tip := d.branch(name, d.Commit(d.root, fixture.File("a.txt", "a\n")))
		// A tag of the same name comes first in Git's lookup of a short name.
		d.SetRef("refs/tags/"+name, d.root)
		a := d.approve(d.alice, "yes\n", name)
		head, _ := d.written(a, name, tip)
		const hint = "merge it with git merge --no-ff "
		_, word, found := strings.Cut(a.out, hint)
		if !found {
			t.Fatalf("%s: the run gives no hint\n%s", name, a.out)
		}
		word = strings.TrimSuffix(word, "\n")
		//nolint:gosec // G204: the shell reads the word as a person would paste it.
		out, err := exec.Command("sh", "-c", "git -C \"$0\" rev-parse --verify "+word, d.Dir).CombinedOutput()
		if err != nil || strings.TrimSpace(string(out)) != head {
			t.Errorf("%s: the hint names %s, which Git reads as %q (%v), expected %s", name, word, out, err, head)
		}
	}
}
