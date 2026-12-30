package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/core"
	"javafreedom.org/synapsdlc/internal/fixture"
)

// desk is where a person approves: a world, and the directory in which
// their machine keeps what is not the repository's.
type desk struct {
	*world
	cache string
}

func newDesk(w *world) *desk { return &desk{world: w, cache: w.t.TempDir()} }

// passes is a check that passes.
var passes = []string{"true"}

// soloWith is a world whose root names alice alone and the check.
func soloWith(t *testing.T, format string, check ...string) *desk {
	w := newWorldIn(t, format)
	cfg := w.one()
	cfg.Check = check
	w.found(cfg)
	w.SetTarget(w.root)
	return newDesk(w)
}

// answer is what a run of approve gave back.
type answer struct {
	status      int
	out, errors string
}

// approve runs synapse approve as the person, who types the reply
// when asked. The root is named unless the arguments name one or the
// clone is to be asked.
func (d *desk) approve(by *fixture.Person, reply string, args ...string) answer {
	d.t.Helper()
	return d.approveWith(by.Keys[0].File(), reply, args...)
}

// approveWith runs synapse approve with a key file.
func (d *desk) approveWith(key, reply string, args ...string) answer {
	d.t.Helper()
	var stdout, stderr bytes.Buffer
	s := &session{
		stdin:  strings.NewReader(reply),
		stdout: &stdout,
		stderr: &stderr,
		environ: []string{
			"PATH=" + os.Getenv("PATH"),
			"HOME=" + d.cache,
			"XDG_CACHE_HOME=" + d.cache,
			// No agent listens there: the key file signs.
			"SSH_AUTH_SOCK=" + filepath.Join(d.cache, "agent"),
		},
	}
	full := []string{"approve", "-C", d.Dir, "--key", key}
	if !strings.Contains(strings.Join(args, " "), "--root") {
		full = append(full, "--root", d.root)
	}
	status := s.run(append(full, args...))
	return answer{status, stdout.String(), stderr.String()}
}

// written expects that the run wrote an approval on the branch, and
// returns the approval and its message.
func (d *desk) written(a answer, branch, before string) (string, string) {
	d.t.Helper()
	if a.status != exitValid {
		d.t.Fatalf("exit status %d\n%s%s", a.status, a.out, a.errors)
	}
	head := d.Git("rev-parse", "refs/heads/"+branch)
	if head == before || d.Git("rev-parse", head+"^") != before {
		d.t.Fatalf("the branch %s stands at %s, not one commit above %s\n%s%s", branch, head, before, a.out, a.errors)
	}
	if !strings.Contains(a.out, head) {
		d.t.Errorf("the run does not name the approval %s\n%s", head, a.out)
	}
	return head, d.Git("cat-file", "commit", head)
}

// nothing expects that the run wrote no approval and ended with the
// status, naming each of the words.
func (d *desk) nothing(a answer, status int, branch, before string, words ...string) {
	d.t.Helper()
	if a.status != status {
		d.t.Errorf("exit status %d, expected %d\n%s%s", a.status, status, a.out, a.errors)
	}
	if head := d.Git("rev-parse", "refs/heads/"+branch); head != before {
		d.t.Errorf("the branch %s moved to %s", branch, head)
	}
	for _, word := range words {
		if !strings.Contains(a.out+a.errors, word) {
			d.t.Errorf("the run does not say %q\n%s%s", word, a.out, a.errors)
		}
	}
}

// branch points a branch at a commit.
func (d *desk) branch(name, commit string) string {
	d.t.Helper()
	d.SetRef("refs/heads/"+name, commit)
	return commit
}

// merged merges the branch into the target with Git's own merge and
// judges the line.
func (d *desk) merged(branch string) *outcome {
	d.t.Helper()
	first := d.Git("rev-parse", fixture.Target)
	m := d.Merge(first, d.Git("rev-parse", "refs/heads/"+branch))
	return d.judge(m, core.Query{Root: d.root})
}

func says(t *testing.T, text string, words ...string) {
	t.Helper()
	for _, word := range words {
		if !strings.Contains(text, word) {
			t.Errorf("the text does not say %q\n%s", word, text)
		}
	}
}

