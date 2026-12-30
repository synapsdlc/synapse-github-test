package srt

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestTheCheckRunsBehindTheSandbox(t *testing.T) {
	check := []string{"make", "check"}
	got := Sandbox{}.Command(check)
	if want := []string{"srt", "--settings", ".synapse/sandbox.json", "--", "make", "check"}; !slices.Equal(got, want) {
		t.Errorf("the check in the sandbox is %q, not %q", got, want)
	}
	if !slices.Equal(check, []string{"make", "check"}) {
		t.Errorf("the check itself was changed: %q", check)
	}
}

func TestTheSandboxIsInstalledWhereThePathHoldsIt(t *testing.T) {
	tools := t.TempDir()
	environ := []string{"PATH=" + tools}
	if (Sandbox{}).Installed(environ) {
		t.Error("the sandbox counts as installed in an empty directory")
	}
	if err := os.WriteFile(filepath.Join(tools, "srt"), []byte("#!/bin/sh\n"), 0o700); err != nil { //nolint:gosec // G306: a program has to be executable.
		t.Fatal(err)
	}
	if !(Sandbox{}).Installed(environ) {
		t.Error("the sandbox in the path does not count as installed")
	}
}

// The settings of a new line let the check read the directory beside
// the merge result where approve writes the files of the target, and
// write the merge result alone (the plan after 1.0.0, J1).
func TestTheSettingsLetTheCheckReadTheFilesOfTheTarget(t *testing.T) {
	_, content := Sandbox{}.Settings()
	var got struct {
		Filesystem struct{ DenyRead, AllowRead, AllowWrite []string }
	}
	if err := json.Unmarshal(content, &got); err != nil {
		t.Fatal(err)
	}
	if want := []string{".", "../target"}; !slices.Equal(got.Filesystem.AllowRead, want) {
		t.Errorf("the check may read %q, not %q", got.Filesystem.AllowRead, want)
	}
	if want := []string{"."}; !slices.Equal(got.Filesystem.AllowWrite, want) {
		t.Errorf("the check may write %q, not %q", got.Filesystem.AllowWrite, want)
	}
	if want := []string{"~"}; !slices.Equal(got.Filesystem.DenyRead, want) {
		t.Errorf("the check may not read %q, not %q", got.Filesystem.DenyRead, want)
	}
}
