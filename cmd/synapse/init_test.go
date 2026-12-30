package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/core"
	"javafreedom.org/synapsdlc/internal/fixture"
)

// site is a repository in which a person founds a line, and their
// machine: a home, and a directory of programs that holds a sandbox
// which runs its command as it is.
type site struct {
	*fixture.Repo
	t     *testing.T
	home  string
	tools string
	you   *fixture.Person
}

const you = "you@example.org"

func newSite(t *testing.T, format string) *site {
	s := &site{Repo: fixture.NewFormat(t, format), t: t, home: t.TempDir(), tools: t.TempDir()}
	s.you = s.Person(you)
	sandbox := "#!/bin/sh\nwhile [ \"$1\" != -- ]; do shift; done\nshift\nexec \"$@\"\n"
	//nolint:gosec // G306: a program has to be executable.
	if err := os.WriteFile(filepath.Join(s.tools, "srt"), []byte(sandbox), 0o700); err != nil {
		t.Fatal(err)
	}
	return s
}

// environ is the environment of the person; the sandbox is installed
// where path names the directory of the tools.
func (s *site) environ(path string) []string {
	return []string{"PATH=" + path, "HOME=" + s.home, "XDG_CACHE_HOME=" + filepath.Join(s.home, "cache"), "TMPDIR=" + os.TempDir()}
}

func (s *site) installed() string { return s.tools + string(os.PathListSeparator) + os.Getenv("PATH") }

// synapse runs a command of synapse at the site.
func (s *site) synapse(path, reply string, args ...string) answer {
	s.t.Helper()
	var stdout, stderr bytes.Buffer
	session := &session{stdin: strings.NewReader(reply), stdout: &stdout, stderr: &stderr, environ: s.environ(path)}
	status := session.run(args)
	return answer{status, stdout.String(), stderr.String()}
}

// init runs synapse init for you with the first key and the check
// make check, the sandbox installed.
func (s *site) init(args ...string) answer {
	s.t.Helper()
	full := append([]string{"init", "-C", s.Dir, "--principal", you, "--key", s.you.Keys[0].File()}, args...)
	return s.synapse(s.installed(), "", append(full, "--", "make", "check")...)
}

// founded expects that the run founded a line, and returns its root.
func (s *site) founded(a answer) string {
	s.t.Helper()
	if a.status != exitValid {
		s.t.Fatalf("exit status %d\n%s%s", a.status, a.out, a.errors)
	}
	root := strings.TrimSuffix(a.out, "\n")
	if root != s.Git("rev-parse", "refs/heads/main") || len(root) != s.IDLength() {
		s.t.Fatalf("the run printed %q, and main stands at %s", a.out, s.Git("rev-parse", "refs/heads/main"))
	}
	return root
}

// parents expects the parents of a commit.
func (s *site) parents(commit string, parents ...string) {
	s.t.Helper()
	if got := strings.Fields(s.Git("rev-list", "--parents", "-1", commit))[1:]; strings.Join(got, " ") != strings.Join(parents, " ") {
		s.t.Errorf("the parents of %s are %v, expected %v", commit, got, parents)
	}
}

// refs returns every ref with its commit.
func (s *site) refs() string { return s.Git("for-each-ref", "--format=%(refname) %(objectname)") }

// unfounded expects that the run founded nothing.
func (s *site) unfounded(a answer, status int, refs string, words ...string) {
	s.t.Helper()
	if a.status != status || a.out != "" {
		s.t.Errorf("exit status %d, expected %d\n%s%s", a.status, status, a.out, a.errors)
	}
	if now := s.refs(); now != refs {
		s.t.Errorf("the refs changed from\n%s\nto\n%s", refs, now)
	}
	says(s.t, a.errors, words...)
}

