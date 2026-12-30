package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/core"
	"javafreedom.org/synapsdlc/internal/fixture"
)

// The option --yes takes the place of the typed line yes (G6 of
// docs/plan-after-1.0.md): the run shows what it shows, runs the
// check and signs without the question. Every refusal stays.

// input is the input of a run that is to read nothing: it holds the
// line yes and remembers whether it was read.
type input struct {
	line io.Reader
	read bool
}

func (i *input) Read(p []byte) (int, error) {
	i.read = true
	return i.line.Read(p)
}

// approveYes runs synapse approve --yes with the key of the person.
// The input holds the line yes; the run is to leave it unread.
func (d *desk) approveYes(by *fixture.Person, args ...string) (answer, *input) {
	d.t.Helper()
	var stdout, stderr bytes.Buffer
	in := &input{line: strings.NewReader("yes\n")}
	s := &session{
		stdin:  in,
		stdout: &stdout,
		stderr: &stderr,
		environ: []string{
			"PATH=" + os.Getenv("PATH"),
			"HOME=" + d.cache,
			"XDG_CACHE_HOME=" + d.cache,
			"SSH_AUTH_SOCK=" + filepath.Join(d.cache, "agent"),
		},
	}
	full := []string{"approve", "-C", d.Dir, "--key", by.Keys[0].File(), "--yes"}
	if !strings.Contains(strings.Join(args, " "), "--root") {
		full = append(full, "--root", d.root)
	}
	status := s.run(append(full, args...))
	return answer{status, stdout.String(), stderr.String()}, in
}

// unasked expects that the run read nothing from its input and wrote
// no question.
func (d *desk) unasked(a answer, in *input) {
	d.t.Helper()
	if in.read {
		d.t.Errorf("the run read from its input\n%s%s", a.out, a.errors)
	}
	if text := a.out + a.errors; strings.Contains(text, "Type yes") || strings.Contains(text, "you did not type yes") {
		d.t.Errorf("the run speaks of a typed line\n%s", text)
	}
}

func TestWithYesTheRunSignsWithoutTheQuestion(t *testing.T) {
	for _, format := range []string{"sha1", "sha256"} {
		t.Run(format, func(t *testing.T) {
			d := soloWith(t, format, "sh", "-c", "echo the check ran")
			tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n"), fixture.File("docs/guide.md", "new\n")))
			a, in := d.approveYes(d.alice, "topic")
			approval, object := d.written(a, "topic", tip)
			d.unasked(a, in)
			// What a run shows, and the check.
			says(t, a.out, tip, d.root, "a.txt", "docs/guide.md", "needs    maintainer", "approver "+d.alice.Name,
				"The check passed. What you approve:", "check    pass", "nothing is missing after this approval")
			says(t, a.out+a.errors, "the check ran")
			// The approval is the one a typed yes writes.
			says(t, object, "\n\nApprove "+tip+"\n\nApproves: "+tip+"\nTarget: "+d.root+"\nRole: maintainer\nCheck: pass\nApprover: "+d.alice.Name+"\n\n-----BEGIN SSH SIGNATURE-----\n")
			o := d.merged("topic")
			o.finish("", false)
			if got := o.commit(o.report.Head).Approval; len(got) != 1 || got[0].ID != approval || !got[0].Counts {
				t.Errorf("the merge does not stand on the approval %s\n%s", approval, o.text())
			}
		})
	}
}

// Without the option the run asks as before, and the option is no
// answer of its own: the question stands on the standard error.
func TestWithoutYesTheRunAsks(t *testing.T) {
	d := soloWith(t, "sha1", passes...)
	tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
	a := d.approve(d.alice, "", "topic")
	d.nothing(a, exitInvalid, "topic", tip, "Type yes", "you did not type yes")
	// The same branch with the option: no question.
	b, in := d.approveYes(d.alice, "topic")
	d.written(b, "topic", tip)
	d.unasked(b, in)
}

func TestWithYesAndWithoutTheCheckTheApprovalSaysNone(t *testing.T) {
	d := soloWith(t, "sha1", "false")
	tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
	a, in := d.approveYes(d.alice, "--no-check", "topic")
	_, object := d.written(a, "topic", tip)
	d.unasked(a, in)
	says(t, object, "Check: none\n")
	says(t, a.out, "check    none: it was not run", "M5")
	d.merged("topic").is(core.Invalid).invalid(d.Git("rev-parse", fixture.Target), "M5")
}

