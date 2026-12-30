package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/core"
	"javafreedom.org/synapsdlc/internal/fixture"
)

// hooked is a desk whose clone has the hook of contrib/ installed,
// and a directory that holds the program synapse.
type hooked struct {
	*desk
	tools string
}

func newHooked(t *testing.T) *hooked {
	hook, err := os.ReadFile(filepath.Join("..", "..", "contrib", "pre-merge-commit"))
	if err != nil {
		t.Fatalf("the hook: %v", err)
	}
	d := soloWith(t, "sha1", passes...)
	d.Git("reset", "-q", "--hard", fixture.Target)
	//nolint:gosec // G306: a program has to be executable.
	if err := os.WriteFile(d.GitDir("hooks/pre-merge-commit"), hook, 0o700); err != nil {
		t.Fatal(err)
	}
	tools := t.TempDir()
	//nolint:gosec // G204: the go program builds this package.
	if out, err := exec.Command("go", "build", "-o", filepath.Join(tools, "synapse"), ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return &hooked{desk: d, tools: tools}
}

// merge merges with Git, which runs the hook; path names where the
// programs are found.
func (h *hooked) merge(path string, args ...string) (string, error) {
	//nolint:gosec // G204: git merges in the repository of the test.
	cmd := exec.Command("git", append([]string{"-C", h.Dir, "merge", "--no-ff", "--no-edit"}, args...)...)
	cmd.Env = []string{
		"PATH=" + path, "HOME=" + h.cache, "TMPDIR=" + os.TempDir(),
		"GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=You", "GIT_AUTHOR_EMAIL=" + you, "GIT_COMMITTER_NAME=You", "GIT_COMMITTER_EMAIL=" + you,
	}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (h *hooked) installed() string {
	return h.tools + string(os.PathListSeparator) + os.Getenv("PATH")
}

func (h *hooked) head() string { return h.Git("rev-parse", fixture.Target) }

// The hook refuses a merge whose tree is not the tree of the presumed
// merge (the plan after 1.0.0, I1): check judged the merge that
// synapse computes, and an option of the merge such as -s ours makes
// Git commit another tree, which verify finds invalid (M3).
func TestTheHookRefusesAMergeThatHoldsAnotherTree(t *testing.T) {
	h := newHooked(t)
	tip := h.Commit(h.root, fixture.File("a.txt", "a\n"))
	approval := h.branch("topic", h.ok(tip, h.root, h.alice))

	out, err := h.merge(h.installed(), "-s", "ours", "topic")
	if err == nil || h.head() != h.root {
		t.Fatalf("the hook let a merge with -s ours pass: main at %s\n%s", h.head(), out)
	}
	says(t, out, "M3: ", h.Git("rev-parse", h.root+"^{tree}"), "pre-merge-commit: ", "git merge --abort")
	h.Git("merge", "--abort")

	// The same branch merged plainly is valid, and the hook is quiet
	// (H4): it says nothing of its own and shows nothing of check.
	out, err = h.merge(h.installed(), "topic")
	if err != nil {
		t.Fatalf("the hook refused an approved branch: %v\n%s", err, out)
	}
	for _, word := range []string{"would be valid", "pre-merge-commit", "target ", approval} {
		if strings.Contains(out, word) {
			t.Errorf("the hook is not quiet where the merge is valid: it says %q\n%s", word, out)
		}
	}
	h.judge(h.head(), core.Query{Root: h.root}).finish("", false)
}

// The hook says that synapse is not found where it is not (I7), and
// refuses.
func TestTheHookSaysThatSynapseIsNotFound(t *testing.T) {
	h := newHooked(t)
	h.branch("topic", h.ok(h.Commit(h.root, fixture.File("a.txt", "a\n")), h.root, h.alice))
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	// A path with Git and what the hook needs, and no synapse.
	out, err := h.merge(filepath.Dir(git)+string(os.PathListSeparator)+"/usr/bin"+string(os.PathListSeparator)+"/bin", "topic")
	if _, found := exec.LookPath(filepath.Join(filepath.Dir(git), "synapse")); found == nil {
		t.Skip("the directory of git holds a synapse")
	}
	if err == nil || h.head() != h.root {
		t.Fatalf("the hook let a merge pass without synapse: main at %s\n%s", h.head(), out)
	}
	says(t, out, "pre-merge-commit: ", "synapse is not found in the PATH")
	if strings.Contains(out, "does not find the merge valid") {
		t.Errorf("the hook says that check judged:\n%s", out)
	}
}

// check --tree names the tree that the merge commit is to hold; where
// it is not the tree of the presumed merge, the merge would be
// invalid (M3). The JSON names the tree of the presumed merge.
func TestCheckComparesTheTreeOfTheMerge(t *testing.T) {
	d := soloWith(t, "sha1", passes...)
	tip := d.Commit(d.root, fixture.File("a.txt", "a\n"))
	d.branch("topic", d.ok(tip, d.root, d.alice))
	merged := d.Git("rev-parse", tip+"^{tree}")
	other := d.Git("rev-parse", d.root+"^{tree}")

	a := d.check("--root", d.root, "--json", "topic")
	var answer struct {
		Tree    string `json:"tree"`
		Verdict string `json:"verdict"`
	}
	if err := json.Unmarshal([]byte(a.out), &answer); err != nil {
		t.Fatalf("the JSON of check: %v\n%s", err, a.out)
	}
	expect(t, "the tree of the presumed merge in the JSON", answer.Tree, merged)

	a = d.check("--root", d.root, "--tree", merged, "topic")
	if a.status != wouldBeValid {
		t.Errorf("check with the tree of the presumed merge: exit status %d\n%s%s", a.status, a.out, a.errors)
	}
	a = d.check("--root", d.root, "--tree", other, "topic")
	if a.status != wouldBeInvalid {
		t.Errorf("check with another tree: exit status %d\n%s%s", a.status, a.out, a.errors)
	}
	says(t, a.out, "refused, whoever approves:\n", "M3: ", other, merged, "topic: would be invalid\n")

	a = d.check("--root", d.root, "--tree", other, "--json", "topic")
	var refused struct {
		Verdict string        `json:"verdict"`
		Refused []core.Reason `json:"refused"`
	}
	if err := json.Unmarshal([]byte(a.out), &refused); err != nil {
		t.Fatalf("the JSON of check: %v\n%s", err, a.out)
	}
	if refused.Verdict != wouldInvalid || len(refused.Refused) != 1 || refused.Refused[0].Rule != "M3" {
		t.Errorf("the JSON of check with another tree:\n%s", a.out)
	}

	// What is no id of a tree is a wrong use.
	for _, tree := range []string{"", "main", strings.Repeat("g", 40), merged[:39], tip} {
		a = d.check("--root", d.root, "--tree", tree, "topic")
		if a.status != exitError || a.out != "" {
			t.Errorf("check --tree %q: exit status %d\n%s%s", tree, a.status, a.out, a.errors)
		}
	}
	says(t, checkUsage, "--tree <id>")
}
