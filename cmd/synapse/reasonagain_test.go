package main

import (
	"testing"
)

// What the release review of 1.2.0 left (the plan after 1.0.0, E1).

// The usage is longer than a screen, and the reason of a wrong use
// scrolls away above it: the reason stands once more after the whole
// usage, as the last line.
func TestAWrongUseRepeatsItsReasonAfterTheUsage(t *testing.T) {
	for _, c := range []struct {
		args []string
		says string
	}{
		{nil, "synapse: no command is named\n"},
		{[]string{"frobnicate"}, "synapse: \"frobnicate\" is no command\n"},
		{[]string{"verify"}, "synapse verify: exactly one target is named, not 0\n"},
		{[]string{"approve", "topic"}, "synapse approve: --key is missing\n"},
		{[]string{"approve", "--check-only", "--key", "k", "topic"}, "synapse approve: --check-only takes no key\n"},
		{[]string{"check", "--force", "topic"}, "synapse check: flag provided but not defined: -force\n"},
		{[]string{"init", "--principal", "p", "--key", "k"}, "synapse init: no check is named\n"},
	} {
		status, stdout, stderr := command(c.args...)
		if status != exitError || stdout != "" {
			t.Errorf("%q: exit status %d and the output %q", c.args, status, stdout)
		}
		if expected := c.says + "\n" + usage + "\n" + c.says; stderr != expected {
			t.Errorf("%q: the command says\n%s\nexpected the reason, the whole usage and the reason again:\n%s", c.args, stderr, expected)
		}
	}
}
