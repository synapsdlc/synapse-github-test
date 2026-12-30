package main

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/adapter/git"
	"javafreedom.org/synapsdlc/internal/adapter/sshsig"
	"javafreedom.org/synapsdlc/internal/core"
	"javafreedom.org/synapsdlc/internal/fixture"
)

// command runs synapse and returns its exit status and what it wrote.
func command(args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	status := run(args, &stdout, &stderr)
	return status, stdout.String(), stderr.String()
}

func TestTheExitStatusSaysTheVerdict(t *testing.T) {
	w := solo(t)
	tip := w.Commit(w.root, file("a.txt", "a\n"))
	valid := w.Merge(w.root, w.ok(tip, w.root, w.alice))
	invalid := w.Commit(valid, file("b.txt", "b\n"))
	w.SetRef("refs/heads/valid", valid)
	w.SetRef("refs/heads/invalid", invalid)
	// A tag named like the branch: Git's lookup of the short name finds it first.
	w.SetRef("refs/tags/valid", invalid)

	cases := []struct {
		name string
		args []string
		want int
		says string // what the command says where it could not judge
	}{
		{"valid", []string{"--root", w.root, "refs/heads/valid"}, exitValid, ""},
		{"invalid", []string{"--root", w.root, "refs/heads/invalid"}, exitInvalid, ""},
		{"another root than the named one", []string{"--root", valid, "refs/heads/valid"}, exitRefused, ""},
		{"a commit of the line", []string{"--root", w.root, "--commit", valid, "refs/heads/invalid"}, exitValid, ""},
		{"a commit off the line", []string{"--root", w.root, "--commit", tip, "refs/heads/valid"}, exitNotOnLine, ""},
		{"a tag", []string{"--root", w.root, "--tag", "refs/tags/valid", "refs/heads/invalid"}, exitInvalid, ""},
		{"a short name of the target", []string{"--root", w.root, "valid"}, exitError, "the target is a full ref name"},
		{"a short name of a tag", []string{"--root", w.root, "--tag", "valid", "refs/heads/valid"}, exitError, "a tag is named by its full ref name"},
		{"a target that is a tag", []string{"--root", w.root, "refs/tags/valid"}, exitError, "the target is a full ref name"},
		{"a target the repository lacks", []string{"--root", w.root, "refs/heads/none"}, exitError, "the repository holds no ref refs/heads/none"},
		{"no target", []string{"--root", w.root}, exitError, "exactly one target is named, not 0"},
		{"two targets", []string{"refs/heads/valid", "refs/heads/invalid"}, exitError, "exactly one target is named, not 2"},
		{"an unknown option", []string{"--force", "refs/heads/valid"}, exitError, "flag provided but not defined: -force"},
		{"a commit that is no full id", []string{"--root", w.root, "--commit", valid[:12], "refs/heads/valid"}, exitError, "the commit is named by its full id"},
		{"a root that is no full id", []string{"--root", w.root[:12], "refs/heads/valid"}, exitError, "the root is named by its full id"},
		{"a key that is no key", []string{"--root", w.root, "--key", "ssh-ed25519 notbase64", "refs/heads/valid"}, exitError, "the key is named as in the signers"},
		{"a key with a comment", []string{"--root", w.root, "--key", w.alice.Keys[0].Line() + " comment", "refs/heads/valid"}, exitError, "the key is named as in the signers"},
		{"a key file", []string{"--root", w.root, "--key", w.alice.Keys[0].File() + ".pub", "refs/heads/valid"}, exitError, "the key is named as in the signers"},
		{"a key of a type that signs no approval", []string{"--root", w.root, "--key", "ssh-rsa AAAA", "refs/heads/valid"}, exitError, "the key is named as in the signers"},
		{"a key of the signers", []string{"--root", w.root, "--key", w.alice.Keys[0].Line(), "refs/heads/valid"}, exitValid, ""},
		{"a commit and a tag", []string{"--commit", valid, "--tag", "refs/tags/valid", "refs/heads/valid"}, exitError, "--commit and --tag are not named together"},
	}
	for _, c := range cases {
		status, stdout, stderr := command(append([]string{"verify", "-C", w.Dir}, c.args...)...)
		if status != c.want {
			t.Errorf("%s: exit status %d, expected %d\n%s%s", c.name, status, c.want, stdout, stderr)
		}
		if (status == exitError) != (stdout == "") || (status == exitError) != (stderr != "") {
			t.Errorf("%s: with the status %d the command wrote %q and the error %q", c.name, status, stdout, stderr)
		}
		if (c.want == exitError) != (c.says != "") {
			t.Errorf("%s: a case names what the command says exactly where it expects that it could not judge", c.name)
		}
		if !strings.Contains(stderr, c.says) {
			t.Errorf("%s: the command says %q, expected %q", c.name, stderr, c.says)
		}
	}
	if status, _, stderr := command("frobnicate"); status != exitError || !strings.HasPrefix(stderr, "synapse: \"frobnicate\" is no command\n") {
		t.Errorf("an unknown command: exit status %d and %q", status, stderr)
	}
	if status, _, _ := command(); status != exitError {
		t.Errorf("no command: exit status %d", status)
	}

	// Where nothing can be kept, a valid line without a named root is not pinned.
	unlock := w.Lock()
	if status, stdout, _ := command("verify", "-C", w.Dir, "refs/heads/valid"); status != exitNotPinned {
		t.Errorf("not pinned: exit status %d\n%s", status, stdout)
	}
	if status, _, _ := command("verify", "-C", w.Dir, "refs/heads/invalid"); status != exitInvalid {
		t.Errorf("invalid and not pinned: exit status %d", status)
	}
	unlock()
	if kept := w.Kept("synapse.root"); len(kept) != 0 {
		t.Errorf("the runs with a named root or under a lock kept the root %v", kept)
	}

	// The kept root and head refuse with a status of their own.
	if status, stdout, _ := command("verify", "-C", w.Dir, "refs/heads/valid"); status != exitValid || !strings.Contains(stdout, "now keeps the root "+w.root) {
		t.Errorf("the first run: exit status %d\n%s", status, stdout)
	}
	w.SetRef("refs/heads/valid", w.root)
	if status, stdout, _ := command("verify", "-C", w.Dir, "refs/heads/valid"); status != exitRefused || !strings.Contains(stdout, "behind") {
		t.Errorf("a target that is behind: exit status %d\n%s", status, stdout)
	}
	if err := writeGrafts(w, valid+" "+w.root+"\n"); err != nil {
		t.Fatal(err)
	}
	if status, stdout, _ := command("verify", "-C", w.Dir, "refs/heads/invalid"); status != exitInvalid || !strings.Contains(stdout, "L6") {
		t.Errorf("grafts: exit status %d\n%s", status, stdout)
	}
}

