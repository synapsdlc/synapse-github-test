package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/core"
	"javafreedom.org/synapsdlc/internal/fixture"
)

// check runs synapse check in the world's repository.
func (d *desk) check(args ...string) answer {
	d.t.Helper()
	status, out, errors := command(append([]string{"check", "-C", d.Dir}, args...)...)
	return answer{status, out, errors}
}

// The exit statuses of check that are not those of verify.
const (
	wouldBeValid   = exitValid
	wouldBeInvalid = exitInvalid
)

func TestCheckNamesWhatIsMissing(t *testing.T) {
	d, _ := teams(t)
	tip := d.branch("topic", d.Commit(d.root, fixture.File("docs/guide.md", "new\n"), fixture.File("a.txt", "a\n")))

	a := d.check("topic")
	if a.status != wouldBeInvalid {
		t.Fatalf("exit status %d\n%s%s", a.status, a.out, a.errors)
	}
	says(t, a.out, d.root, tip, "docs/guide.md", "a.txt", "M4", "covers the role docs, maintainer", "M5", "F2", "would be invalid")

	// Alice approves without the check: her role is covered, the rest is open.
	one := d.branch("topic", d.Approve(tip, fixture.Approval{By: d.alice, Roles: []string{"maintainer"}, Target: d.root, Check: "none"}))
	a = d.check("topic")
	says(t, a.out, one, d.alice.Name, "M4", "covers the role docs", "M5", "F2")
	if a.status != wouldBeInvalid || strings.Contains(a.out, "covers the role docs, maintainer") {
		t.Errorf("after the first approval: exit status %d\n%s", a.status, a.out)
	}

	// Bob approves with the check: nothing is missing.
	d.branch("topic", d.ok(one, d.root, d.bob, "docs"))
	a = d.check("topic")
	if a.status != wouldBeValid || strings.Contains(a.out, "M4") || strings.Contains(a.out, "M5") || strings.Contains(a.out, "F2") {
		t.Errorf("after both approvals: exit status %d\n%s%s", a.status, a.out, a.errors)
	}
	says(t, a.out, "would be valid")
	// What check says of the presumed merge, verify says of the merge.
	d.merged("topic").finish("", false)
}

func TestCheckNamesAStaleTargetAndAConflict(t *testing.T) {
	d := soloWith(t, "sha1", passes...)
	// The approval names the root; the target changed the path since.
	d.SetTarget(d.land(d.root, fixture.File("a.txt", "theirs\n")))
	target := d.Git("rev-parse", fixture.Target)
	tip := d.Commit(target, fixture.File("a.txt", "mine\n"))
	stale := d.branch("stale", d.ok(tip, d.root, d.alice))
	a := d.check("stale")
	if a.status != wouldBeInvalid {
		t.Errorf("a stale target: exit status %d\n%s", a.status, a.out)
	}
	says(t, a.out, stale, "M2", "does not count", "M4")

	// A branch that does not merge.
	d.branch("apart", d.Commit(d.root, fixture.File("a.txt", "other\n")))
	a = d.check("apart")
	if a.status != wouldBeInvalid {
		t.Errorf("a conflict: exit status %d\n%s", a.status, a.out)
	}
	says(t, a.out, "a.txt", "does not merge")

	// The head of the target itself is no change (M3).
	a = d.check("main")
	if a.status != wouldBeInvalid {
		t.Errorf("the target as the branch: exit status %d\n%s%s", a.status, a.out, a.errors)
	}
	says(t, a.out, "M3")

	// A path that both sides changed alike merges, and M3 refuses it.
	d.branch("alike", d.Commit(d.root, fixture.File("a.txt", "theirs\n"), fixture.File("b.txt", "b\n")))
	a = d.check("alike")
	if a.status != wouldBeInvalid {
		t.Errorf("a path of both sides: exit status %d\n%s", a.status, a.out)
	}
	says(t, a.out, "M3")
}

func TestCheckNeedsNoPinnedRootAndKeepsNothing(t *testing.T) {
	d := soloWith(t, "sha1", passes...)
	tip := d.Commit(d.root, fixture.File("a.txt", "a\n"))
	d.branch("topic", d.ok(tip, d.root, d.alice))
	a := d.check("topic")
	if a.status != wouldBeValid {
		t.Fatalf("exit status %d\n%s%s", a.status, a.out, a.errors)
	}
	says(t, a.out, "root     "+d.root)
	if kept := append(d.Kept("synapse.root"), d.Kept(fixture.HeadKey(fixture.Target))...); len(kept) != 0 {
		t.Errorf("check kept %v", kept)
	}
	// A named root and a kept root are held to the line.
	other := d.Commit(d.root, fixture.File("b.txt", "b\n"))
	if a := d.check("--root", other, "topic"); a.status != exitRefused {
		t.Errorf("another root named: exit status %d\n%s", a.status, a.out)
	}
	d.Keep("synapse.root", other)
	if a := d.check("topic"); a.status != exitRefused {
		t.Errorf("another root kept: exit status %d\n%s", a.status, a.out)
	}
	if a := d.check("--root", d.root, "topic"); a.status != wouldBeValid {
		t.Errorf("the root named: exit status %d\n%s", a.status, a.out)
	}
}