// configuration reads the configuration a commit holds.
func (s *site) configuration(commit string) *core.Configuration {
	s.t.Helper()
	cfg, err := core.ParseConfiguration([]byte(s.Git("show", commit+":"+core.RuleFilePath)+"\n"), []byte(s.Git("show", commit+":"+core.SignersPath)+"\n"))
	if err != nil {
		s.t.Fatalf("the configuration of %s: %v", commit, err)
	}
	return cfg
}

func (s *site) verify(root string) {
	s.t.Helper()
	if a := s.synapse(s.installed(), "", "verify", "-C", s.Dir, "--root", root, "refs/heads/main"); a.status != exitValid {
		s.t.Errorf("verify: exit status %d\n%s%s", a.status, a.out, a.errors)
	}
}

func TestInitFoundsALineInAnEmptyRepository(t *testing.T) {
	for _, format := range []string{"sha1", "sha256"} {
		t.Run(format, func(t *testing.T) {
			s := newSite(t, format)
			a := s.init()
			root := s.founded(a)
			s.parents(root)
			if files := s.Git("ls-tree", "-r", "--name-only", root); files != core.SignersPath+"\n"+core.RuleFilePath+"\n"+settingsPath {
				t.Errorf("the root holds %q", files)
			}
			if got, want := s.Git("show", root+":"+core.SignersPath), you+` namespaces="git,synapse-approval" `+s.you.Keys[0].Line(); got != want {
				t.Errorf("the signers are\n%s\nexpected\n%s", got, want)
			}
			says(t, s.Git("show", root+":"+core.RuleFilePath), "synapse = 1\n", `check = ["srt", "--settings", ".synapse/sandbox.json", "--", "make", "check"]`, `default = ["maintainer"]`, "[roles]\nmaintainer = [\""+you+"\"]")
			// The files stand in the working tree as the root holds them.
			if status := s.Git("status", "--porcelain"); status != "" {
				t.Errorf("git status says\n%s", status)
			}
			if _, err := os.Stat(filepath.Join(s.Dir, core.RuleFilePath)); err != nil {
				t.Error(err)
			}
			// The root is signed with Git, by the key of the signers it holds.
			s.Git("-c", "gpg.format=ssh", "-c", "gpg.ssh.allowedSignersFile="+filepath.Join(s.Dir, core.SignersPath), "verify-commit", root)
			// init keeps nothing, and verify takes the line.
			if kept := s.Kept("synapse.root"); len(kept) != 0 {
				t.Errorf("init kept the root %v", kept)
			}
			s.verify(root)

			// From here a change is approved and merged with plain Git.
			tip := s.Commit(root, fixture.File("a.txt", "a\n"))
			s.SetRef("refs/heads/topic", tip)
			approve := s.synapse(s.installed(), "yes\n", "approve", "-C", s.Dir, "--root", root, "--key", s.you.Keys[0].File(), "--no-check", "topic")
			if approve.status != exitValid {
				t.Fatalf("approve: exit status %d\n%s%s", approve.status, approve.out, approve.errors)
			}
			says(t, s.Git("cat-file", "commit", "refs/heads/topic"), "Role: maintainer\n", "Approver: "+you+"\n")
		})
	}
}

func TestInitWritesWhatItIsTold(t *testing.T) {
	s := newSite(t, "sha1")
	backup := s.Key("ecdsa-sha2-nistp256")
	root := s.founded(s.init("--key", backup.File(), "--role", "owner"))
	cfg := s.configuration(root)
	if len(cfg.Signers) != 2 || cfg.Signers[0].Principal != you || cfg.Signers[1].Principal != you ||
		cfg.Signers[0].Key.String() != s.you.Keys[0].Line() || cfg.Signers[1].Key.String() != backup.Line() {
		t.Errorf("the signers are %+v", cfg.Signers)
	}
	if strings.Join(cfg.Default, " ") != "owner" || !cfg.Holds(you, "owner") || len(cfg.Roles) != 1 {
		t.Errorf("the roles are %v, default %v", cfg.Roles, cfg.Default)
	}
	s.verify(root)
}

