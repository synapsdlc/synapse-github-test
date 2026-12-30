package git

import (
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/fixture"
)

// TestTheStrictCheckOfATreeSaysWhatThatTreeFails holds the program
// that checks one tree after the other to answer for the tree it
// refuses: what git wrote of a tree that passed before is no answer
// for a later one.
func TestTheStrictCheckOfATreeSaysWhatThatTreeFails(t *testing.T) {
	r := fixture.New(t)
	blob := r.Blob("x\n")
	// A file .gitmodules of which git writes an error, and whose tree
	// git hash-object takes all the same.
	modules := r.Blob("[submodule \"x\"]\n\tpath = x\n\turl = -oProxyCommand=evil\n")
	repo := open(t, r)
	raw := func(tree string) []byte {
		_, data, _, err := repo.Object(tree)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	passes := r.RawTree(fixture.RawEntry{Mode: "100644", Name: ".gitmodules", ID: modules})
	if problem, err := repo.Strict("tree", raw(passes)); err != nil || problem != "" {
		t.Fatalf("a tree with a file .gitmodules: %q, %v", problem, err)
	}
	padded := r.RawTree(fixture.RawEntry{Mode: "0100644", Name: "a", ID: blob})
	if problem, err := repo.Strict("tree", raw(padded)); err != nil || !strings.Contains(problem, "zeroPaddedFilemode") {
		t.Errorf("a padded mode after it: %q, %v", problem, err)
	}
}