// Every refusal stays, with its exit status, and the option is the
// reason of none: each run below gets as far as its refusal.
func TestWithYesEveryRefusalStays(t *testing.T) {
	// refused expects the refusal and that the option was read as one:
	// a run that did not know it would end as a wrong use.
	refused := func(d *desk, a answer, in *input, status int, branch, before string, words ...string) {
		d.t.Helper()
		d.nothing(a, status, branch, before, words...)
		d.unasked(a, in)
		if strings.Contains(a.out+a.errors, "usage: synapse") {
			d.t.Errorf("the run ended as a wrong use\n%s%s", a.out, a.errors)
		}
	}
	t.Run("the check fails", func(t *testing.T) {
		d := soloWith(t, "sha1", "sh", "-c", "echo the check says no; exit 3")
		tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
		a, in := d.approveYes(d.alice, "topic")
		refused(d, a, in, exitInvalid, "topic", tip, "the check says no", "nothing is approved: the check failed")
	})
	t.Run("the rules refuse the change", func(t *testing.T) {
		d := soloWith(t, "sha1", "sh", "-c", "echo the check ran")
		tip := d.branch("both", d.Commit(d.root, fixture.File("README.md", "mine\n")))
		d.SetTarget(d.land(d.root, fixture.File("README.md", "theirs\n")))
		a, in := d.approveYes(d.alice, "both")
		refused(d, a, in, exitInvalid, "both", tip, "nothing is approved", "README.md")
		if strings.Contains(a.out+a.errors, "the check ran") {
			t.Errorf("the check ran\n%s%s", a.out, a.errors)
		}
	})
	t.Run("the person cannot give it", func(t *testing.T) {
		d, carol := teams(t)
		tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
		a, in := d.approveYes(carol, "topic")
		refused(d, a, in, exitInvalid, "topic", tip, "holds no role")
		stranger := d.Person("dave@example.org")
		a, in = d.approveYes(stranger, "topic")
		refused(d, a, in, exitInvalid, "topic", tip, "signers")
		// A second approval of the same person adds nothing.
		a, in = d.approveYes(d.alice, "topic")
		first, _ := d.written(a, "topic", tip)
		d.unasked(a, in)
		a, in = d.approveYes(d.alice, "topic")
		refused(d, a, in, exitInvalid, "topic", first, "nothing is missing that")
	})
	t.Run("the root", func(t *testing.T) {
		d := soloWith(t, "sha1", passes...)
		tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
		other := d.Commit(d.root, fixture.File("b.txt", "b\n"))
		a, in := d.approveYes(d.alice, "--root", "", "topic")
		refused(d, a, in, exitNotPinned, "topic", tip, "T3")
		a, in = d.approveYes(d.alice, "--root", other, "topic")
		refused(d, a, in, exitRefused, "topic", tip, "T3")
	})
	t.Run("the tip is the head of the target", func(t *testing.T) {
		d := soloWith(t, "sha1", passes...)
		d.branch("old", d.root)
		a, in := d.approveYes(d.alice, "old")
		refused(d, a, in, exitInvalid, "old", d.root, "M3")
	})
}

// The check alone signs nothing, so there is nothing to say yes to:
// a wrong use, and no check runs.
func TestYesWithTheCheckAloneIsAWrongUse(t *testing.T) {
	d := soloWith(t, "sha1", "sh", "-c", "echo the check ran")
	d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
	refs := d.Git("for-each-ref")
	a := d.checkOnly("--yes", "topic")
	d.unsigned(a, exitError, refs, "--check-only signs nothing, so it takes no --yes", "usage: synapse")
	if strings.Contains(a.out+a.errors, "the check ran") {
		t.Errorf("the check ran\n%s%s", a.out, a.errors)
	}
}

// The option takes no word: what follows it is the branch.
func TestYesTakesNoWord(t *testing.T) {
	d := soloWith(t, "sha1", passes...)
	tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
	a, in := d.approveYes(d.alice, "topic", "more")
	d.nothing(a, exitError, "topic", tip, "exactly one branch is named, not 2")
	d.unasked(a, in)
}

func TestTheUsageNamesYes(t *testing.T) {
	says(t, usage, "  --yes ", "sign without the question")
}