func TestCheckTakesABranchARefAndACommit(t *testing.T) {
	d := soloWith(t, "sha1", passes...)
	tip := d.Commit(d.root, fixture.File("a.txt", "a\n"))
	head := d.branch("topic", d.ok(tip, d.root, d.alice))
	d.SetRef("refs/remotes/origin/topic", head)
	d.SetRef("refs/remotes/origin/main", d.root)
	// A tag named like the branch does not stand in for it.
	d.SetRef("refs/tags/topic", d.root)
	for _, args := range [][]string{
		{"topic"}, {"refs/heads/topic"}, {"refs/remotes/origin/topic"}, {head},
		{"--target", "refs/remotes/origin/main", head},
	} {
		if a := d.check(args...); a.status != wouldBeValid || !strings.Contains(a.out, head) {
			t.Errorf("%v: exit status %d\n%s%s", args, a.status, a.out, a.errors)
		}
	}
	for name, args := range map[string][]string{
		"no branch":               {},
		"two branches":            {"topic", "topic"},
		"a branch that is absent": {"none"},
		"a short id":              {head[:12]},
		"a tag":                   {"refs/tags/topic"},
		"a short target":          {"--target", "main", "topic"},
		"an unknown option":       {"--force", "topic"},
	} {
		if a := d.check(args...); a.status != exitError || a.out != "" || a.errors == "" {
			t.Errorf("%s: exit status %d\n%s%s", name, a.status, a.out, a.errors)
		}
	}
}

func TestCheckWritesJSON(t *testing.T) {
	d, _ := teams(t)
	tip := d.Commit(d.root, fixture.File("docs/guide.md", "new\n"))
	head := d.branch("topic", d.ok(tip, d.root, d.alice))
	a := d.check("--json", "topic")
	var got struct {
		Target   string
		At       string
		Root     string
		Head     string
		Verdict  string
		Tip      string
		Paths    []string
		Needs    []string
		FourEyes string `json:"four_eyes"`
		Approval []struct {
			ID     string
			Counts bool
		} `json:"approvals"`
		Missing []core.Reason
		Refused []core.Reason
	}
	if err := json.Unmarshal([]byte(a.out), &got); err != nil {
		t.Fatalf("%v\n%s", err, a.out)
	}
	if a.status != wouldBeInvalid || got.Verdict != "would be invalid" || got.Target != fixture.Target || got.At != d.root || got.Root != d.root ||
		got.Head != head || got.Tip != tip || strings.Join(got.Paths, " ") != "docs/guide.md" || strings.Join(got.Needs, " ") != "docs maintainer" ||
		got.FourEyes != core.FourEyesRequired || len(got.Approval) != 1 || got.Approval[0].ID != head || !got.Approval[0].Counts ||
		rulesOf(got.Missing) != "M4 F2" || len(got.Refused) != 0 {
		t.Errorf("exit status %d\n%s", a.status, a.out)
	}
}

func TestCheckRunsNoCode(t *testing.T) {
	// The check of the rule file would leave a file behind, and so
	// would a hook.
	w := newWorld(t)
	ran := filepath.Join(t.TempDir(), "ran")
	cfg := w.one()
	cfg.Check = []string{"touch", ran}
	w.found(cfg)
	w.SetTarget(w.root)
	d := newDesk(w)
	d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n"), fixture.Exec("Makefile", "check:\n\ttouch "+ran+"\n")))
	refs := d.Git("for-each-ref")
	if err := os.MkdirAll(d.GitDir("hooks"), 0o700); err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // G306: a hook has to be executable.
	if err := os.WriteFile(d.GitDir(filepath.Join("hooks", "reference-transaction")), []byte("#!/bin/sh\ntouch '"+ran+"'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	if a := d.check("topic"); a.status != wouldBeInvalid {
		t.Errorf("exit status %d\n%s%s", a.status, a.out, a.errors)
	}
	if _, err := os.Stat(ran); err == nil {
		t.Error("check ran code")
	}
	if now := d.Git("for-each-ref"); now != refs {
		t.Errorf("check changed the refs from\n%s\nto\n%s", refs, now)
	}
}

func TestCheckOfARepairNamesWhatEntered(t *testing.T) {
	d, _ := teams(t)
	d.SetTarget(d.Commit(d.root, fixture.File("docs/guide.md", "pushed\n")))
	first := d.Git("rev-parse", fixture.Target)
	tip := d.Commit(first, fixture.File("a.txt", "a\n"))
	// Approved for the change alone, by both: the paths that entered
	// need docs as well.
	one := d.ok(d.ok(tip, first, d.alice), first, d.bob, "ops")
	d.branch("repair", one)
	a := d.check("repair")
	if a.status != wouldBeInvalid {
		t.Errorf("exit status %d\n%s", a.status, a.out)
	}
	says(t, a.out, "repair", "entered without approval", "docs/guide.md", "M4")

	d.branch("repair", d.ok(one, first, d.bob, "docs"))
	if a := d.check("repair"); a.status != wouldBeValid {
		t.Errorf("the approved repair: exit status %d\n%s", a.status, a.out)
	}
}

// TestTheCIJobsJudgeWithCheck holds the published jobs to the two
// parts of PDR-0006: each names synapse check and the whole history.
func TestTheCIJobsJudgeWithCheck(t *testing.T) {
	for _, name := range []string{"forgejo.yml", "github.yml", "gitlab.yml"} {
		job, err := os.ReadFile(filepath.Join("..", "..", "ci", name)) //nolint:gosec // G304: a file of this repository.
		if err != nil {
			t.Error(err)
			continue
		}
		says(t, string(job), "synapse check", "SYNAPSE_VERSION")
		if strings.Contains(string(job), "@latest") {
			t.Errorf("ci/%s takes whatever version is the latest", name)
		}
		// The job that judges runs nothing of the branch.
		if strings.Contains(string(job), "make") {
			t.Errorf("ci/%s builds the branch in the job that judges", name)
		}
	}
}
