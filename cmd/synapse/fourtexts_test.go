package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/fixture"
)

// Four texts that the attack before release 1.2.0 left (the plan
// after 1.0.0, D6).

// A head that holds .synapse as something else than a directory
// founds no line, and init says what to do, not what Git said.
func TestInitSaysWhatTheHeadHoldsAtTheConfiguration(t *testing.T) {
	for what, edit := range map[string]func(old string) fixture.Edit{
		"a symbolic link": func(string) fixture.Edit { return fixture.Link(".synapse", "README.md") },
		"a submodule":     func(old string) fixture.Edit { return fixture.Module(".synapse", old) },
		"a file":          func(string) fixture.Edit { return fixture.File(".synapse", "a file\n") },
	} {
		t.Run(what, func(t *testing.T) {
			s := newSite(t, "sha1")
			old := s.Root(fixture.File("README.md", "read me\n"))
			s.SetRef("refs/heads/main", s.Commit(old, edit(old)))
			s.Git("reset", "-q", "--hard")
			// The head alone holds it; the working tree does not.
			if err := os.RemoveAll(filepath.Join(s.Dir, ".synapse")); err != nil {
				t.Fatal(err)
			}
			refs := s.refs()
			a := s.init()
			s.unfounded(a, exitInvalid, refs, "nothing is founded: the branch holds .synapse as "+what, "remove it in a commit")
			if strings.Contains(a.errors, "update-index") || strings.Contains(a.errors, "fatal:") {
				t.Errorf("init hands on what Git said:\n%s", a.errors)
			}
		})
	}
}

// A clone keeps one root. Where it keeps another than the one init
// just founded, the hint names the command that judges the new line:
// the one with --root.
func TestTheHintOfInitWhereTheCloneKeepsAnotherRoot(t *testing.T) {
	s := newSite(t, "sha1")
	old := s.history()
	s.SetRef("refs/heads/other", s.Commit(old, fixture.File("other.txt", "other\n")))
	first := s.founded(s.init())
	if a := s.synapse(s.installed(), "", "verify", "-C", s.Dir, "refs/heads/main"); a.status != exitValid {
		t.Fatalf("verify: exit status %d\n%s%s", a.status, a.out, a.errors)
	}
	expect(t, "the kept root", strings.Join(s.Kept("synapse.root"), " "), first)

	s.Git("switch", "-q", "other")
	a := s.init()
	root := strings.TrimSuffix(a.out, "\n")
	if a.status != exitValid || root != s.Git("rev-parse", "refs/heads/other") || root == first {
		t.Fatalf("exit status %d, the root %q\n%s", a.status, root, a.errors)
	}
	says(t, a.errors, "This clone keeps another root, "+first, "synapse verify --root "+root+" refs/heads/other\n")
	if strings.Contains(a.errors, "keep it in this clone") {
		t.Errorf("the hint says to keep a root in a clone that keeps another:\n%s", a.errors)
	}
	if a := s.synapse(s.installed(), "", "verify", "-C", s.Dir, "--root", root, "refs/heads/other"); a.status != exitValid {
		t.Errorf("the command of the hint: exit status %d\n%s%s", a.status, a.out, a.errors)
	}
}

// A line without a root has none that check could name: it names no
// commit as the root, and says why the line has none.
func TestCheckNamesNoRootWhereTheLineHasNone(t *testing.T) {
	w := newWorld(t)
	bottom := w.Root(file("README.md", "read me\n"))
	w.SetTarget(w.Commit(bottom, file("a.txt", "a\n")))
	d := newDesk(w)
	d.branch("topic", w.Commit(bottom, file("t.txt", "t\n")))
	a := d.check("topic")
	if a.status != exitInvalid || strings.Contains(a.out, "\nroot ") || !strings.HasSuffix(a.out, "topic: refused\n") {
		t.Errorf("exit status %d\n%s%s", a.status, a.out, a.errors)
	}
	says(t, a.out, "refused:\n    L4: ", "\n    L2: no commit of the line holds .synapse/rules.toml, so the line has no root\n")
	a = d.check("--json", "topic")
	var got struct {
		Root    string
		Verdict string
	}
	if err := json.Unmarshal([]byte(a.out), &got); err != nil || got.Root != "" || got.Verdict != "refused" {
		t.Errorf("the root %q, the verdict %q, %v\n%s", got.Root, got.Verdict, err, a.out)
	}
}

// A change without a path needs no role, and the line `needs` says
// so: a tip below the root is such a change.
func TestTheLineNeedsIsNeverEmpty(t *testing.T) {
	w, _, below := adopted(t)
	w.SetTarget(w.root)
	d := newDesk(w)
	d.branch("old", below)
	for name, a := range map[string]answer{
		"check":                d.check("--root", w.root, "old"),
		"approve --check-only": d.checkOnly("old"),
	} {
		if !strings.Contains(a.out, "needs    no role\n") {
			t.Errorf("%s:\n%s%s", name, a.out, a.errors)
		}
	}
}
