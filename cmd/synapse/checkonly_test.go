package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/fixture"
)

// checkOnly runs synapse approve --check-only as someone without a
// key, who would type yes if asked. The root is named unless the
// arguments name one.
func (d *desk) checkOnly(args ...string) answer {
	d.t.Helper()
	var stdout, stderr bytes.Buffer
	s := &session{
		stdin:  strings.NewReader("yes\n"),
		stdout: &stdout,
		stderr: &stderr,
		environ: []string{
			"PATH=" + os.Getenv("PATH"),
			"HOME=" + d.cache,
			"XDG_CACHE_HOME=" + d.cache,
			"SSH_AUTH_SOCK=" + filepath.Join(d.cache, "agent"),
		},
	}
	full := []string{"approve", "-C", d.Dir, "--check-only"}
	if !strings.Contains(strings.Join(args, " "), "--root") {
		full = append(full, "--root", d.root)
	}
	status := s.run(append(full, args...))
	return answer{status, stdout.String(), stderr.String()}
}

// unsigned expects that a run with --check-only ended with the status,
// named each of the words, asked nothing and left every ref where it
// stood before. A wrong use prints the usage, which speaks of
// approvals.
func (d *desk) unsigned(a answer, status int, refs string, words ...string) {
	d.t.Helper()
	if a.status != status {
		d.t.Errorf("exit status %d, expected %d\n%s%s", a.status, status, a.out, a.errors)
	}
	if after := d.Git("for-each-ref"); after != refs {
		d.t.Errorf("the refs moved:\n%s\nbefore:\n%s", after, refs)
	}
	text := a.out + a.errors
	for _, word := range words {
		if !strings.Contains(text, word) {
			d.t.Errorf("the run does not say %q\n%s", word, text)
		}
	}
	for _, word := range []string{"Type yes", "approver", "nothing is approved"} {
		if status != exitError && strings.Contains(text, word) {
			d.t.Errorf("the run says %q, as if it could approve\n%s", word, text)
		}
	}
}

func TestTheCheckWithoutTheSignatureNeedsNoKeyAndWritesNothing(t *testing.T) {
	for _, format := range []string{"sha1", "sha256"} {
		t.Run(format, func(t *testing.T) {
			d := soloWith(t, format, passes...)
			tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n"), fixture.File("docs/guide.md", "new\n")))
			refs := d.Git("for-each-ref")
			a := d.checkOnly("topic")
			d.unsigned(a, exitValid, refs, tip, d.root, "a.txt", "docs/guide.md", "needs    maintainer", "The check passed", "nothing is signed")
			// What an approval still has to give: the role and the check.
			says(t, a.out, "an approval still has to give", "M4", "M5")
		})
	}
}

// The check of --check-only is the check of the approval: on the merge
// result, without the socket of the agent, and with the same answer.
func TestTheCheckWithoutTheSignatureIsTheCheckOfTheApproval(t *testing.T) {
	d := soloWith(t, "sha1", "sh", "-c", "test -f a.txt && test -f on-target.txt && test -z ${SSH_AUTH_SOCK+set}")
	tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
	// On the target as it stands the check fails, here and in approve.
	refs := d.Git("for-each-ref")
	d.unsigned(d.checkOnly("topic"), exitInvalid, refs, "The check failed")
	d.nothing(d.approve(d.alice, "yes\n", "topic"), exitInvalid, "topic", tip, "failed")

	d.SetTarget(d.land(d.root, fixture.File("on-target.txt", "t\n")))
	refs = d.Git("for-each-ref")
	d.unsigned(d.checkOnly("topic"), exitValid, refs, "The check passed", d.Git("rev-parse", fixture.Target))
	d.written(d.approve(d.alice, "yes\n", "topic"), "topic", tip)
}

func TestTheCheckWithoutTheSignatureShowsWhatAFailingCheckSaid(t *testing.T) {
	d := soloWith(t, "sha1", "sh", "-c", "echo the check says no; exit 3")
	d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
	d.unsigned(d.checkOnly("topic"), exitInvalid, d.Git("for-each-ref"), "the check says no", "The check failed")
}

// With a key or without the check the option has no meaning: a wrong
// use, and no check runs.
func TestTheCheckWithoutTheSignatureTakesNoKeyAndNoNoCheck(t *testing.T) {
	d := soloWith(t, "sha1", "sh", "-c", "echo the check ran")
	d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
	refs := d.Git("for-each-ref")
	for name, args := range map[string][]string{
		"a key":     {"--key", d.alice.Keys[0].File(), "topic"},
		"no check":  {"--no-check", "topic"},
		"no branch": {},
	} {
		t.Run(name, func(t *testing.T) {
			a := d.checkOnly(args...)
			d.unsigned(a, exitError, refs, "usage: synapse")
			if strings.Contains(a.out+a.errors, "the check ran") {
				t.Errorf("the check ran\n%s%s", a.out, a.errors)
			}
		})
	}
	// The option itself is known: the run above did not fail on it.
	d.unsigned(d.checkOnly("topic"), exitValid, refs, "the check ran")
}

