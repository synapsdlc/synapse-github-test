package main

import (
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/core"
	"javafreedom.org/synapsdlc/internal/fixture"
)

// What the review before release 1.2.0 found in what the commands
// say.

// Signers that an earlier attempt left at the head, without a rule
// file, found no line: init says what to do with them and does not
// speak of a line that is founded.
func TestInitSaysWhatToDoWithSignersLeftAlone(t *testing.T) {
	s := newSite(t, "sha1")
	old := s.Root(fixture.File("README.md", "read me\n"), fixture.File(core.SignersPath, "left over\n"))
	s.SetRef("refs/heads/main", old)
	s.Git("reset", "-q", "--hard")
	refs := s.refs()
	a := s.init()
	s.unfounded(a, exitInvalid, refs, core.SignersPath, "remove", "commit")
	if strings.Contains(a.errors, "founded once") {
		t.Errorf("init speaks of a line that is founded:\n%s", a.errors)
	}
}

// The help of verify names both answers that end with the status 5.
func TestTheHelpNamesBothAnswersOfTheStatusFive(t *testing.T) {
	if !strings.Contains(usage, "5 not on the line or below the root") {
		t.Error("the usage of verify does not say that the status 5 is also \"below the root\"")
	}
}