func TestTheReportAsJSON(t *testing.T) {
	w := pair(t)
	tip := w.Commit(w.root, file("a.txt", "a\n"))
	approval := w.ok(tip, w.root, w.alice)
	m := w.Merge(w.root, approval)
	w.SetTarget(m)
	status, stdout, stderr := command("verify", "-C", w.Dir, "--json", "--key", w.alice.Keys[0].Line(), fixture.Target)
	if status != exitInvalid {
		t.Fatalf("exit status %d\n%s%s", status, stdout, stderr)
	}
	var report struct {
		Target    string `json:"target"`
		Verdict   string `json:"verdict"`
		Root      string `json:"root"`
		Head      string `json:"head"`
		LastValid string `json:"last_valid"`
		Commits   []struct {
			ID        string `json:"id"`
			Kind      string `json:"kind"`
			Valid     bool   `json:"valid"`
			FourEyes  string `json:"four_eyes"`
			Tip       string `json:"tip"`
			Paths     []string
			Needs     []string
			Reasons   []struct{ Rule, Text string }
			Approvals []struct {
				ID       string
				Approver string
				Roles    []string
				Check    string
				Target   string
				Counts   bool
			}
		} `json:"commits"`
		KeyMerges []string `json:"key_merges"`
		Notes     []string `json:"notes"`
	}
	if err := json.Unmarshal([]byte(stdout), &report); err != nil {
		t.Fatalf("%v\n%s", err, stdout)
	}
	if report.Target != fixture.Target || report.Verdict != "invalid" || report.Root != w.root || report.Head != m || report.LastValid != w.root {
		t.Errorf("the report: %+v", report)
	}
	if len(report.Commits) != 2 || report.Commits[0].Kind != "root" || !report.Commits[0].Valid {
		t.Fatalf("the commits: %+v", report.Commits)
	}
	c := report.Commits[1]
	if c.ID != m || c.Valid || c.Kind != "merge" || c.Tip != tip || c.FourEyes != "required" ||
		!slices.Equal(c.Paths, []string{"a.txt"}) || !slices.Equal(c.Needs, []string{"maintainer"}) ||
		len(c.Reasons) != 1 || c.Reasons[0].Rule != "F2" || c.Reasons[0].Text == "" {
		t.Errorf("the merge: %+v", c)
	}
	if len(c.Approvals) != 1 || c.Approvals[0].ID != approval || c.Approvals[0].Approver != w.alice.Name || !c.Approvals[0].Counts ||
		c.Approvals[0].Check != "pass" || c.Approvals[0].Target != w.root || !slices.Equal(c.Approvals[0].Roles, []string{"maintainer"}) {
		t.Errorf("the approval: %+v", c.Approvals)
	}
	if !slices.Equal(report.KeyMerges, []string{m}) {
		t.Errorf("the merges of the key: %v", report.KeyMerges)
	}
	if len(report.Notes) != 2 {
		t.Errorf("the notes: %q", report.Notes)
	}
}

