// Package srt is the adapter for the sandbox that the check of a new
// line runs in: the program srt (PDR-0005). A second sandbox is a
// second adapter of the same port of init.
package srt

import "javafreedom.org/synapsdlc/internal/adapter/checkcmd"

const program = "srt"

// Sandbox is the sandbox srt.
type Sandbox struct{}

// Name is what a person installs.
func (Sandbox) Name() string { return program }

// Installed says whether the sandbox stands in the path of the
// environment.
func (Sandbox) Installed(environ []string) bool {
	return checkcmd.Installed(program, environ)
}

// Install is the command that installs the sandbox.
func (Sandbox) Install() string { return "npm install -g @anthropic-ai/sandbox-runtime" }

// SettingsPath is where the settings of the sandbox lie in a project.
// A word of the check below the directory of the configuration is
// given to the check as the target holds it (M5).
const SettingsPath = ".synapse/sandbox.json"

// settings let the check read and write the directory it starts in,
// which is the merge result, read nothing else of the home directory
// and reach no network. Without settings srt lets a check write
// nowhere. The check may read the directory target beside the merge
// result as well: approve writes the files of the target there, below
// the cache of the person, which the home directory mostly holds.
const settings = `{
  "filesystem": {
    "denyRead": ["~"],
    "allowRead": [".", "../target"],
    "allowWrite": ["."],
    "denyWrite": []
  },
  "network": {
    "allowedDomains": [],
    "deniedDomains": []
  }
}
`

// Settings returns the file that the sandbox reads its limits from,
// by its path in the project, and what a new line writes there.
func (Sandbox) Settings() (string, []byte) { return SettingsPath, []byte(settings) }

// Command returns the check as it runs in the sandbox, with the
// limits of the project's settings.
func (Sandbox) Command(check []string) []string {
	return append([]string{program, "--settings", SettingsPath, "--"}, check...)
}
