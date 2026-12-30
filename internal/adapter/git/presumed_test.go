package git

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/fixture"
)

// plant names a merge driver in the clone's configuration for every
// path, by the clone's own attributes and by those of the working
// tree. The driver leaves a file where it ran.
func plant(t *testing.T, r *fixture.Repo) (ran string) {
	t.Helper()
	ran = filepath.Join(t.TempDir(), "the merge driver ran")
	r.Git("config", "merge.planted.driver", "touch '"+ran+"'; cp %B %A")
	for _, file := range []string{r.GitDir("info/attributes"), filepath.Join(r.Dir, ".gitattributes")} {
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("* merge=planted\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return ran
}

// A merge driver is a program that the clone's configuration names.
// The presumed merge is Git's own merge of the two commits and runs
// none: approve and check, and the job that judges on a forge, make
// it before anything is judged.
func TestThePresumedMergeRunsNoMergeDriverOfTheClone(t *testing.T) {
	for _, format := range []string{"sha1", "sha256"} {
		t.Run(format, func(t *testing.T) {
			r := fixture.NewFormat(t, format)
			repo := open(t, r)
			base := r.Root(fixture.File("f", "a\nb\nc\n"))
			// Both sides change the file, where a driver is asked.
			first := r.Commit(base, fixture.File("f", "first\na\nb\nc\n"))
			second := r.Commit(base, fixture.File("f", "a\nb\nc\nsecond\n"))
			want := r.Git("merge-tree", "--write-tree", first, second)

			ran := plant(t, r)
			merge, conflicts, err := repo.PresumedMerge(first, second)
			if err != nil || len(conflicts) > 0 {
				t.Fatalf("the presumed merge: %v, conflicts %q", err, conflicts)
			}
			if _, err := os.Stat(ran); err == nil {
				t.Error("the merge driver of the clone ran")
			}
			if got := r.TreeOf(merge); got != want {
				t.Errorf("the presumed merge has the tree %s, Git's own merge %s", got, want)
			}
			// A conflict is still one, and names its path.
			other := r.Commit(base, fixture.File("f", "other\na\nb\nc\n"))
			if _, conflicts, err := repo.PresumedMerge(first, other); err != nil || len(conflicts) != 1 || conflicts[0] != "f" {
				t.Errorf("two changes of one line: %v, conflicts %q", err, conflicts)
			}
			if _, err := os.Stat(ran); err == nil {
				t.Error("the merge driver of the clone ran on the conflict")
			}
		})
	}
}

// The presumed merge is the same commit in every clone: the encoding
// that a clone names for its commit messages does not enter it.
func TestThePresumedMergeTakesNoEncodingOfTheClone(t *testing.T) {
	r := fixture.New(t)
	repo := open(t, r)
	base := r.Root(fixture.File("f", "a\n"))
	first := r.Commit(base, fixture.File("g", "g\n"))
	second := r.Commit(base, fixture.File("h", "h\n"))
	r.Git("config", "i18n.commitEncoding", "ISO-8859-1")
	merge, _, err := repo.PresumedMerge(first, second)
	if err != nil {
		t.Fatal(err)
	}
	if commit := r.Git("cat-file", "commit", merge); strings.Contains(commit, "\nencoding ") {
		t.Errorf("the presumed merge names the encoding of the clone:\n%s", commit)
	}
}