func TestAnApprovalOfApproveIsOneVerifyAccepts(t *testing.T) {
	for _, format := range []string{"sha1", "sha256"} {
		t.Run(format, func(t *testing.T) {
			d := soloWith(t, format, passes...)
			tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n"), fixture.File("docs/guide.md", "new\n")))
			a := d.approve(d.alice, "yes\n", "topic")
			approval, object := d.written(a, "topic", tip)
			says(t, a.out, tip, d.root, "a.txt", "docs/guide.md", "maintainer", d.alice.Name, "nothing is missing")
			says(t, object, "\n\nApprove "+tip+"\n\nApproves: "+tip+"\nTarget: "+d.root+"\nRole: maintainer\nCheck: pass\nApprover: "+d.alice.Name+"\n\n-----BEGIN SSH SIGNATURE-----\n")
			if d.TreeOf(approval) != d.TreeOf(tip) {
				t.Error("the approval changes the tree")
			}
			o := d.merged("topic")
			o.finish("", false)
			if got := o.commit(o.report.Head).Approval; len(got) != 1 || got[0].ID != approval || !got[0].Counts {
				t.Errorf("the merge does not stand on the approval %s\n%s", approval, o.text())
			}
		})
	}
}

func TestTheCheckRunsOnTheMergeResultWithoutTheAgent(t *testing.T) {
	// The check passes only where the file of the branch and the file
	// of the target both stand, and no socket of an agent is named.
	d := soloWith(t, "sha1", "sh", "-c", "test -f a.txt && test -f on-target.txt && test -z ${SSH_AUTH_SOCK+set}")
	tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
	d.SetTarget(d.land(d.root, fixture.File("on-target.txt", "t\n")))
	target := d.Git("rev-parse", fixture.Target)
	_, object := d.written(d.approve(d.alice, "yes\n", "topic"), "topic", tip)
	says(t, object, "Target: "+target+"\n", "Check: pass\n")
	d.merged("topic").finish("", false)
}

func TestAFailingCheckWritesNothing(t *testing.T) {
	d := soloWith(t, "sha1", "sh", "-c", "echo the check says no; exit 3")
	tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
	d.nothing(d.approve(d.alice, "yes\n", "topic"), exitInvalid, "topic", tip, "the check says no", "failed")
}

func TestWithoutTheCheckTheApprovalSaysNone(t *testing.T) {
	d := soloWith(t, "sha1", "false")
	tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
	a := d.approve(d.alice, "yes\n", "--no-check", "topic")
	_, object := d.written(a, "topic", tip)
	says(t, object, "Check: none\n")
	says(t, a.out, "M5")
	d.merged("topic").is(core.Invalid).invalid(d.Git("rev-parse", fixture.Target), "M5")

	// The same person gives the check afterwards, and nothing else.
	d2 := soloWith(t, "sha1", passes...)
	tip = d2.branch("topic", d2.Commit(d2.root, fixture.File("a.txt", "a\n")))
	approval, _ := d2.written(d2.approve(d2.alice, "yes\n", "--no-check", "topic"), "topic", tip)
	_, object = d2.written(d2.approve(d2.alice, "yes\n", "topic"), "topic", approval)
	says(t, object, "Approves: "+tip+"\n", "Check: pass\n")
	d2.merged("topic").finish("", false)
}

func TestOnlyYesApproves(t *testing.T) {
	d := soloWith(t, "sha1", passes...)
	tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
	for _, reply := range []string{"", "\n", "no\n", "y\n", "yes please\n", "YES\n", "yes"} {
		d.nothing(d.approve(d.alice, reply, "topic"), exitInvalid, "topic", tip, "nothing is approved")
	}
	d.written(d.approve(d.alice, "yes\n", "topic"), "topic", tip)
}

// teams is a world with three people: alice holds maintainer, bob
// docs, which docs/** needs as well, and carol stands in the signers
// without a role.
func teams(t *testing.T) (*desk, *fixture.Person) {
	w := newWorld(t)
	carol := w.Person("carol@example.org")
	w.found(fixture.Config{
		Check:  passes,
		Roles:  map[string][]string{"maintainer": {w.alice.Name}, "docs": {w.bob.Name}, "ops": {w.bob.Name}},
		Rules:  []fixture.Rule{{Paths: []string{"docs/**"}, Roles: []string{"docs", "maintainer"}}},
		People: []*fixture.Person{w.alice, w.bob, carol},
	})
	w.SetTarget(w.root)
	return newDesk(w), carol
}

