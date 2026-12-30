package main

import (
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/fixture"
)

// limitsDesk is a desk whose target holds .synapse/limits with the
// word "target" and whose check is the given one. Its branch topic
// writes "branch" there.
func limitsDesk(t *testing.T, check ...string) (*desk, string) {
	t.Helper()
	w := newWorld(t)
	cfg := w.one()
	cfg.Check = check
	w.found(cfg, fixture.File(".synapse/limits", "target\n"))
	w.SetTarget(w.root)
	d := newDesk(w)
	return d, d.branch("topic", d.Commit(d.root, fixture.File(".synapse/limits", "branch\n"), fixture.File("limits", "branch\n"), fixture.File("docs/.synapse/limits", "branch\n")))
}

// A word of the check is read as a path: every spelling that leads
// below .synapse names the file of the target, and not the one that
// the branch brings (the plan after 1.0.0, I4).
func TestEverySpellingBelowTheConfigurationIsTakenFromTheTarget(t *testing.T) {
	for _, word := range []string{"./.synapse/limits", ".synapse//limits", ".synapse/./limits", "x/../.synapse/limits", ".synapse/x/../limits", "././/.synapse/limits"} {
		t.Run(word, func(t *testing.T) {
			d, tip := limitsDesk(t, "sh", "-c", "test $(cat $0) = target", word)
			a := d.approve(d.alice, "yes\n", "topic")
			d.written(a, "topic", tip)
			says(t, a.out, `".synapse/limits" is taken from the target`)
		})
	}
}

// So is the path after the = of an option, and the option keeps its
// name before the file of the target.
func TestThePathOfAnOptionIsTakenFromTheTarget(t *testing.T) {
	for _, word := range []string{"--limits=.synapse/limits", "--limits=./.synapse/limits", "LIMITS=x/../.synapse/limits"} {
		t.Run(word, func(t *testing.T) {
			name, _, _ := strings.Cut(word, "=")
			d, tip := limitsDesk(t, "sh", "-c", "test ${0%%=*} = "+name+" && test $(cat ${0#*=}) = target", word)
			a := d.approve(d.alice, "yes\n", "topic")
			d.written(a, "topic", tip)
			says(t, a.out, `".synapse/limits" is taken from the target`)
		})
	}
}

// A spelling that the target does not hold as a regular file runs no
// check, as the plain spelling does.
func TestNoSpellingReadsWhatTheTargetLacks(t *testing.T) {
	for _, word := range []string{"./.synapse/absent", "--limits=.synapse/absent", "x/../.synapse/absent", ".synapse/*", "--exclude=.synapse/*"} {
		t.Run(word, func(t *testing.T) {
			d, tip := limitsDesk(t, "sh", "-c", "echo the check ran", word)
			a := d.approve(d.alice, "yes\n", "topic")
			d.nothing(a, exitInvalid, "topic", tip, "no regular file")
			if strings.Contains(a.out+a.errors, "the check ran") {
				t.Errorf("the check ran\n%s%s", a.out, a.errors)
			}
		})
	}
}

// A word that leads elsewhere stays the word it is, and names the
// file of the merge result.
func TestAWordThatLeadsElsewhereIsNotTakenFromTheTarget(t *testing.T) {
	for _, word := range []string{"docs/.synapse/limits", ".synapse/../limits", "--limits=docs/.synapse/limits", ".synapsed", "/.synapse/limits=x"} {
		t.Run(word, func(t *testing.T) {
			d, tip := limitsDesk(t, "sh", "-c", "echo the check ran", word)
			a := d.approve(d.alice, "yes\n", "topic")
			d.written(a, "topic", tip)
			if strings.Contains(a.out, "from the target") {
				t.Errorf("the word %q was taken from the target\n%s", word, a.out)
			}
		})
	}
}
