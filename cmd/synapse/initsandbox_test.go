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

// settingsPath is where init writes the settings of the sandbox srt.
const settingsPath = ".synapse/sandbox.json"

// TestInitWritesTheSettingsOfTheSandbox holds init to found a line
// whose check can write (the plan after 1.0.0, H1): with srt the root
// holds the settings beside the two files, and the check names them.
func TestInitWritesTheSettingsOfTheSandbox(t *testing.T) {
	s := newSite(t, "sha1")
	a := s.init()
	root := s.founded(a)
	want := "srt|--settings|" + settingsPath + "|--|make|check"
	expect(t, "the check in srt", strings.Join(s.configuration(root).Check, "|"), want)
	held := s.Git("show", root+":"+settingsPath)
	// The settings open the merge result and nothing else: the check
	// reads and writes the directory it starts in, reads nothing of
	// the home directory and reaches no network.
	var settings struct {
		Filesystem struct {
			DenyRead, AllowRead, AllowWrite, DenyWrite []string
		}
		Network struct {
			AllowedDomains, DeniedDomains []string
		}
	}
	decoder := json.NewDecoder(strings.NewReader(held))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&settings); err != nil {
		t.Fatalf("the settings are no JSON of the known form: %v\n%s", err, held)
	}
	files, net := settings.Filesystem, settings.Network
	expectList(t, "what the check does not read", files.DenyRead, "~")
	expectList(t, "what the check reads", files.AllowRead, ".", "../target")
	expectList(t, "what the check writes", files.AllowWrite, ".")
	if files.DenyWrite == nil || len(files.DenyWrite) != 0 || net.AllowedDomains == nil || len(net.AllowedDomains) != 0 || net.DeniedDomains == nil || len(net.DeniedDomains) != 0 {
		t.Errorf("the settings name more, or lack a list:\n%s", held)
	}
	inTree, err := os.ReadFile(filepath.Join(s.Dir, settingsPath)) //nolint:gosec // G304: a file of the test.
	if err != nil || strings.TrimSuffix(string(inTree), "\n") != held {
		t.Errorf("the working tree does not hold the settings of the root: %v\n%s", err, inTree)
	}
	// init says what the check may do and where that is written.
	says(t, a.errors, settingsPath, "writes")
	s.verify(root)

	// approve takes the settings from the target and not from the
	// branch: the word of the check names a file below .synapse.
	tip := s.Commit(root, fixture.File("a.txt", "a\n"))
	s.SetRef("refs/heads/topic", tip)
	approve := s.synapse(s.installed(), "yes\n", "approve", "-C", s.Dir, "--root", root, "--key", s.you.Keys[0].File(), "topic")
	if approve.status != exitInvalid {
		t.Fatalf("approve with the check make check, which is not there: exit status %d\n%s%s", approve.status, approve.out, approve.errors)
	}
	says(t, approve.out+approve.errors, `"`+settingsPath+`" is taken from the target, not from the branch`)
}

// TestOnlySrtGetsSettings holds init to write no settings where the
// check runs in podman or in no sandbox.
func TestOnlySrtGetsSettings(t *testing.T) {
	for name, args := range map[string][]string{
		"podman":     {"--sandbox", "podman", "--image", "example.org/image@sha256:" + strings.Repeat("a", 64)},
		"no sandbox": {"--no-sandbox"},
	} {
		t.Run(name, func(t *testing.T) {
			s := newSite(t, "sha1")
			//nolint:gosec // G306: a program has to be executable.
			if err := os.WriteFile(filepath.Join(s.tools, "podman"), []byte("#!/bin/sh\nexit 1\n"), 0o700); err != nil {
				t.Fatal(err)
			}
			a := s.init(args...)
			root := s.founded(a)
			if files := s.Git("ls-tree", "-r", "--name-only", root); files != core.SignersPath+"\n"+core.RuleFilePath {
				t.Errorf("the root holds %q", files)
			}
			if strings.Contains(a.errors, settingsPath) {
				t.Errorf("init speaks of settings it did not write:\n%s", a.errors)
			}
		})
	}
}

// TestInitKeepsSettingsTheHistoryHolds holds init to leave the
// settings of a project that has them already, and to say so.
func TestInitKeepsSettingsTheHistoryHolds(t *testing.T) {
	s := newSite(t, "sha1")
	old := s.Root(fixture.File("README.md", "read me\n"), fixture.File(settingsPath, "{\"own\": true}\n"))
	s.SetRef("refs/heads/main", old)
	s.Git("reset", "-q", "--hard")
	a := s.init()
	root := s.founded(a)
	s.parents(root, old)
	expect(t, "the settings of the root", s.Git("show", root+":"+settingsPath), `{"own": true}`)
	says(t, a.errors, "holds "+settingsPath+" already", "keeps")
	expect(t, "the status", s.Git("status", "--porcelain"), "")
	s.verify(root)
}

// TestInitRefusesSettingsThatAreInItsWay holds init to found nothing
// where it cannot write the settings or keep them as a file.
func TestInitRefusesSettingsThatAreInItsWay(t *testing.T) {
	// Not committed: in the working tree alone.
	s := newSite(t, "sha1")
	if err := os.MkdirAll(filepath.Join(s.Dir, ".synapse"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.Dir, settingsPath), []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s.unfounded(s.init(), exitInvalid, "", "nothing is founded: ", settingsPath+" already")

	// Committed as a link: no file that the check could be given.
	s = newSite(t, "sha1")
	old := s.Root(fixture.File("README.md", "read me\n"), fixture.Link(settingsPath, "../README.md"))
	s.SetRef("refs/heads/main", old)
	s.Git("reset", "-q", "--hard")
	s.unfounded(s.init(), exitInvalid, s.refs(), "nothing is founded: ", settingsPath, "symbolic link")
}

// TestTheUsageOfInitNamesTheSettings holds the usage to say what the
// sandbox srt is given.
func TestTheUsageOfInitNamesTheSettings(t *testing.T) {
	says(t, initUsage, settingsPath)
}
