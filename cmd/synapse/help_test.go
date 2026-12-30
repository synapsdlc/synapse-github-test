package main

import (
	"regexp"
	"testing"
)

// A person who asks how synapse is used, or which version it is, gets
// the answer and no error (the review before release 1.1.0).

func TestHelpIsNoWrongUse(t *testing.T) {
	for _, args := range [][]string{
		{"help"}, {"--help"}, {"-h"},
		{"verify", "--help"}, {"approve", "-h"}, {"init", "--help"}, {"check", "--help"},
	} {
		status, stdout, stderr := command(args...)
		if status != exitValid || stdout != usage || stderr != "" {
			t.Errorf("%q: exit status %d, expected 0 and the usage on the standard output alone\n%s%s", args, status, stdout, stderr)
		}
	}
}

// A word of the check that reads like a question for help belongs to
// the check.
func TestHelpAfterTheTwoDashesBelongsToTheCheck(t *testing.T) {
	_, stdout, _ := command("init", "--principal", "a@example.org", "--", "--help")
	if stdout == usage {
		t.Error("init took a word of the check for a question")
	}
}

func TestTheVersionIsNamed(t *testing.T) {
	named := regexp.MustCompile(`^synapse \S[^\n]*\n$`)
	for _, arg := range []string{"version", "--version"} {
		status, stdout, stderr := command(arg)
		if status != exitValid || !named.MatchString(stdout) || stderr != "" {
			t.Errorf("%s: exit status %d, expected 0 and one line that names the version\n%s%s", arg, status, stdout, stderr)
		}
	}
}