func TestAnApprovalNamesTheRolesTheChangeNeedsAndThePersonHolds(t *testing.T) {
	d, _ := teams(t)
	tip := d.branch("topic", d.Commit(d.root, fixture.File("docs/guide.md", "new\n")))
	a := d.approve(d.alice, "yes\n", "topic")
	first, object := d.written(a, "topic", tip)
	says(t, object, "\nRole: maintainer\nCheck: pass\n")
	says(t, a.out, "docs", "M4", "F2")

	// Bob holds docs and ops; the change needs docs alone.
	a = d.approve(d.bob, "yes\n", "topic")
	_, object = d.written(a, "topic", first)
	says(t, object, "Approves: "+tip+"\n", "\nRole: docs\nCheck: pass\n")
	says(t, a.out, "nothing is missing")
	d.merged("topic").finish("", false)
}

func TestAnApprovalForFourEyesAloneNamesTheRolesThePersonHolds(t *testing.T) {
	d, _ := teams(t)
	tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
	// The change needs maintainer; bob holds docs and ops.
	a := d.approve(d.bob, "yes\n", "topic")
	first, object := d.written(a, "topic", tip)
	says(t, object, "\nRole: docs\nRole: ops\nCheck: pass\n")
	says(t, a.out, "four eyes only", "M4")
	a = d.approve(d.alice, "yes\n", "topic")
	d.written(a, "topic", first)
	says(t, a.out, "nothing is missing")
	d.merged("topic").finish("", false)
}

func TestApproveRefusesWhatThePersonCannotGive(t *testing.T) {
	d, carol := teams(t)
	tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))

	// Carol stands in the signers and holds no role.
	d.nothing(d.approve(carol, "yes\n", "topic"), exitInvalid, "topic", tip, "holds no role")
	// A key the signers do not hold.
	stranger := d.Person("dave@example.org")
	d.nothing(d.approve(stranger, "yes\n", "topic"), exitInvalid, "topic", tip, "signers")

	// Alice has given all she can; a second approval adds nothing.
	first, _ := d.written(d.approve(d.alice, "yes\n", "topic"), "topic", tip)
	d.nothing(d.approve(d.alice, "yes\n", "topic"), exitInvalid, "topic", first, "nothing is missing that")
	// Bob's is still missing for four eyes.
	second, _ := d.written(d.approve(d.bob, "yes\n", "topic"), "topic", first)
	d.nothing(d.approve(d.bob, "yes\n", "topic"), exitInvalid, "topic", second, "nothing is missing that")
}

func TestApproveRefusesAChangeTheRulesRefuse(t *testing.T) {
	d := soloWith(t, "sha1", passes...)
	// The target changed a path of the change as well (M3).
	tip := d.branch("both", d.Commit(d.root, fixture.File("README.md", "mine\n")))
	d.SetTarget(d.land(d.root, fixture.File("README.md", "theirs\n")))
	d.nothing(d.approve(d.alice, "yes\n", "both"), exitInvalid, "both", tip, "README.md")

	// The tip is in the target already.
	target := d.Git("rev-parse", fixture.Target)
	d.branch("old", d.root)
	d.nothing(d.approve(d.alice, "yes\n", "old"), exitInvalid, "old", d.root, "M3")

	// The tip is the head of the target itself.
	d.branch("same", target)
	d.nothing(d.approve(d.alice, "yes\n", "same"), exitInvalid, "same", target, "M3")

	// The change brings a configuration the rules refuse (P5).
	tip = d.branch("broken", d.Commit(target, fixture.File(".synapse/rules.toml", "synapse = 2\n")))
	d.nothing(d.approve(d.alice, "yes\n", "broken"), exitInvalid, "broken", tip, "P5")

	// No such branch, and a target that is no full ref name.
	if a := d.approve(d.alice, "yes\n", "none"); a.status != exitError || a.out != "" {
		t.Errorf("a branch the repository lacks: exit status %d\n%s%s", a.status, a.out, a.errors)
	}
	if a := d.approve(d.alice, "yes\n", "--target", "main", "broken"); a.status != exitError {
		t.Errorf("a short name of the target: exit status %d\n%s%s", a.status, a.out, a.errors)
	}
}

