package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/core"
	"javafreedom.org/synapsdlc/internal/fixture"
)

func open(t *testing.T, r *fixture.Repo) *Repository {
	t.Helper()
	repo, err := Open(r.Dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(repo.Close)
	return repo
}

func TestARefIsReadExactly(t *testing.T) {
	r := fixture.New(t)
	root := r.Root(fixture.File("a.txt", "a\n"))
	other := r.Commit(root, fixture.File("b.txt", "b\n"))
	r.SetRef("refs/heads/main", root)
	// Git's own lookup of the short name main finds the tag first.
	r.SetRef("refs/tags/main", other)
	r.SetRef("refs/tags/refs/heads/main", other)
	repo := open(t, r)
	if id, found, err := repo.Ref("refs/heads/main"); err != nil || !found || id != root {
		t.Errorf("refs/heads/main is %q, %v, %v; expected the branch %s", id, found, err, root)
	}
	for _, name := range []string{"refs/heads/mai", "refs/heads/main/x", "refs/heads", "refs/heads/Main"} {
		if id, found, err := repo.Ref(name); err != nil || found {
			t.Errorf("%s is %q, %v, %v; expected no ref", name, id, found, err)
		}
	}
	for _, name := range []string{"main", "heads/main", "HEAD", "refs/heads/*", "refs/heads/ma?n", "refs/heads/main\nrefs/tags/main"} {
		if _, _, err := repo.Ref(name); err == nil {
			t.Errorf("%q is taken as a full ref name", name)
		}
	}
}

func TestObjectsAreReadAsTheyAre(t *testing.T) {
	r := fixture.New(t)
	root := r.Root(fixture.File("a.txt", "a\n"))
	commit := r.Commit(root, fixture.File("b.txt", "b\n"))
	r.Git("replace", commit, root)
	repo := open(t, r)
	kind, data, found, err := repo.Object(commit)
	if err != nil || !found || kind != "commit" || !strings.Contains(string(data), "parent "+root) {
		t.Errorf("the commit is read as %s %q, %v, %v", kind, data, found, err)
	}
	if _, _, found, err := repo.Object(strings.Repeat("1", 40)); err != nil || found {
		t.Errorf("an object the repository lacks: %v, %v", found, err)
	}
	if _, _, _, err := repo.Object("HEAD"); err == nil {
		t.Error("a name is taken as an object id")
	}
	if n, err := repo.IDLength(); err != nil || n != 40 {
		t.Errorf("the length of an id is %d, %v", n, err)
	}
}

func TestTheStrictChecksReadNoSetting(t *testing.T) {
	r := fixture.New(t)
	blob := r.Blob("x\n")
	r.Git("config", "fsck.duplicateEntries", "ignore")
	r.Git("config", "fsck.zeroPaddedFilemode", "ignore")
	repo := open(t, r)
	raw := func(tree string) []byte {
		_, data, _, err := repo.Object(tree)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	good := r.RawTree(fixture.RawEntry{Mode: "100644", Name: "a", ID: blob})
	if problem, err := repo.Strict("tree", raw(good)); err != nil || problem != "" {
		t.Errorf("a tree in order: %q, %v", problem, err)
	}
	if problem, err := repo.Strict("tree", nil); err != nil || problem != "" {
		t.Errorf("a tree without entries: %q, %v", problem, err)
	}
	twice := r.RawTree(fixture.RawEntry{Mode: "100644", Name: "a", ID: blob}, fixture.RawEntry{Mode: "100644", Name: "a", ID: blob})
	if problem, err := repo.Strict("tree", raw(twice)); err != nil || !strings.Contains(problem, "duplicateEntries") {
		t.Errorf("one entry twice: %q, %v", problem, err)
	}
	padded := r.RawTree(fixture.RawEntry{Mode: "0100644", Name: "a", ID: blob})
	if problem, err := repo.Strict("tree", raw(padded)); err != nil || !strings.Contains(problem, "zeroPaddedFilemode") {
		t.Errorf("a padded mode: %q, %v", problem, err)
	}
}

func TestWhatIsKeptIsReadFromTheClonesOwnFileAlone(t *testing.T) {
	r := fixture.New(t)
	root := r.Root(fixture.File("a.txt", "a\n"))
	elsewhere := filepath.Join(t.TempDir(), "included")
	if err := os.WriteFile(elsewhere, []byte("[synapse]\n\troot = "+root+"\n[synapse \"refs/heads/main\"]\n\thead = "+root+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	r.Git("config", "--local", "include.path", elsewhere)
	r.Git("config", "--local", "extensions.worktreeConfig", "true")
	if err := os.WriteFile(r.GitDir("config.worktree"), []byte("[synapse]\n\troot = "+root+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", elsewhere)
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "synapse.root")
	t.Setenv("GIT_CONFIG_VALUE_0", root)
	repo := open(t, r)
	kept, err := repo.Kept("refs/heads/main")
	if err != nil || len(kept.Roots) != 0 || len(kept.Heads) != 0 {
		t.Errorf("kept is %v, %v; expected nothing", kept, err)
	}
	r.Keep("synapse.root", root, root)
	r.Keep("synapse.refs/heads/main.head", root)
	r.Keep("synapse.refs/heads/Main.head", "another spelling")
	kept, err = repo.Kept("refs/heads/main")
	if err != nil || !slices.Equal(kept.Roots, []string{root, root}) || !slices.Equal(kept.Heads, []string{root}) {
		t.Errorf("kept is %v, %v", kept, err)
	}
}

func TestKeepingTakesTheLockAndReadsAgain(t *testing.T) {
	r := fixture.New(t)
	root := r.Root(fixture.File("a.txt", "a\n"))
	head := r.Commit(root, fixture.File("b.txt", "b\n"))
	repo := open(t, r)
	const target = "refs/heads/main"

	// Under a lock nothing is written and nothing is asked.
	unlock := r.Lock()
	asked := false
	if _, err := repo.Keep(target, func(now core.Kept) (core.Kept, bool) { asked = true; return now, true }); err == nil || asked {
		t.Errorf("under a lock: %v, asked %v", err, asked)
	}
	unlock()

	// The decision sees what the file holds at that moment.
	r.Keep("synapse.root", root)
	var seen core.Kept
	kept, err := repo.Keep(target, func(now core.Kept) (core.Kept, bool) {
		seen = now
		return core.Kept{Roots: now.Roots, Heads: []string{head}}, true
	})
	if err != nil || !slices.Equal(seen.Roots, []string{root}) || len(seen.Heads) != 0 || !slices.Equal(kept.Heads, []string{head}) {
		t.Errorf("keeping: saw %v, kept %v, %v", seen, kept, err)
	}
	if got := r.Kept("synapse." + target + ".head"); !slices.Equal(got, []string{head}) {
		t.Errorf("the file holds the head %v", got)
	}
	if got := r.Git("config", "--local", "core.bare"); got != "false" {
		t.Errorf("the rest of the file is gone: core.bare is %q", got)
	}
	if _, err := os.Stat(r.GitDir("config.lock")); err == nil {
		t.Error("the lock is left behind")
	}

	// Where the decision is not to write, the file stays as it is.
	before, _ := os.ReadFile(r.GitDir("config"))
	if _, err := repo.Keep(target, func(now core.Kept) (core.Kept, bool) { return core.Kept{}, false }); err != nil {
		t.Error(err)
	}
	after, _ := os.ReadFile(r.GitDir("config"))
	if string(before) != string(after) {
		t.Error("the file changed without a decision to write")
	}
	if _, err := os.Stat(r.GitDir("config.lock")); err == nil {
		t.Error("the lock is left behind")
	}
}

func TestARepositoryThatIsRefused(t *testing.T) {
	r := fixture.New(t)
	root := r.Root(fixture.File("a.txt", "a\n"))
	repo := open(t, r)
	if why, err := repo.Refused(); err != nil || why != "" {
		t.Errorf("a full clone: %q, %v", why, err)
	}
	if err := os.WriteFile(r.GitDir("shallow"), []byte(root+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if why, err := repo.Refused(); err != nil || why == "" {
		t.Errorf("a shallow clone: %q, %v", why, err)
	}
	if _, err := Open(filepath.Join(t.TempDir(), "none")); err == nil {
		t.Error("a directory that does not exist is opened")
	}
}

// A partial clone lacks objects that Git would load from its remote.
// The run reads the clone and nothing else: such an object is missing.
func TestAPartialCloneLoadsNothing(t *testing.T) {
	r := fixture.New(t)
	root := r.Root(fixture.File("a.txt", "a\n"))
	r.SetRef("refs/heads/main", root)
	r.Git("config", "uploadpack.allowFilter", "true")
	blob := r.Git("rev-parse", root+":a.txt")
	dir := filepath.Join(t.TempDir(), "clone")
	//nolint:gosec // G204: git on the test's repository.
	clone := exec.Command("git", "clone", "-q", "--bare", "--filter=blob:none", "file://"+r.Dir, dir)
	clone.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + t.TempDir(), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=" + os.DevNull}
	if out, err := clone.CombinedOutput(); err != nil {
		t.Fatalf("git clone: %v\n%s", err, out)
	}
	repo, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(repo.Close)
	if kind, _, found, err := repo.Object(root); err != nil || !found || kind != "commit" {
		t.Fatalf("the commit of the clone is read as %q, %v, %v", kind, found, err)
	}
	if _, _, found, err := repo.Object(blob); err != nil || found {
		t.Errorf("a file that the clone lacks: found %v, %v; the run loaded it from the remote", found, err)
	}
}

// A git hash-object that dies has checked nothing: the object neither
// passes nor fails the strict checks, and the run cannot judge.
func TestAStrictCheckThatDiesIsNoAnswer(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	for name, how := range map[string]string{
		"killed":                   "kill -9 $$",
		"fails for another reason": "echo 'fatal: Out of memory, malloc failed' >&2; exit 128",
	} {
		t.Run(name, func(t *testing.T) {
			repo := open(t, fixture.New(t))
			bin := t.TempDir()
			script := "#!/bin/sh\nfor a in \"$@\"; do\n  if [ \"$a\" = hash-object ]; then " + how + "; fi\ndone\nexec " + git + " \"$@\"\n"
			//nolint:gosec // G306: a program of the test, which has to be run.
			if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
			if problem, err := repo.Strict("tree", nil); err == nil {
				t.Errorf("the strict check answers %q, and git checked nothing", problem)
			}
		})
	}
}

// Export writes below its directory alone. Where a name on the way is
// a symbolic link, as two names of a tree can be one name for a file
// system that folds them, it writes nothing through it.
func TestExportWritesThroughNoLink(t *testing.T) {
	r := fixture.New(t)
	repo := open(t, r)
	root := r.Root(fixture.File("d/planted", "planted\n"), fixture.File("e/f/deep", "deep\n"))
	outside := t.TempDir()
	for _, link := range []string{"d", "e"} {
		dir := t.TempDir()
		if err := os.Symlink(outside, filepath.Join(dir, link)); err != nil {
			t.Fatal(err)
		}
		if err := repo.Export(r.TreeOf(root), dir); err == nil {
			t.Errorf("the export went through the link %s", link)
		}
	}
	if left, err := os.ReadDir(outside); err != nil || len(left) != 0 {
		t.Errorf("the export wrote outside its directory: %v, %v", left, err)
	}
}
