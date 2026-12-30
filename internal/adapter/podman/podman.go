// Package podman is the adapter for a second sandbox that the check
// of a new line can run in: a container of podman (the plan after
// 1.0.0, F2). The first is the package srt.
package podman

import (
	"regexp"
	"slices"
	"strings"

	"javafreedom.org/synapsdlc/internal/adapter/checkcmd"
)

const program = "podman"

// Sandbox is a container of the image, which the project names.
type Sandbox struct {
	Image string
}

// Name is what a person installs.
func (Sandbox) Name() string { return program }

// Installed says whether the sandbox stands in the path of the
// environment.
func (Sandbox) Installed(environ []string) bool {
	return checkcmd.Installed(program, environ)
}

// reference is the form of the name of an image: a registry with its
// port where one is named, the parts of the path in lower case, a
// tag, a digest. It takes no blank and no control character.
var reference = regexp.MustCompile(`^[a-z0-9]+([._-]+[a-z0-9]+)*(:[0-9]+)?(/[a-z0-9]+([._-]+[a-z0-9]+)*)*(:[A-Za-z0-9_][A-Za-z0-9_.-]{0,127})?(@sha256:[0-9a-f]{64})?$`)

// transports are the words with which podman reads what follows the
// colon as a place and not as a name: a file, a directory, the store
// of another program. A branch can bring such a file, so an image
// named that way would be the branch's.
var transports = []string{"containers-storage", "dir", "docker", "docker-archive", "docker-daemon", "oci", "oci-archive", "ostree", "sif", "tarball"}

// Named says whether the image has the form of a name of an image
// and names no transport.
func (s Sandbox) Named() bool {
	if transport, _, found := strings.Cut(s.Image, ":"); found && slices.Contains(transports, transport) {
		return false
	}
	return reference.MatchString(s.Image)
}

// Pinned says whether the image is named by its digest.
func (s Sandbox) Pinned() bool { return strings.Contains(s.Image, "@sha256:") }

// Install is empty: how podman is installed is the system's to say.
func (Sandbox) Install() string { return "" }

// Settings returns no file: the limits of the container are the
// words of the check.
func (Sandbox) Settings() (string, []byte) { return "", nil }

// Command returns the check as it runs in the sandbox: in a container
// that is removed afterwards and reaches no network, as the person
// who runs it, with the directory it starts in mounted for writing.
// An image that the machine lacks fails the check: nothing is loaded
// over the network while a person approves.
// The check starts in the merge result, so that is the tree.
func (s Sandbox) Command(check []string) []string {
	return append([]string{program, "run", "--rm", "--pull=never", "--network=none", "--userns=keep-id", "--volume", ".:/work", "--workdir", "/work", s.Image}, check...)
}
