package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"javafreedom.org/synapsdlc/internal/core"
	"javafreedom.org/synapsdlc/internal/fixture"
)

// init writes its two files into the working tree and the index
// before it moves the branch, and takes them back where the founding
// fails. A run that is killed between the two leaves two new files
// and no moved ref, and never a staged deletion that would break
// the line once committed (the plan after 1.0.0, F5).
func TestInitWritesItsFilesBeforeTheBranchMoves(t *testing.T) {
	s := newSite(t, "sha1")
	old := s.Root(fixture.File("README.md", "read me\n"))
	s.SetRef("refs/heads/main", old)
	s.Git("reset", "-q", "--hard")
	refs := s.refs()
	added := "A  " + core.SignersPath + "\nA  " + core.RuleFilePath + "\nA  " + settingsPath + "\n"
	status := func() string {
		if out := s.Git("status", "--porcelain"); out != "" {
			return out + "\n"
		}
		return ""
	}

	// A git that does not move the ref: it writes down what the
	// working tree and the index hold at that moment, keeps a copy
	// of both, and fails.
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	stand, aside := t.TempDir(), t.TempDir()
	seen := filepath.Join(aside, "seen")
	script := "#!/bin/sh\nfor word in \"$@\"; do\n  if [ \"$word\" = update-ref ]; then\n" +
		"    '" + real + "' -C '" + s.Dir + "' status --porcelain > '" + seen + "'\n" +
		"    cp -R '" + filepath.Join(s.Dir, ".synapse") + "' '" + filepath.Join(aside, "files") + "'\n" +
		"    cp '" + s.GitDir("index") + "' '" + filepath.Join(aside, "index") + "'\n" +
		"    exit 1\n  fi\ndone\nexec '" + real + "' \"$@\"\n"
	//nolint:gosec // G306: a program has to be executable.
	if err := os.WriteFile(filepath.Join(stand, "git"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	path := os.Getenv("PATH")
	t.Setenv("PATH", stand+string(os.PathListSeparator)+path)
	a := s.init()
	t.Setenv("PATH", path)

	// The files stood there before the ref was to move.
	at, err := os.ReadFile(seen) //nolint:gosec // G304: a file of the test.
	if err != nil {
		t.Fatalf("the ref was never to move: %v\n%s%s", err, a.out, a.errors)
	}
	if string(at) != added {
		t.Fatalf("when the ref was to move, the working tree and the index held\n%sexpected\n%s", at, added)
	}

	// The founding failed, so the files are taken back.
	s.unfounded(a, exitError, refs)
	if _, err := os.Lstat(filepath.Join(s.Dir, ".synapse")); err == nil {
		t.Errorf("a founding that failed left .synapse in the working tree")
	}
	expect(t, "the status after a founding that failed", status(), "")

	// What a killed run leaves: the files of the root, new in the working
	// tree and in the index, and the branch where it was.
	if err := os.Rename(filepath.Join(aside, "files"), filepath.Join(s.Dir, ".synapse")); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(aside, "index"), s.GitDir("index")); err != nil {
		t.Fatal(err)
	}
	expect(t, "the status after a killed run", status(), added)

	// The next run names what is in its way and founds nothing.
	a = s.init()
	s.unfounded(a, exitInvalid, refs, "nothing is founded: ", core.SignersPath+" already")
	expect(t, "the status after the next run", status(), added)

	// Without the leftover the line is founded.
	s.Git("rm", "-q", "-r", "-f", ".synapse")
	root := s.founded(s.init())
	s.parents(root, old)
	expect(t, "the status of a founded line", status(), "")
}
