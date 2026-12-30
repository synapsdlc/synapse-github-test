package main

import (
	"encoding/json"
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/fixture"
)

// check names a path of the change that is a symbolic link or a
// submodule as approve does, in the text and in the JSON.

func kinds(t *testing.T) (*desk, string) {
	t.Helper()
	d := soloWith(t, "sha1", "true")
	tip := d.branch("topic", d.Commit(d.root,
		fixture.File("a.txt", "a\n"),
		fixture.Link("l", "docs/../a.txt"),
		fixture.Module("vendor/lib", d.root)))
	return d, tip
}

func TestCheckNamesALinkAndASubmodule(t *testing.T) {
	d, _ := kinds(t)
	a := d.check("topic")
	if a.status != wouldBeInvalid {
		t.Fatalf("exit status %d\n%s%s", a.status, a.out, a.errors)
	}
	says(t, a.out, "    \"a.txt\"\n", "    \"l\", a symbolic link to \"docs/../a.txt\"\n", "    \"vendor/lib\", a submodule\n")
}

func TestCheckWritesTheKindsAsJSON(t *testing.T) {
	d, _ := kinds(t)
	a := d.check("--json", "topic")
	var got struct {
		Paths []string
		Kinds []struct {
			Path, Kind string
			To         *string
		}
	}
	if err := json.Unmarshal([]byte(a.out), &got); err != nil {
		t.Fatalf("%v\n%s", err, a.out)
	}
	if strings.Join(got.Paths, " ") != "a.txt l vendor/lib" {
		t.Errorf("the paths are %q", got.Paths)
	}
	if len(got.Kinds) != 2 {
		t.Fatalf("%d kinds, expected the link and the submodule\n%s", len(got.Kinds), a.out)
	}
	link, module := got.Kinds[0], got.Kinds[1]
	if link.Path != "l" || link.Kind != "symbolic link" || link.To == nil || *link.To != "docs/../a.txt" {
		t.Errorf("the link is not named as one\n%s", a.out)
	}
	if module.Path != "vendor/lib" || module.Kind != "submodule" || module.To != nil {
		t.Errorf("the submodule is not named as one\n%s", a.out)
	}
}

// A change of plain files has no kinds, and a path that the change
// removes is no link any more.
func TestCheckNamesNoKindOfAPlainOrRemovedPath(t *testing.T) {
	d := soloWith(t, "sha1", "true")
	with := d.Commit(d.root, fixture.Link("l", "a.txt"), fixture.File("a.txt", "a\n"))
	d.SetTarget(d.Merge(d.root, d.ok(with, d.root, d.alice)))
	target := d.Git("rev-parse", fixture.Target)
	d.branch("topic", d.Commit(target, fixture.Remove("l"), fixture.File("b.txt", "b\n")))
	a := d.check("--json", "topic")
	if strings.Contains(a.out, `"kinds"`) {
		t.Errorf("a change without a link and a submodule has kinds\n%s", a.out)
	}
	a = d.check("topic")
	says(t, a.out, "    \"l\"\n", "    \"b.txt\"\n")
	if strings.Contains(a.out, "symbolic link") {
		t.Errorf("a removed path is named as a link\n%s", a.out)
	}
}
