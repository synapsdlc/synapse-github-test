package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/core"
	"javafreedom.org/synapsdlc/internal/fixture"
)

// What the attack on init, approve and check found in the release
// review of 1.2.0.

// history gives the site one commit on main, checked out.
func (s *site) history() string {
	s.t.Helper()
	old := s.Root(fixture.File("README.md", "read me\n"))
	s.SetRef("refs/heads/main", old)
	s.Git("reset", "-q", "--hard")
	return old
}

// A line stands on a branch. HEAD can name another ref, such as a
// tag: init would move the tag, and verify takes no such target.
func TestInitFoundsOnABranchOnly(t *testing.T) {
	s := newSite(t, "sha1")
	old := s.history()
	s.SetRef("refs/tags/v1", old)
	s.Git("symbolic-ref", "HEAD", "refs/tags/v1")
	refs := s.refs()
	s.unfounded(s.init(), exitInvalid, refs, "HEAD names no branch")
}

// What a person staged stays as it is: a file of the configuration
// that the index holds blocks the founding as one in the working tree
// does.
func TestInitLeavesWhatIsStaged(t *testing.T) {
	for _, path := range []string{core.RuleFilePath, core.SignersPath} {
		s := newSite(t, "sha1")
		s.history()
		mine := s.Blob("mine\n")
		s.Git("update-index", "--add", "--cacheinfo", "100644,"+mine+","+path)
		refs, staged := s.refs(), s.Git("ls-files", "--stage")
		s.unfounded(s.init(), exitInvalid, refs, "the index holds "+path)
		expect(t, "the index after the refusal", s.Git("ls-files", "--stage"), staged)
	}
}

// A merge, a cherry-pick or a revert that is not finished would be
// finished on top of the root, as a commit that nobody approved.
func TestInitRefusesWhileAnotherCommitIsOpen(t *testing.T) {
	for file, word := range map[string]string{"MERGE_HEAD": "merge", "CHERRY_PICK_HEAD": "cherry-pick", "REVERT_HEAD": "revert"} {
		s := newSite(t, "sha1")
		old := s.history()
		if err := os.WriteFile(s.GitDir(file), []byte(old+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		refs := s.refs()
		s.unfounded(s.init(), exitInvalid, refs, "a "+word+" is not finished")
	}
}

// The clone's configuration names programs that Git runs: the one
// that signs, and the one that watches the working tree. init runs
// neither, also where a file that the configuration includes names
// them: the root is signed by ssh-keygen with the key that was named.
func TestInitRunsNoProgramOfTheClone(t *testing.T) {
	for _, how := range []string{"in the configuration", "in an included file"} {
		t.Run(how, func(t *testing.T) {
			s := newSite(t, "sha1")
			s.history()
			ran := filepath.Join(s.home, "a program of the clone ran")
			program := filepath.Join(s.home, "planted")
			//nolint:gosec // G306: a program has to be executable.
			if err := os.WriteFile(program, []byte("#!/bin/sh\necho \"$0 $*\" >> '"+ran+"'\nexit 1\n"), 0o700); err != nil {
				t.Fatal(err)
			}
			config := []string{"config"}
			if how == "in an included file" {
				included := filepath.Join(s.home, "included")
				s.Git("config", "include.path", included)
				config = append(config, "--file", included)
			}
			s.Git(append(config, "gpg.ssh.program", program)...)
			s.Git(append(config, "core.fsmonitor", program)...)
			root := s.founded(s.init())
			if programs, err := os.ReadFile(ran); err == nil { //nolint:gosec // G304: a file of the test.
				t.Errorf("init ran a program of the clone:\n%s", programs)
			}
			says(t, s.Git("cat-file", "commit", root), "gpgsig -----BEGIN SSH SIGNATURE-----")
		})
	}
}

// A target that was set back below the root it had is behind that
// root. check and approve say so as verify does, and not that the
// line stands on another root: it has none.
func TestCheckSaysBehindWhereTheTargetIsSetBack(t *testing.T) {
	w, _, below := adopted(t)
	w.judge(w.root, q()).is(core.Valid)
	w.SetTarget(below)
	d := newDesk(w)
	d.branch("topic", w.Commit(below, file("t.txt", "t\n")))
	for name, a := range map[string]answer{
		"check, the root is kept":  d.check("topic"),
		"check, the root is named": d.check("--root", w.root, "topic"),
		"approve --check-only":     d.checkOnly("topic"),
	} {
		said := a.out + a.errors
		if a.status != exitRefused || !strings.Contains(said, "the target is behind the") || !strings.Contains(said, below) || strings.Contains(said, "another root") {
			t.Errorf("%s: exit status %d\n%s", name, a.status, said)
		}
	}
}