func TestTheCheckOfInitIsSandboxedUnlessTheProjectChooses(t *testing.T) {
	// No sandbox is installed where the path does not name the tools.
	bare := t.TempDir()
	s := newSite(t, "sha1")
	args := []string{"init", "-C", s.Dir, "--principal", you, "--key", s.you.Keys[0].File()}
	a := s.synapse(bare, "", append(args, "--", "make", "check")...)
	s.unfounded(a, exitInvalid, "", "srt", "--no-sandbox")
	if _, err := os.Stat(filepath.Join(s.Dir, ".synapse")); err == nil {
		t.Error("the run that founded nothing wrote the configuration")
	}

	// The check is a program with arguments that no shell reads.
	check := []string{"sh", "-c", `echo "a\b" 'c'`, ""}
	a = s.synapse(bare, "", append(append(args, "--no-sandbox", "--"), check...)...)
	root := s.founded(a)
	if got := s.configuration(root).Check; strings.Join(got, "|") != strings.Join(check, "|") {
		t.Errorf("the check is %q, expected %q", got, check)
	}
	says(t, a.errors, "sandbox")
}

// TestInitFoundsTheRootAboveAHistory holds init to adopt a project
// without a cut (ADR-0007): the root is one commit on the head, no
// id changes and no ref but the branch moves.
func TestInitFoundsTheRootAboveAHistory(t *testing.T) {
	s := newSite(t, "sha1")
	first := s.Root(fixture.File("README.md", "read me\n"), fixture.File("src/main.c", "int main;\n"))
	old := s.Commit(first, fixture.File("src/more.c", "int more;\n"))
	s.SetRef("refs/heads/main", old)
	s.SetRef("refs/heads/topic", s.Commit(first, fixture.File("a.txt", "a\n")))
	s.SetRef("refs/tags/v0", first)
	s.Git("reset", "-q", "--hard")
	// What the person has not committed stays as it is.
	for name, content := range map[string]string{"README.md": "changed\n", "note.txt": "a note\n"} {
		if err := os.WriteFile(filepath.Join(s.Dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	s.Git("add", "note.txt")
	others := s.Git("for-each-ref", "--format=%(refname) %(objectname)", "refs/heads/topic", "refs/tags")

	a := s.init()
	root := s.founded(a)
	s.parents(root, old)
	if now := s.Git("for-each-ref", "--format=%(refname) %(objectname)"); now != "refs/heads/main "+root+"\n"+others {
		t.Errorf("the refs are\n%s", now)
	}
	if strings.Contains(a.errors, "before-founding") || strings.Contains(a.errors, "earlier history") {
		t.Errorf("init speaks of a branch for the earlier history:\n%s", a.errors)
	}
	want := core.SignersPath + "\n" + core.RuleFilePath + "\n" + settingsPath + "\nREADME.md\nsrc/main.c\nsrc/more.c"
	if files := s.Git("ls-tree", "-r", "--name-only", root); files != want {
		t.Errorf("the root holds %q", files)
	}
	if s.Git("rev-parse", root+":src") != s.Git("rev-parse", old+":src") || s.Git("show", root+":README.md") != "read me" {
		t.Error("the root does not hold the files of the earlier head")
	}
	if status := s.Git("status", "--porcelain"); status != " M README.md\nA  note.txt" {
		t.Errorf("git status says\n%s", status)
	}
	if head := s.Git("symbolic-ref", "HEAD"); head != "refs/heads/main" {
		t.Errorf("HEAD names %s", head)
	}
	s.Git("-c", "gpg.format=ssh", "-c", "gpg.ssh.allowedSignersFile="+filepath.Join(s.Dir, core.SignersPath), "verify-commit", root)
	s.verify(root)

	// A new clone finds the same root without a name for it, and
	// answers for a commit of the earlier history.
	clone := filepath.Join(t.TempDir(), "clone")
	s.Git("clone", "-q", s.Dir, clone)
	if v := s.synapse(s.installed(), "", "verify", "-C", clone, "refs/heads/main"); v.status != exitValid || !strings.Contains(v.out, "root   "+root+"\n") {
		t.Errorf("verify in a new clone: exit status %d\n%s%s", v.status, v.out, v.errors)
	}
	if v := s.synapse(s.installed(), "", "verify", "-C", clone, "--tag", "refs/tags/v0", "refs/heads/main"); v.status != exitNotOnLine || !strings.HasSuffix(v.out, first+": below the root\n") {
		t.Errorf("verify of a tag below the root: exit status %d\n%s%s", v.status, v.out, v.errors)
	}

	// A branch that was cut before the adoption is approved and merged
	// without a rebase. Approved without a check, the merge lacks
	// nothing else.
	approve := s.synapse(s.installed(), "yes\n", "approve", "-C", s.Dir, "--root", root, "--key", s.you.Keys[0].File(), "--no-check", "topic")
	if approve.status != exitValid {
		t.Fatalf("approve: exit status %d\n%s%s", approve.status, approve.out, approve.errors)
	}
	s.SetRef("refs/heads/main", s.Merge(root, s.Git("rev-parse", "refs/heads/topic")))
	v := s.synapse(s.installed(), "", "verify", "-C", s.Dir, "refs/heads/main")
	if v.status != exitInvalid || !strings.Contains(v.out, " merge invalid\n    M5: ") || strings.Count(v.out, "\n    ") != 1 {
		t.Errorf("verify above the merge: exit status %d\n%s%s", v.status, v.out, v.errors)
	}
}

// TestInitFoundsTheRootAboveAnEarlierAttempt holds init to found a
// line whose history holds a rule file that is not accepted: such a
// commit is history, and the root above it is the way out (O33).
func TestInitFoundsTheRootAboveAnEarlierAttempt(t *testing.T) {
	s := newSite(t, "sha1")
	attempt := s.Root(fixture.File("README.md", "read me\n"), fixture.File(core.RuleFilePath, "an earlier attempt\n"))
	old := s.Commit(attempt, fixture.Remove(core.RuleFilePath))
	s.SetRef("refs/heads/main", old)
	s.Git("reset", "-q", "--hard")
	root := s.founded(s.init())
	s.parents(root, old)
	v := s.synapse(s.installed(), "", "verify", "-C", s.Dir, "refs/heads/main")
	if v.status != exitValid || !strings.Contains(v.out, "root   "+root+"\n") {
		t.Errorf("verify: exit status %d\n%s%s", v.status, v.out, v.errors)
	}
}

func TestInitRefusesWhatWouldBeNoLine(t *testing.T) {
	s := newSite(t, "sha1")
	base := []string{"init", "-C", s.Dir}
	person := []string{"--principal", you, "--key", s.you.Keys[0].File()}
	run := func(args ...string) answer { return s.synapse(s.installed(), "", append(base, args...)...) }
	with := func(more ...string) []string { return append(append([]string{}, person...), more...) }

	// Wrong use.
	for name, args := range map[string][]string{
		"no check":       person,
		"no principal":   {"--key", s.you.Keys[0].File(), "--", "make"},
		"no key":         {"--principal", you, "--", "make"},
		"unknown":        with("--force", "--", "make"),
		"no cut":         with("--earlier", "history", "--", "make"),
		"an empty check": with("--", ""),
	} {
		if a := run(args...); a.status != exitError || a.out != "" {
			t.Errorf("%s: exit status %d\n%s%s", name, a.status, a.out, a.errors)
		}
	}
	// What the rules refuse in a configuration.
	rsa := s.Key("ssh-rsa")
	s.unfounded(run("--principal", "you and me", "--key", s.you.Keys[0].File(), "--", "make"), exitInvalid, "", "principal")
	s.unfounded(run("--principal", you, "--key", rsa.File(), "--", "make"), exitError, "", "key")
	s.unfounded(run(with("--role", "Owner", "--", "make")...), exitInvalid, "", "role")
	s.unfounded(run(with("--key", s.you.Keys[0].File(), "--", "make")...), exitInvalid, "", "P7")

	// A file of the configuration that is there already.
	if err := os.MkdirAll(filepath.Join(s.Dir, ".synapse"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.Dir, core.RuleFilePath), []byte("mine\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s.unfounded(s.init(), exitInvalid, "", core.RuleFilePath)
	if mine, err := os.ReadFile(filepath.Join(s.Dir, core.RuleFilePath)); err != nil || string(mine) != "mine\n" { //nolint:gosec // G304: a file of the test.
		t.Errorf("the file of the person holds %q: %v", mine, err)
	}

	// What stands in the way of the two files is found before any
	// ref moves: a file or a symbolic link where the directory goes,
	// and an index that another program holds.
	elsewhere := t.TempDir()
	for name, block := range map[string]func(dir string) error{
		"a file .synapse": func(dir string) error { return os.WriteFile(filepath.Join(dir, ".synapse"), []byte("mine\n"), 0o600) },
		"a link .synapse": func(dir string) error { return os.Symlink(elsewhere, filepath.Join(dir, ".synapse")) },
		"a locked index":  func(dir string) error { return os.WriteFile(filepath.Join(dir, ".git", "index.lock"), nil, 0o600) },
	} {
		blocked := newSite(t, "sha1")
		old := blocked.Root(fixture.File("README.md", "read me\n"))
		blocked.SetRef("refs/heads/main", old)
		blocked.Git("reset", "-q", "--hard")
		if err := block(blocked.Dir); err != nil {
			t.Fatal(err)
		}
		refs := blocked.refs()
		a := blocked.init()
		blocked.unfounded(a, exitInvalid, refs)
		if a.errors == "" {
			t.Errorf("%s: init says nothing", name)
		}
	}
	if left, err := os.ReadDir(elsewhere); err != nil || len(left) != 0 {
		t.Errorf("init wrote outside the working tree: %v %v", left, err)
	}

	// A line that is founded already.
	done := newSite(t, "sha1")
	done.founded(done.init())
	refs := done.refs()
	done.unfounded(done.init(), exitInvalid, refs, "configuration")

	// A head on no branch.
	detached := newSite(t, "sha1")
	old := detached.Root(fixture.File("README.md", "read me\n"))
	detached.SetRef("refs/heads/main", old)
	detached.Git("reset", "-q", "--hard")
	detached.Git("checkout", "-q", "--detach")
	refs = detached.refs()
	detached.unfounded(detached.init(), exitInvalid, refs, "branch")

	// A line that holds a configuration below its head: that commit
	// is the root (O37).
	root := done.Git("rev-parse", "refs/heads/main")
	done.SetRef("refs/heads/main", done.Commit(root, fixture.Remove(core.RuleFilePath), fixture.Remove(core.SignersPath)))
	done.Git("reset", "-q", "--hard")
	refs = done.refs()
	done.unfounded(done.init(), exitInvalid, refs, "configuration", root)

	// A line that holds a rule file of a format this synapse does not
	// know: a newer synapse may take that commit for the root.
	newer := newSite(t, "sha1")
	format := newer.Root(fixture.File("README.md", "read me\n"), fixture.File(core.RuleFilePath, "synapse = 2\n"))
	newer.SetRef("refs/heads/main", newer.Commit(format, fixture.Remove(core.RuleFilePath)))
	newer.Git("reset", "-q", "--hard")
	refs = newer.refs()
	newer.unfounded(newer.init(), exitError, refs, "newer synapse", format)

	// A line on which the judge gives no verdict: Git's own lookup
	// finds no rule file in a tree out of order, and another reader
	// may.
	unsorted := newSite(t, "sha1")
	blob := unsorted.Blob("content\n")
	first := unsorted.RawCommit(fixture.Headers(unsorted.RawTree(
		fixture.RawEntry{Mode: "100644", Name: "b.txt", ID: blob}, fixture.RawEntry{Mode: "100644", Name: "a.txt", ID: blob})), "A tree out of order\n")
	unsorted.SetRef("refs/heads/main", unsorted.RawCommit(fixture.Headers(unsorted.Tree("", fixture.File("README.md", "read me\n")), first), "A plain tree\n"))
	unsorted.Git("reset", "-q", "--hard")
	refs = unsorted.refs()
	unsorted.unfounded(unsorted.init(), exitError, refs, "strict checks")

	// A history whose files no root may hold (L2, P8).
	odd := newSite(t, "sha1")
	old = odd.Root(fixture.File("Name.txt", "one\n"), fixture.File("name.txt", "two\n"))
	odd.SetRef("refs/heads/main", old)
	refs = odd.refs()
	odd.unfounded(odd.init(), exitInvalid, refs, "P8")
}

func TestInitRunsNoHook(t *testing.T) {
	s := newSite(t, "sha1")
	ran := filepath.Join(s.home, "a hook ran")
	if err := os.MkdirAll(s.GitDir("hooks"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, hook := range []string{"reference-transaction", "post-commit", "pre-commit", "commit-msg", "post-index-change"} {
		//nolint:gosec // G306: a hook has to be executable.
		if err := os.WriteFile(s.GitDir(filepath.Join("hooks", hook)), []byte("#!/bin/sh\necho "+hook+" >> '"+ran+"'\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	s.founded(s.init())
	if hooks, err := os.ReadFile(ran); err == nil { //nolint:gosec // G304: a file of the test.
		t.Errorf("init ran the hooks:\n%s", hooks)
	}
}

// TestTheQuickstartOfTheReadme runs the commands of the README from an
// empty directory, with the program built from this tree.
func TestTheQuickstartOfTheReadme(t *testing.T) {
	page, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, rest, found := strings.Cut(string(page), "\n## Quickstart\n")
	if !found {
		t.Fatal("the README has no section Quickstart")
	}
	// The block with the commands is the one that founds the line.
	var script string
	for _, block := range strings.Split(rest, "\n```sh\n")[1:] {
		block, _, _ = strings.Cut(block, "\n```\n")
		if strings.Contains(block, "synapse init") {
			script = block
		}
	}
	if !strings.Contains(script, "synapse approve") || !strings.Contains(script, "git merge --no-ff") || strings.Contains(script, "--no-sandbox") {
		t.Fatalf("the quickstart does not found, approve and merge with the sandboxed check:\n%s", script)
	}

	s := newSite(t, "sha1")
	//nolint:gosec // G204: the go program builds this package.
	if out, err := exec.Command("go", "build", "-o", filepath.Join(s.tools, "synapse"), ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	// The key the quickstart names, made before it as the README says.
	if err := os.Mkdir(filepath.Join(s.home, ".ssh"), 0o700); err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // G204: ssh-keygen makes a key of the test.
	if out, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", "", "-f", filepath.Join(s.home, ".ssh", "id_approval")).CombinedOutput(); err != nil {
		t.Fatalf("ssh-keygen: %v\n%s", err, out)
	}
	cmd := exec.Command("sh", "-e", "-c", script) //nolint:gosec // G204: the commands of the README.
	cmd.Dir = t.TempDir()
	cmd.Env = append(s.environ(s.installed()),
		"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=You", "GIT_AUTHOR_EMAIL="+you, "GIT_COMMITTER_NAME=You", "GIT_COMMITTER_EMAIL="+you)
	// The one thing the person types: yes, when approve asks.
	cmd.Stdin = strings.NewReader("yes\n")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the quickstart: %v\n%s", err, out)
	}
	if !strings.HasSuffix(string(out), "refs/heads/main: valid\n") || strings.Count(string(out), " merge valid") != 1 {
		t.Errorf("the quickstart does not end with a valid line of one merge:\n%s", out)
	}
}
