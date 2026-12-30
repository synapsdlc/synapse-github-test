package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/core"
	"javafreedom.org/synapsdlc/internal/fixture"
)

// The hook of contrib/ refuses a merge that check does not find
// valid, and lets an approved branch merge (the plan after 1.0.0,
// F1). It is a comfort: Git runs it, and Git can be told not to.
func TestTheHookRefusesAnUnapprovedMerge(t *testing.T) {
	hook, err := os.ReadFile(filepath.Join("..", "..", "contrib", "pre-merge-commit"))
	if err != nil {
		t.Fatalf("the hook: %v", err)
	}
	d := soloWith(t, "sha1", passes...)
	d.Git("reset", "-q", "--hard", fixture.Target)
	//nolint:gosec // G306: a program has to be executable.
	if err := os.WriteFile(d.GitDir("hooks/pre-merge-commit"), hook, 0o700); err != nil {
		t.Fatal(err)
	}
	tools := t.TempDir()
	//nolint:gosec // G204: the go program builds this package.
	if out, err := exec.Command("go", "build", "-o", filepath.Join(tools, "synapse"), ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	merge := func(args ...string) (string, error) {
		//nolint:gosec // G204: git merges in the repository of the test.
		cmd := exec.Command("git", append([]string{"-C", d.Dir, "merge", "--no-ff", "--no-edit"}, args...)...)
		cmd.Env = []string{
			"PATH=" + tools + string(os.PathListSeparator) + os.Getenv("PATH"), "HOME=" + d.cache, "TMPDIR=" + os.TempDir(),
			"GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
			"GIT_AUTHOR_NAME=You", "GIT_AUTHOR_EMAIL=" + you, "GIT_COMMITTER_NAME=You", "GIT_COMMITTER_EMAIL=" + you,
		}
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	head := func() string { return d.Git("rev-parse", fixture.Target) }

	// A branch that nobody approved does not merge.
	tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
	out, err := merge("topic")
	if err == nil || head() != d.root {
		t.Fatalf("the hook let an unapproved branch merge: main at %s\n%s", head(), out)
	}
	says(t, out, tip+": would be invalid\n", "M4: ", "pre-merge-commit: ", "git merge --abort")
	d.Git("merge", "--abort")

	// Approved, it merges, and verify finds the merge valid.
	approval := d.branch("topic", d.ok(tip, d.root, d.alice))
	if out, err := merge("topic"); err != nil {
		t.Fatalf("the hook refused an approved branch: %v\n%s", err, out)
	}
	if parents := strings.Fields(d.Git("rev-list", "--parents", "-1", head()))[1:]; len(parents) != 2 || parents[0] != d.root || parents[1] != approval {
		t.Fatalf("main stands at %s with the parents %v", head(), parents)
	}
	d.judge(head(), core.Query{Root: d.root}).finish("", false)

	// A merge of two branches at once is none that check judges.
	base := head()
	d.branch("one", d.Commit(base, fixture.File("one.txt", "1\n")))
	d.branch("two", d.Commit(base, fixture.File("two.txt", "2\n")))
	if out, err := merge("one", "two"); err == nil || head() != base {
		t.Errorf("the hook let two branches merge at once: main at %s\n%s", head(), out)
	}
}
