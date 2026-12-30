package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// init writes the check into the sandbox the person names: srt
// where none is named, or podman with an image (the plan after
// 1.0.0, F2).
func TestInitWritesTheCheckIntoTheNamedSandbox(t *testing.T) {
	const image = "docker.io/library/golang@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	podman := func(t *testing.T) *site {
		s := newSite(t, "sha1")
		//nolint:gosec // G306: a program has to be executable.
		if err := os.WriteFile(filepath.Join(s.tools, "podman"), []byte("#!/bin/sh\nexit 1\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		return s
	}

	// The check runs in a container of the image, without network.
	s := podman(t)
	root := s.founded(s.init("--sandbox", "podman", "--image", image))
	want := "podman|run|--rm|--pull=never|--network=none|--userns=keep-id|--volume|.:/work|--workdir|/work|" + image + "|make|check"
	expect(t, "the check in podman", strings.Join(s.configuration(root).Check, "|"), want)
	s.verify(root)

	// srt named is srt.
	s = newSite(t, "sha1")
	root = s.founded(s.init("--sandbox", "srt"))
	expect(t, "the check in srt", strings.Join(s.configuration(root).Check, "|"), "srt|--settings|.synapse/sandbox.json|--|make|check")

	// What is no use of the options founds nothing.
	for name, options := range map[string][]string{
		"podman without an image":                      {"--sandbox", "podman"},
		"an image for srt":                             {"--sandbox", "srt", "--image", image},
		"an image and no sandbox named":                {"--image", image},
		"a sandbox that is not known":                  {"--sandbox", "docker", "--image", image},
		"a sandbox and none":                           {"--sandbox", "podman", "--image", image, "--no-sandbox"},
		"an image that podman would read as an option": {"--sandbox", "podman", "--image", "--privileged"},
		"an empty image":                               {"--sandbox", "podman", "--image", ""},
	} {
		s := podman(t)
		a := s.init(options...)
		s.unfounded(a, exitError, "")
		if !strings.Contains(a.errors, "synapse init: ") || !strings.Contains(a.errors, "--sandbox <srt|podman>") {
			t.Errorf("%s: the run does not say what is wrong and how init is used:\n%s", name, a.errors)
		}
	}

	// A sandbox that is not installed founds nothing, and the run
	// names both others.
	bare := t.TempDir()
	args := []string{"init", "-C", "", "--principal", you, "--key", ""}
	for sandbox, others := range map[string][]string{
		"podman": {"the sandbox podman, which is not installed", "--sandbox srt", "--no-sandbox"},
		"srt":    {"the sandbox srt, which is not installed", "--sandbox podman --image <image>", "--no-sandbox"},
	} {
		s := newSite(t, "sha1")
		args[2], args[6] = s.Dir, s.you.Keys[0].File()
		run := append([]string{}, args...)
		if sandbox == "podman" {
			run = append(run, "--sandbox", "podman", "--image", image)
		}
		a := s.synapse(bare, "", append(run, "--", "make", "check")...)
		s.unfounded(a, exitInvalid, "", others...)
	}
}
