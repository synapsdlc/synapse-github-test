package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const digestImage = "docker.io/library/golang@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

// podmanSite is a site whose tools hold a podman.
func podmanSite(t *testing.T) *site {
	s := newSite(t, "sha1")
	//nolint:gosec // G306: a program has to be executable.
	if err := os.WriteFile(filepath.Join(s.tools, "podman"), []byte("#!/bin/sh\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return s
}

// initWith runs init with the sandbox installed and a check of its
// own.
func (s *site) initWith(options []string, check ...string) answer {
	s.t.Helper()
	full := append([]string{"init", "-C", s.Dir, "--principal", you, "--key", s.you.Keys[0].File()}, options...)
	return s.synapse(s.installed(), "", append(append(full, "--"), check...)...)
}

// A name that is no reference of an image founds a line on which no
// check ever passes (the plan after 1.0.0, I3). init refuses it as a
// wrong use.
func TestInitRefusesWhatIsNoNameOfAnImage(t *testing.T) {
	for name, image := range map[string]string{
		"a blank":             " ",
		"a blank inside":      "docker.io/library/golang latest",
		"a line end":          "golang\nx",
		"a control character": "golang\x7f",
		"no name":             "@sha256:" + strings.Repeat("a", 64),
		"a digest too short":  "golang@sha256:abc",
		"another digest":      "golang@md5:" + strings.Repeat("a", 32),
		"an empty tag":        "golang:",
		"upper case":          "docker.io/Library/golang",
		"a slash at the end":  "docker.io/library/",
	} {
		s := podmanSite(t)
		a := s.initWith([]string{"--sandbox", "podman", "--image", image}, "make", "check")
		s.unfounded(a, exitError, "", "synapse init: ", "--image", "is no name of an image")
		_ = name
	}
	for _, image := range []string{digestImage, "golang", "golang:1.25", "localhost:5000/team/tool:v1_2-3", "registry.example.org/a/b/c:latest@sha256:" + strings.Repeat("b", 64)} {
		s := podmanSite(t)
		s.founded(s.initWith([]string{"--sandbox", "podman", "--image", image}, "make", "check"))
	}
}

// An image named by a tag is whatever the machine holds under that
// name: init says that a digest pins it (H3).
func TestInitSaysThatADigestPinsTheImage(t *testing.T) {
	s := podmanSite(t)
	a := s.initWith([]string{"--sandbox", "podman", "--image", "docker.io/library/golang:1.25"}, "make", "check")
	s.founded(a)
	says(t, a.errors, "names no digest", "@sha256:")

	s = podmanSite(t)
	a = s.initWith([]string{"--sandbox", "podman", "--image", digestImage}, "make", "check")
	s.founded(a)
	if strings.Contains(a.errors, "names no digest") {
		t.Errorf("init asks for a digest that is named:\n%s", a.errors)
	}
	// A missing image is not loaded while a person approves (I3).
	says(t, a.errors, "podman pull "+digestImage)
}

// With podman the container holds the merge result and nothing
// else, so a word of the check below .synapse, which approve takes
// from the target and names by a place outside the merge result,
// never runs (I2). init refuses it in every spelling.
func TestInitRefusesAWordBelowTheConfigurationWithPodman(t *testing.T) {
	for _, word := range []string{".synapse/check.sh", "./.synapse/check.sh", ".synapse//check.sh", "--file=.synapse/check.mk", "x/../.synapse/check.sh"} {
		s := podmanSite(t)
		a := s.initWith([]string{"--sandbox", "podman", "--image", digestImage}, "sh", word)
		s.unfounded(a, exitInvalid, "", "nothing is founded: ", word, "podman", "outside the merge result")
	}
	// srt and no sandbox take such a word.
	s := podmanSite(t)
	s.founded(s.initWith(nil, "sh", ".synapse/check.sh"))
	s = podmanSite(t)
	s.founded(s.initWith([]string{"--no-sandbox"}, "sh", ".synapse/check.sh"))
	// A word that only looks alike is none.
	s = podmanSite(t)
	s.founded(s.initWith([]string{"--sandbox", "podman", "--image", digestImage}, "sh", "docs/.synapse/check.sh", ".synapsed/x"))
}

// A git am or a rebase that is not finished ends in a commit above
// the root that nobody approved (I5).
func TestInitRefusesWhileAnAmOrARebaseIsOpen(t *testing.T) {
	for dir, word := range map[string]string{"rebase-apply": "git am or rebase", "rebase-merge": "rebase", "sequencer": "cherry-pick or revert of several commits"} {
		s := newSite(t, "sha1")
		s.history()
		if err := os.Mkdir(s.GitDir(dir), 0o700); err != nil {
			t.Fatal(err)
		}
		s.unfounded(s.init(), exitInvalid, s.refs(), "a "+word+" is not finished")
	}
}

// Without srt, init names the command that installs it (H3).
func TestInitNamesHowTheSandboxIsInstalled(t *testing.T) {
	s := newSite(t, "sha1")
	a := s.synapse(t.TempDir(), "", "init", "-C", s.Dir, "--principal", you, "--key", s.you.Keys[0].File(), "--", "make", "check")
	s.unfounded(a, exitInvalid, "", "npm install -g @anthropic-ai/sandbox-runtime")
}

// A root that Git did not sign names the way to the key (H3).
func TestInitNamesTheAgentWhereTheRootIsNotSigned(t *testing.T) {
	s := newSite(t, "sha1")
	// The public file alone, and no agent that holds the key.
	public := filepath.Join(t.TempDir(), "key.pub")
	if err := os.WriteFile(public, []byte(s.you.Keys[0].Line()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	a := s.synapse(s.installed(), "", "init", "-C", s.Dir, "--principal", you, "--key", public, "--", "make", "check")
	s.unfounded(a, exitError, "", "git did not sign the root", "ssh-add ", "--key")
}

// init that founded ends with the status 0, also where nobody reads
// what it prints (I6).
func TestInitEndsWellWhereNobodyReads(t *testing.T) {
	s := newSite(t, "sha1")
	program := filepath.Join(t.TempDir(), "synapse")
	//nolint:gosec // G204: the go program builds this package.
	if out, err := exec.Command("go", "build", "-o", program, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := read.Close(); err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // G204: the program built above.
	cmd := exec.Command(program, "init", "-C", s.Dir, "--principal", you, "--key", s.you.Keys[0].File(), "--", "make", "check")
	cmd.Env = s.environ(s.installed())
	cmd.Stdout, cmd.Stderr = write, write
	err = cmd.Run()
	_ = write.Close()
	if err != nil {
		t.Errorf("init where nobody reads: %v", err)
	}
	if s.refs() == "" {
		t.Fatal("init founded nothing")
	}
}
