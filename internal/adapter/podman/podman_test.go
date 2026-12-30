package podman

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

const image = "docker.io/library/golang@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

// The check runs in a container that reaches no network, as the
// person, with the tree mounted for writing at the directory it
// starts in.
func TestTheCheckRunsInAContainerWithoutNetwork(t *testing.T) {
	check := []string{"make", "check"}
	got := Sandbox{Image: image}.Command(check)
	want := []string{"podman", "run", "--rm", "--pull=never", "--network=none", "--userns=keep-id", "--volume", ".:/work", "--workdir", "/work", image, "make", "check"}
	if !slices.Equal(got, want) {
		t.Errorf("the check in the sandbox is %q, not %q", got, want)
	}
	if !slices.Equal(check, []string{"make", "check"}) {
		t.Errorf("the check itself was changed: %q", check)
	}
	if name := (Sandbox{Image: image}).Name(); name != "podman" {
		t.Errorf("the sandbox is named %q", name)
	}
}

func TestTheSandboxIsInstalledWhereThePathHoldsIt(t *testing.T) {
	tools := t.TempDir()
	environ := []string{"PATH=" + tools}
	if (Sandbox{}).Installed(environ) {
		t.Error("the sandbox counts as installed in an empty directory")
	}
	if err := os.WriteFile(filepath.Join(tools, "podman"), []byte("#!/bin/sh\n"), 0o700); err != nil { //nolint:gosec // G306: a program has to be executable.
		t.Fatal(err)
	}
	if !(Sandbox{}).Installed(environ) {
		t.Error("the sandbox in the path does not count as installed")
	}
}

// A transport of podman is no name of an image: with one the image
// would be a file or a directory, which a branch can bring, and not
// what the machine holds under a name (the plan after 1.0.0, J3).
func TestATransportIsNoNameOfAnImage(t *testing.T) {
	for _, name := range []string{"oci-archive:img.tar", "docker-archive:img.tar", "dir:img", "oci:img", "containers-storage:img", "docker-daemon:img", "ostree:img", "sif:img", "tarball:img", "oci:5000/img"} {
		if (Sandbox{Image: name}).Named() {
			t.Errorf("%q counts as the name of an image", name)
		}
	}
	for _, name := range []string{image, "golang:1.25", "localhost:5000/team/img:1", "dir/img", "oci-archive"} {
		if !(Sandbox{Image: name}).Named() {
			t.Errorf("%q does not count as the name of an image", name)
		}
	}
}