// Where approve would run no check, --check-only runs none either and
// ends with the status 1.
func TestTheCheckWithoutTheSignatureRunsNoCheckWhereApproveRunsNone(t *testing.T) {
	ran := func(t *testing.T, a answer) {
		t.Helper()
		if strings.Contains(a.out+a.errors, "the check ran") {
			t.Errorf("the check ran\n%s%s", a.out, a.errors)
		}
	}
	t.Run("the rules refuse the change", func(t *testing.T) {
		d := soloWith(t, "sha1", "sh", "-c", "echo the check ran")
		d.branch("both", d.Commit(d.root, fixture.File("README.md", "mine\n")))
		d.SetTarget(d.land(d.root, fixture.File("README.md", "theirs\n")))
		a := d.checkOnly("both")
		d.unsigned(a, exitInvalid, d.Git("for-each-ref"), "README.md", "no check runs")
		ran(t, a)

		d.branch("old", d.root)
		a = d.checkOnly("old")
		d.unsigned(a, exitInvalid, d.Git("for-each-ref"), "M3", "no check runs")
		ran(t, a)
	})
	t.Run("the target lacks a file the check names", func(t *testing.T) {
		w := newWorld(t)
		cfg := w.one()
		cfg.Check = []string{"sh", "-c", "echo the check ran", ".synapse/limits"}
		w.found(cfg)
		w.SetTarget(w.root)
		d := newDesk(w)
		d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n"), fixture.File(".synapse/limits", "mine\n")))
		a := d.checkOnly("topic")
		d.unsigned(a, exitInvalid, d.Git("for-each-ref"), ".synapse/limits", "no regular file", "no check runs")
		ran(t, a)
	})
	t.Run("a link leaves the merge result", func(t *testing.T) {
		d := soloWith(t, "sha1", "sh", "-c", "echo the check ran")
		d.branch("topic", d.Commit(d.root, fixture.Link("README.md", "../../outside")))
		a := d.checkOnly("topic")
		d.unsigned(a, exitInvalid, d.Git("for-each-ref"), "symbolic link", "README.md", "no check runs")
		ran(t, a)
	})
	t.Run("no such branch", func(t *testing.T) {
		d := soloWith(t, "sha1", "sh", "-c", "echo the check ran")
		a := d.checkOnly("none")
		d.unsigned(a, exitError, d.Git("for-each-ref"), "no branch none")
		ran(t, a)
	})
}

// The files of the configuration that the check names are the target's
// under --check-only as well.
func TestTheCheckWithoutTheSignatureTakesItsFilesFromTheTarget(t *testing.T) {
	w := newWorld(t)
	cfg := w.one()
	cfg.Check = []string{"sh", "-c", "test $(cat $0) = theirs && test $(cat .synapse/limits) = mine", ".synapse/limits"}
	w.found(cfg, fixture.File(".synapse/limits", "theirs\n"))
	w.SetTarget(w.root)
	d := newDesk(w)
	d.branch("topic", d.Commit(d.root, fixture.File(".synapse/limits", "mine\n")))
	d.unsigned(d.checkOnly("topic"), exitValid, d.Git("for-each-ref"), "The check passed", "taken from the target")
}

func TestTheCheckWithoutTheSignatureNeedsTheRootNamedOrKept(t *testing.T) {
	d := soloWith(t, "sha1", "sh", "-c", "echo the check ran")
	d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
	other := d.Commit(d.root, fixture.File("b.txt", "b\n"))
	refs := d.Git("for-each-ref")

	a := d.checkOnly("--root", "", "topic")
	d.unsigned(a, exitNotPinned, refs, "T3")
	if strings.Contains(a.out+a.errors, "the check ran") {
		t.Errorf("the check ran without a root\n%s%s", a.out, a.errors)
	}
	if kept := d.Kept("synapse.root"); len(kept) != 0 {
		t.Errorf("the run kept the root %v", kept)
	}
	d.unsigned(d.checkOnly("--root", other, "topic"), exitRefused, refs, "T3")
	d.Keep("synapse.root", d.root)
	d.unsigned(d.checkOnly("--root", "", "topic"), exitValid, refs, "the check ran")
}

// The usage names the option. That the rules for agents name it is not
// tested: the sandbox of the check does not show AGENTS.md.
func TestTheUsageNamesTheCheckWithoutTheSignature(t *testing.T) {
	says(t, usage, "--check-only", "PDR-0010")
}