func TestTheReportAsText(t *testing.T) {
	w := solo(t)
	m := w.land(w.root, file("a.txt", "a\n"))
	old := w.ok(w.Commit(m, file("b.txt", "b\n")), w.root, w.alice, "maintainer", "ops")
	top := w.Merge(m, old)
	w.SetTarget(top)
	_, stdout, _ := command("verify", "-C", w.Dir, "--root", w.root, "--key", w.bob.Keys[0].Line(), fixture.Target)
	for _, want := range []string{
		"target refs/heads/main\n",
		"root   " + w.root + "\n",
		w.root + " root  valid\n",
		m + " merge valid, four eyes was not required\n",
		top + " merge invalid\n",
		"    M4: ",
		"    M5: ",
		"    the approval " + old + " of alice@example.org does not count: A4: ",
		"the key took part in 0 merges\n",
		"note: nothing is kept in this clone: a root is named and the clone keeps none\n",
		"refs/heads/main: invalid\n",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("the text lacks %q:\n%s", want, stdout)
		}
	}
}

// Two runs at once: the one that judged the lower head does not move
// the kept head down (L7).
func TestARunThatComesLateMovesTheHeadOnlyUp(t *testing.T) {
	w := solo(t)
	lower := w.land(w.root, file("a.txt", "a\n"))
	higher := w.land(lower, file("b.txt", "b\n"))
	repo, err := git.Open(w.Dir)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	w.SetTarget(lower)
	late, err := core.Judge(repo, sshsig.Verifier{}, core.Query{Target: fixture.Target})
	if err != nil {
		t.Fatal(err)
	}
	w.judge(higher, q()).is(core.Valid)
	if _, err := repo.Keep(fixture.Target, late.Keep); err != nil {
		t.Fatal(err)
	}
	expectList(t, "the kept head", w.Kept(fixture.HeadKey(fixture.Target)), higher)

	// And a run does not write over a root that another run kept meanwhile.
	other := fixture.New(t)
	root := other.Root(w.cfg.Edits()...)
	other.SetTarget(root)
	otherRepo, err := git.Open(other.Dir)
	if err != nil {
		t.Fatal(err)
	}
	defer otherRepo.Close()
	first, err := core.Judge(otherRepo, sshsig.Verifier{}, core.Query{Target: fixture.Target})
	if err != nil {
		t.Fatal(err)
	}
	other.Keep("synapse.root", lower)
	if _, err := otherRepo.Keep(fixture.Target, first.Keep); err != nil {
		t.Fatal(err)
	}
	expectList(t, "the kept root", other.Kept("synapse.root"), lower)
	expectList(t, "the kept head", other.Kept(fixture.HeadKey(fixture.Target)))
}

func writeGrafts(w *world, text string) error {
	return os.WriteFile(w.GitDir("info/grafts"), []byte(text), 0o600)
}