func TestApproveOfARepairShowsWhatEntered(t *testing.T) {
	d, _ := teams(t)
	// A commit pushed straight to the target changes the documents.
	d.SetTarget(d.Commit(d.root, fixture.File("docs/guide.md", "pushed\n")))
	first := d.Git("rev-parse", fixture.Target)
	tip := d.branch("repair", d.Commit(first, fixture.File("a.txt", "a\n")))

	a := d.approve(d.alice, "yes\n", "repair")
	one, object := d.written(a, "repair", tip)
	says(t, a.out, "entered without approval", "docs/guide.md", "M4")
	says(t, object, "Target: "+first+"\n", "\nRole: maintainer\nCheck: pass\n")
	// The paths that entered need docs, which the change alone does not.
	a = d.approve(d.bob, "yes\n", "repair")
	_, object = d.written(a, "repair", one)
	says(t, object, "\nRole: docs\nCheck: pass\n")
	says(t, a.out, "nothing is missing")

	o := d.merged("repair")
	o.invalid(first, "L1")
	if c := o.commit(o.report.Head); !c.Valid || !c.Repair {
		t.Errorf("the merge is no repair\n%s", o.text())
	}
}

func TestApproveRunsNoHookAndKeepsNothing(t *testing.T) {
	d := soloWith(t, "sha1", passes...)
	tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
	ran := filepath.Join(d.cache, "a hook ran")
	if err := os.MkdirAll(d.GitDir("hooks"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, hook := range []string{"reference-transaction", "post-commit", "pre-commit", "commit-msg", "post-checkout", "post-index-change", "post-merge"} {
		//nolint:gosec // G306: a hook has to be executable.
		if err := os.WriteFile(d.GitDir(filepath.Join("hooks", hook)), []byte("#!/bin/sh\necho "+hook+" >> '"+ran+"'\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	d.written(d.approve(d.alice, "yes\n", "topic"), "topic", tip)
	if hooks, err := os.ReadFile(ran); err == nil { //nolint:gosec // G304: a file of the test.
		t.Errorf("approve ran the hooks:\n%s", hooks)
	}
	if kept := append(d.Kept("synapse.root"), d.Kept(fixture.HeadKey(fixture.Target))...); len(kept) != 0 {
		t.Errorf("approve kept %v", kept)
	}
}

func TestApproveNeedsTheRootNamedOrKept(t *testing.T) {
	d := soloWith(t, "sha1", passes...)
	tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
	other := d.Commit(d.root, fixture.File("b.txt", "b\n"))

	// Neither named nor kept: approve keeps none itself.
	d.nothing(d.approve(d.alice, "yes\n", "--root", "", "topic"), exitNotPinned, "topic", tip, "T3")
	if kept := d.Kept("synapse.root"); len(kept) != 0 {
		t.Errorf("approve kept the root %v", kept)
	}
	// Another root than the line's.
	d.nothing(d.approve(d.alice, "yes\n", "--root", other, "topic"), exitRefused, "topic", tip, "T3")
	d.Keep("synapse.root", other)
	d.nothing(d.approve(d.alice, "yes\n", "--root", "", "topic"), exitRefused, "topic", tip, "T3")
	// The kept root is the line's.
	d.Keep("synapse.root", d.root)
	d.written(d.approve(d.alice, "yes\n", "--root", "", "topic"), "topic", tip)
}

func TestTheCheckRunsInANewDirectoryEachTime(t *testing.T) {
	// The check passes where the directory holds the merge result and
	// nothing else: no file that an earlier check left, and no file of
	// an earlier merge result. The rule file takes no double quote
	// inside the command.
	d := soloWith(t, "sha1", "sh", "-c", "test ! -e left && touch left && test $(ls | sort | tr -d '\\n') = $(cat expect)")
	one := d.branch("one", d.Commit(d.root, fixture.File("old.txt", "o\n"), fixture.File("expect", "README.mddocsexpectleftold.txt\n")))
	d.written(d.approve(d.alice, "yes\n", "one"), "one", one)
	two := d.branch("two", d.Commit(d.root, fixture.File("new.txt", "n\n"), fixture.File("expect", "README.mddocsexpectleftnew.txt\n")))
	d.written(d.approve(d.alice, "yes\n", "two"), "two", two)

	// Nothing of a check stays behind.
	err := filepath.WalkDir(d.cache, func(path string, entry os.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			t.Errorf("approve left %s behind", path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestTheClonesOwnCheckoutSettingsDoNotChangeTheMergeResult(t *testing.T) {
	// A sparse checkout would leave the tests out, and the check would
	// pass without them.
	d := soloWith(t, "sha1", "test", "-f", "tests/run")
	tip := d.branch("topic", d.Commit(d.root, fixture.File("tests/run", "run\r\n")))
	d.Git("config", "core.sparseCheckout", "true")
	d.Git("config", "core.autocrlf", "input")
	if err := os.MkdirAll(d.GitDir("info"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(d.GitDir(filepath.Join("info", "sparse-checkout")), []byte("/*\n!/tests/\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	d.written(d.approve(d.alice, "yes\n", "topic"), "topic", tip)
}

func TestTheCheckTakesTheFilesItNamesFromTheTarget(t *testing.T) {
	// The check names the file limits, as a check names the settings
	// of its sandbox. It passes where the named file is the target's,
	// while the file in the merge result is the branch's.
	w := newWorld(t)
	cfg := w.one()
	cfg.Check = []string{"sh", "-c", "test $(cat $0) = target && test $(cat .synapse/limits) = branch", ".synapse/limits"}
	w.found(cfg, fixture.File(".synapse/limits", "target\n"))
	w.SetTarget(w.root)
	d := newDesk(w)
	tip := d.branch("topic", d.Commit(d.root, fixture.File(".synapse/limits", "branch\n"), fixture.File(".synapse/absent", "new\n")))
	a := d.approve(d.alice, "yes\n", "topic")
	d.written(a, "topic", tip)
	says(t, a.out, "limits", "from the target")
}

// Only a file below .synapse is taken from the target. A word that
// happens to be the name of another file stays the word it is: the
// program of the check, an argument such as the goal of make.
func TestAWordOfTheCheckIsNoFileOutsideTheConfiguration(t *testing.T) {
	w := newWorld(t)
	cfg := w.one()
	cfg.Check = []string{"sh", "-c", "test $0 = check", "check"}
	w.found(cfg, fixture.Exec("sh", "#!/bin/sh\nexit 1\n"), fixture.File("check", "a file\n"))
	w.SetTarget(w.root)
	d := newDesk(w)
	tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
	a := d.approve(d.alice, "yes\n", "topic")
	d.written(a, "topic", tip)
	if strings.Contains(a.out, "from the target") {
		t.Errorf("a word of the check was taken for a file\n%s", a.out)
	}
}

// A word of the check below .synapse that the target does not hold as
// a regular file or a directory would be read from the merge result, which the
// branch fills: the check does not run.
func TestTheCheckDoesNotRunWhereTheTargetLacksAFileItNames(t *testing.T) {
	for name, held := range map[string][]fixture.Edit{
		"no file": nil,
		"a link":  {fixture.Link(".synapse/limits", "../README.md")},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			cfg := w.one()
			cfg.Check = []string{"sh", "-c", "echo the check ran", ".synapse/limits"}
			w.found(cfg, held...)
			w.SetTarget(w.root)
			d := newDesk(w)
			tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
			a := d.approve(d.alice, "yes\n", "topic")
			d.nothing(a, exitInvalid, "topic", tip, ".synapse/limits", "no regular file")
			if strings.Contains(a.out+a.errors, "the check ran") {
				t.Errorf("the check ran\n%s%s", a.out, a.errors)
			}
		})
	}
}

// A symbolic link of the branch that leaves the merge result would
// let the check, and a sandbox that follows links, read what lies
// outside. approve runs no check on such a merge result.
func TestApproveRunsNoCheckWhereALinkLeavesTheMergeResult(t *testing.T) {
	for name, to := range map[string]string{
		"up":                  "../../outside",
		"absolute":            "/etc/passwd",
		"up through a link":   "docs/../../outside",
		"nowhere, with a dot": "none/../x",
	} {
		t.Run(name, func(t *testing.T) {
			d := soloWith(t, "sha1", "sh", "-c", "echo the check ran")
			tip := d.branch("topic", d.Commit(d.root, fixture.Link("README.md", to)))
			a := d.approve(d.alice, "yes\n", "topic")
			d.nothing(a, exitInvalid, "topic", tip, "symbolic link", "README.md")
			if strings.Contains(a.out+a.errors, "the check ran") {
				t.Errorf("the check ran\n%s%s", a.out, a.errors)
			}
		})
	}
	t.Run("inside", func(t *testing.T) {
		d := soloWith(t, "sha1", "sh", "-c", "test $(cat l) = $(cat docs/guide.md | head -c 3)the")
		tip := d.branch("topic", d.Commit(d.root, fixture.Link("l", "docs/../docs/guide.md"), fixture.File("docs/guide.md", "thethe\n")))
		a := d.approve(d.alice, "yes\n", "topic")
		d.written(a, "topic", tip)
		says(t, a.out, `"l", a symbolic link to "docs/../docs/guide.md"`)
	})
}

func TestTheCheckGetsNoInputAndCannotRewriteTheScreen(t *testing.T) {
	// The check reads a line and prints bytes that would clear a
	// terminal; the yes is still the person's, and the bytes are gone.
	d := soloWith(t, "sha1", "sh", "-c", "read x; cat clear.txt; test -z $x")
	tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n"), fixture.File("clear.txt", "seen\x1b[2J\x1b[H\rgone\x07\n")))
	a := d.approve(d.alice, "yes\n", "topic")
	d.written(a, "topic", tip)
	if strings.ContainsAny(a.out+a.errors, "\x1b\r\x07") || !strings.Contains(a.errors, "seen") || !strings.Contains(a.errors, "gone") {
		t.Errorf("the output of the check reached the person as %q", a.errors)
	}
	// What is approved stands once more after the check.
	if strings.Count(a.out, `"a.txt"`) < 2 || strings.Count(a.out, tip) < 2 {
		t.Errorf("the change is not shown again after the check\n%s", a.out)
	}
}

func TestAKeyPairThatDoesNotMatchSignsNothing(t *testing.T) {
	d := soloWith(t, "sha1", passes...)
	tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "a\n")))
	// The public file is alice's, the private key beside it is not.
	other := d.Person("other@example.org")
	key := filepath.Join(d.cache, "key")
	for from, to := range map[string]string{other.Keys[0].File(): key, d.alice.Keys[0].File() + ".pub": key + ".pub"} {
		data, err := os.ReadFile(from) //nolint:gosec // G304: a key of the test.
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(to, data, 0o600); err != nil { //nolint:gosec // G703: a key of the test.
			t.Fatal(err)
		}
	}
	d.nothing(d.approveWith(key, "yes\n", "topic"), exitError, "topic", tip, "did not sign")
}

func TestATargetThatMovesWhileApproveRunsChangesNothing(t *testing.T) {
	// The check itself moves the target to a commit that changes the
	// path of the change.
	w := newWorld(t)
	next := filepath.Join(w.Dir, ".git", "next")
	cfg := w.one()
	cfg.Check = []string{"sh", "-c", "git -C " + w.Dir + " update-ref refs/heads/main $(cat " + next + ")"}
	w.found(cfg)
	w.SetTarget(w.root)
	d := newDesk(w)
	tip := d.branch("topic", d.Commit(d.root, fixture.File("a.txt", "mine\n")))
	if err := os.WriteFile(next, []byte(d.Commit(d.root, fixture.File("a.txt", "theirs\n"))), 0o600); err != nil {
		t.Fatal(err)
	}
	d.nothing(d.approve(d.alice, "yes\n", "topic"), exitError, "topic", tip, "moved")
}

func TestTheScriptOfApprovalsByHandIsGone(t *testing.T) {
	for _, name := range []string{"approve-by-hand.sh", "approve-by-hand-test.sh"} {
		if _, err := os.Stat(filepath.Join("..", "..", "scripts", name)); err == nil {
			t.Errorf("scripts/%s is still there (PDR-0004)", name)
		}
	}
	makefile, err := os.ReadFile(filepath.Join("..", "..", "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(makefile), "approve-by-hand") {
		t.Error("the Makefile still names the script")
	}
}
