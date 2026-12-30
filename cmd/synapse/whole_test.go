package main

import (
	"os/exec"
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/core"
	"javafreedom.org/synapsdlc/internal/fixture"
)

// What the review of the whole judge found (plan, increment 2d).

// An object that starts with a line that goes on, or that names its
// tree or a parent by an id of the other object format's length, is
// no commit to Git. Below a tip the run gives no verdict over a
// history that Git cannot walk (L6).
func TestAnObjectThatGitReadsAsNoCommit(t *testing.T) {
	who := func(tree string) []string { return fixture.Headers(tree)[1:] }
	for _, format := range []string{"sha1", "sha256"} {
		other := strings.Repeat("a", 64)
		if format == "sha256" {
			other = strings.Repeat("a", 40)
		}
		says := map[string]string{
			"starts with a line that goes on": "names no tree",
			"a tree of another length":        "which is no id of this repository, and Git reads no commit",
			"a parent of another length":      "which is no id of this repository, and Git reads no commit",
		}
		for name, headers := range map[string]func(w *world, tree string) []string{
			"starts with a line that goes on": func(w *world, tree string) []string {
				return append([]string{" tree " + tree}, who(tree)...)
			},
			"a tree of another length": func(w *world, tree string) []string {
				return fixture.Headers(other)
			},
			"a parent of another length": func(w *world, tree string) []string {
				return append([]string{"tree " + tree, "parent " + other}, who(tree)...)
			},
		} {
			t.Run(format+"/"+name, func(t *testing.T) {
				w := newWorldIn(t, format)
				w.found(w.one())
				broken := w.RawCommit(headers(w, w.Tree(w.root, file("a.txt", "a\n"))), "Change\n")
				//nolint:gosec // G204: git on the test's repository.
				if out, err := exec.Command("git", "-C", w.Dir, "log", "-1", broken).CombinedOutput(); err == nil {
					t.Fatalf("Git reads the commit, the history needs one it refuses:\n%s", out)
				}
				tree := w.Tree(w.root, file("a.txt", "a\n"), file("b.txt", "b\n"))
				tip := w.RawCommit(fixture.Headers(tree, broken), "Change\n")
				w.SetTarget(w.MergeTree(w.root, w.ok(tip, w.root, w.alice), tree))
				report, err := verify(w.Dir, core.Query{Target: fixture.Target})
				if err == nil {
					t.Fatalf("the verdict %q over a history that Git cannot walk", report.Verdict)
				}
				if !strings.Contains(err.Error(), "the commit "+broken+" names ") || !strings.Contains(err.Error(), says[name]) {
					t.Errorf("the run ends with %q, expected the commit %s and %q", err, broken, says[name])
				}
			})
		}
	}
}
