package main

import (
	"os"
	"path/filepath"
	"testing"

	"javafreedom.org/synapsdlc/internal/fixture"
)

// approve and check have Git make the presumed merge. A merge driver
// that the clone names runs in neither.
func TestApproveAndCheckRunNoMergeDriverOfTheClone(t *testing.T) {
	d := soloWith(t, "sha1", passes...)
	base := d.land(d.root, fixture.File("f", "a\nb\nc\n"))
	d.SetTarget(d.land(base, fixture.File("f", "target\na\nb\nc\n")))
	tip := d.branch("topic", d.Commit(base, fixture.File("f", "a\nb\nc\ntopic\n")))

	ran := filepath.Join(t.TempDir(), "the merge driver ran")
	d.Git("config", "merge.planted.driver", "touch '"+ran+"'; cp %B %A")
	for _, file := range []string{d.GitDir("info/attributes"), filepath.Join(d.Dir, ".gitattributes")} {
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("* merge=planted\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	a := d.check("--target", fixture.Target, "topic")
	if _, err := os.Stat(ran); err == nil {
		t.Errorf("check ran the merge driver of the clone\n%s%s", a.out, a.errors)
	}
	a = d.approve(d.alice, "no\n", "topic")
	if _, err := os.Stat(ran); err == nil {
		t.Errorf("approve ran the merge driver of the clone\n%s%s", a.out, a.errors)
	}
	a = d.checkOnly("topic")
	if _, err := os.Stat(ran); err == nil {
		t.Errorf("approve --check-only ran the merge driver of the clone\n%s%s", a.out, a.errors)
	}
	if head := d.Git("rev-parse", "refs/heads/topic"); head != tip {
		t.Errorf("the branch moved to %s", head)
	}
}
