package main

import (
	"os/exec"
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/adapter/git"
	"javafreedom.org/synapsdlc/internal/core"
	"javafreedom.org/synapsdlc/internal/fixture"
)

// What the review of increment 2a found (plan, increment 2b).

// A commit that ends directly after its tree or after a parent is no
// commit to Git. Below a tip the run gives no verdict over a history
// that Git cannot walk.
func TestACommitThatGitDoesNotRead(t *testing.T) {
	for name, headers := range map[string]func(w *world, tree string) []string{
		"ends after its tree": func(w *world, tree string) []string { return []string{"tree " + tree} },
		"ends after a parent": func(w *world, tree string) []string { return []string{"tree " + tree, "parent " + w.root} },
	} {
		t.Run(name, func(t *testing.T) {
			w := solo(t)
			broken := w.BareCommit(headers(w, w.Tree(w.root, file("a.txt", "a\n"))))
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
			if want := "the commit " + broken + " " + name + ", and Git reads no commit"; !strings.Contains(err.Error(), want) {
				t.Errorf("the run ends with %q, expected %q", err, want)
			}
		})
	}
}

// A first run has no root named or kept. Where another run keeps a
// root between its judgement and the lock, it has pinned its own
// root only if that is the one kept (T3).
func TestAFirstRunThatFindsARootKept(t *testing.T) {
	judged := func(t *testing.T) (*world, *git.Repository, *core.Report, core.Query, string) {
		w := solo(t)
		head := w.land(w.root, file("a.txt", "a\n"))
		w.SetTarget(head)
		repo, err := git.Open(w.Dir)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { repo.Close() })
		query := core.Query{Target: fixture.Target}
		report, err := core.Judge(repo, verifier, query)
		if err != nil {
			t.Fatal(err)
		}
		return w, repo, report, query, head
	}
	t.Run("another root", func(t *testing.T) {
		w, repo, report, query, _ := judged(t)
		other := w.Root(fixture.File("README.md", "another line\n"))
		w.Keep("synapse.root", other)
		keep(repo, report, query)
		if report.Verdict != core.NotPinned || exitStatus(report) != exitNotPinned {
			t.Errorf("the verdict is %q with exit status %d, expected %q: the root of the line is neither named nor kept",
				report.Verdict, exitStatus(report), core.NotPinned)
		}
		expectList(t, "the kept root", w.Kept("synapse.root"), other)
		expectList(t, "the kept head", w.Kept(fixture.HeadKey(fixture.Target)))
	})
	t.Run("the same root", func(t *testing.T) {
		w, repo, report, query, head := judged(t)
		w.Keep("synapse.root", w.root)
		keep(repo, report, query)
		if report.Verdict != core.Valid {
			t.Errorf("the verdict is %q, expected valid: the root of the line is kept", report.Verdict)
		}
		expectList(t, "the kept root", w.Kept("synapse.root"), w.root)
		expectList(t, "the kept head", w.Kept(fixture.HeadKey(fixture.Target)), head)
	})
}
