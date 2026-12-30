package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"javafreedom.org/synapsdlc/internal/adapter/checkcmd"
	"javafreedom.org/synapsdlc/internal/adapter/git"
	"javafreedom.org/synapsdlc/internal/adapter/sshkeygen"
	"javafreedom.org/synapsdlc/internal/core"
)

const approveUsage = `
approve:

Writes your approval of a branch as a commit on it (PDR-0004): it
names the roles the change needs and you hold, runs the check of the
target on the merge result, shows what you approve and signs after
you typed yes, or without the question where you name --yes. Push
the branch and merge it with git merge --no-ff.

  -C <dir>               approve in the repository in <dir>
  --key <key file>       your private SSH key, or your public key while
                         the private one is in ssh-agent
  --target <ref>         the target, refs/heads/main where not named
  --root <id>            the root of the line, where the clone keeps none
  --no-check             do not run the check; the approval says none
  --check-only           run the check and stop: it takes no key, asks
                         nothing and signs nothing (PDR-0010)
  --yes                  sign without the question: the run shows what
                         you approve, runs the check and signs. What
                         then keeps a program from signing is your
                         key alone (docs/keys.md)

Exit status: 0 the approval is written, 1 nothing is approved, 2 the
command could not run, 3 refused by the kept root or head, 4 root not
pinned. With --check-only: 0 the check passed, 1 it failed or did not
run.
`

// approve writes the approval of a branch by the person at the
// session.
func (s *session) approve(args []string) int {
	flags := flag.NewFlagSet("approve", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	dir := flags.String("C", ".", "")
	key := flags.String("key", "", "")
	target := flags.String("target", "refs/heads/main", "")
	root := flags.String("root", "", "")
	noCheck := flags.Bool("no-check", false, "")
	only := flags.Bool("check-only", false, "")
	yes := flags.Bool("yes", false, "")
	switch err := flags.Parse(args); {
	case err != nil:
		return s.wrongUse("approve", "%v", err)
	case *only && *key != "":
		// The check alone takes no key and is no run without the check.
		return s.wrongUse("approve", "--check-only takes no key")
	case *only && *noCheck:
		return s.wrongUse("approve", "--check-only and --no-check are not named together")
	case *only && *yes:
		return s.wrongUse("approve", "--check-only signs nothing, so it takes no --yes")
	case flags.NArg() != 1:
		return s.wrongUse("approve", "exactly one branch is named, not %d", flags.NArg())
	case !*only && *key == "":
		return s.wrongUse("approve", "--key is missing")
	}
	a := &approving{session: s, branch: flags.Arg(0), ref: "refs/heads/" + flags.Arg(0), check: !*noCheck, only: *only, yes: *yes}
	a.query = core.Query{Target: *target, Root: *root}
	a.signer = sshkeygen.Signer{KeyFile: *key, Environ: s.environ, Stderr: s.stderr}
	status, err := a.run(*dir)
	if err != nil {
		say(s.stderr, "synapse approve: %v\n", err)
		return exitError
	}
	return status
}

// approving is one run of approve.
type approving struct {
	*session
	repo     *git.Repository
	query    core.Query
	signer   sshkeygen.Signer
	branch   string // as the person named it
	ref      string
	approver string
	check    bool
	// only: the run ends after the check and signs nothing (PDR-0010).
	only bool
	// yes: the run signs without the question; every refusal stays.
	yes bool
	// links are the symbolic links of the merge result, each with
	// what it points to.
	links map[string]string
	// modules are the submodules of the merge result.
	modules map[string]bool
}

// nothing starts the sentence that says why the run stops: nothing is
// approved, or with --check-only no check runs.
func (a *approving) nothing() string {
	if a.only {
		return "no check runs: "
	}
	return "nothing is approved: "
}

// refuse says why nothing is approved.
func (a *approving) refuse(format string, args ...any) (int, error) {
	say(a.stderr, a.nothing()+format+"\n", args...)
	return exitInvalid, nil
}

// judge judges the presumed merge of a head of the branch into the
// target. It returns no report where the two do not merge.
func (a *approving) judge(head string) (*core.Report, string, []string, error) {
	return presume(a.repo, a.query, head)
}

// presume has Git make the merge of a head into the target on no ref
// and the judge judge the line with it. Where the two do not merge,
// it returns the paths in conflict and no report.
func presume(repo *git.Repository, query core.Query, head string) (*core.Report, string, []string, error) {
	if !strings.HasPrefix(query.Target, "refs/heads/") && !strings.HasPrefix(query.Target, "refs/remotes/") {
		return nil, "", nil, fmt.Errorf("the target is a full ref name, refs/heads/<branch> or refs/remotes/<remote>/<branch>: %q", query.Target)
	}
	first, found, err := repo.Ref(query.Target)
	if err != nil {
		return nil, "", nil, err
	}
	if !found {
		hint := ""
		if branch, local := strings.CutPrefix(query.Target, "refs/heads/"); local {
			// A clone that follows the target and has no branch of it.
			if remote, err := repo.RemoteBranches(branch); err == nil && len(remote) > 0 {
				hint = "; a remote holds a branch of that name, which is named as the target with --target " + strings.Join(remote, " or --target ")
			}
		}
		return nil, "", nil, fmt.Errorf("the repository holds no ref %s%s", query.Target, hint)
	}
	if first == head {
		// No merge of a commit into itself: M3 refuses the tip.
		return nil, first, nil, nil
	}
	merge, conflicts, err := repo.PresumedMerge(first, head)
	if err != nil || len(conflicts) > 0 {
		return nil, first, conflicts, err
	}
	query.Presumed = merge
	report, err := core.Judge(repo, verifier, query)
	return report, merge, nil, err
}

func (a *approving) run(dir string) (int, error) {
	repo, err := git.Open(dir)
	if err != nil {
		return 0, err
	}
	defer repo.Close()
	a.repo = repo
	var key core.PublicKey
	if !a.only {
		if key, err = a.signer.PublicKey(); err != nil {
			return 0, err
		}
	}
	head, found, err := repo.Ref(a.ref)
	if err != nil {
		return 0, err
	}
	if !found {
		return 0, fmt.Errorf("the repository holds no branch %s%s", a.branch, remoteHint(repo, a.branch, a.ref, "and approve writes the approval onto a branch of this clone: make it with git branch"))
	}
	if a.query.Kept, err = repo.Kept(a.query.Target); err != nil {
		return 0, err
	}
	if a.query.Root == "" && len(a.query.Kept.Roots) == 0 && len(a.query.Kept.Heads) == 0 {
		// approve keeps nothing itself (L7).
		say(a.stderr, "%sT3: no root is named and the clone keeps none; name it with --root, or run synapse verify first\n", a.nothing())
		return exitNotPinned, nil
	}
	report, merge, conflicts, err := a.judge(head)
	if err != nil {
		return 0, err
	}
	if len(conflicts) > 0 {
		return a.refuse("the branch does not merge into the target without a conflict, bring it up to date: %q", conflicts)
	}
	if report == nil && a.ref == a.query.Target {
		return a.refuse("M3: the branch %s is the target itself: name the branch of the change, which is merged into the target", a.branch)
	}
	if report == nil {
		return a.refuse("M3: the tip is the head of the target")
	}
	if report.Verdict == core.Refused {
		for _, reason := range report.Reasons {
			say(a.stderr, "%s%s: %s\n", a.nothing(), reason.Rule, reason.Text)
		}
		return exitStatus(report), nil
	}

	if !report.Judged() {
		return a.refuse("L4: the root of the line is invalid, so no configuration judges the change")
	}

	// Who approves: the principal under which the signers hold the
	// key. A key stands on one line of the signers only (P7). The
	// check alone has no approver.
	if !a.only {
		who := report.Signers(key)
		if len(who) != 1 {
			return a.refuse("the signers that judge the change hold no line with the key %s that signs approvals", key)
		}
		a.approver = who[0]
	}
	plan, err := report.PresumedMerge(a.approver)
	if err != nil {
		return 0, err
	}
	tree, err := a.repo.TreeOf(merge)
	if err != nil {
		return 0, err
	}
	if a.links, a.modules, err = a.repo.Links(tree); err != nil {
		return 0, err
	}
	a.show(plan)
	if len(plan.Refused) > 0 {
		for _, reason := range plan.Refused {
			say(a.stderr, "%s%s: %s\n", a.nothing(), reason.Rule, reason.Text)
		}
		return exitInvalid, nil
	}
	if a.only {
		return a.checkAlone(plan, merge)
	}
	word := "none"
	if a.check {
		word = "pass"
	}
	if why := plan.Nothing(word); why != "" {
		return a.refuse("%s", why)
	}

	// The check of the judging configuration, on the merge result (M5).
	if a.check {
		passed, status, err := a.checked(plan, merge)
		if err != nil || status != 0 {
			return status, err
		}
		if !passed {
			if len(plan.CheckFiles) == 0 {
				return a.refuse("the check failed")
			}
			files := make([]string, len(plan.CheckFiles))
			for i, f := range plan.CheckFiles {
				files[i] = fmt.Sprintf("%q", f.Path)
			}
			return a.refuse("the check failed. It ran with %s of the target, not of the branch: a change of such a file takes effect after its merge", strings.Join(files, ", "))
		}
		// The check wrote to the screen: what is approved, once more.
		say(a.stdout, "\nThe check passed. What you approve:\n")
		a.show(plan)
		say(a.stdout, "check    pass\n")
	} else {
		say(a.stdout, "check    none: it was not run\n")
	}
	if after := plan.After(word); len(after) > 0 {
		say(a.stdout, "missing after this approval:\n")
		for _, reason := range after {
			say(a.stdout, "    %s: %s\n", reason.Rule, reason.Text)
		}
	} else {
		say(a.stdout, "nothing is missing after this approval\n")
	}

	if !a.yes {
		say(a.stderr, "Approve the tip %s for the target %s? Type yes: ", plan.Tip, plan.Target)
		reply, _ := bufio.NewReader(a.stdin).ReadString('\n') // no line is no yes
		if reply != "yes\n" {
			return a.refuse("you did not type yes")
		}
	}
	return a.write(plan, head, word)
}

// checked runs the check and says whether it passed. Where the check
// cannot run on this change, it says why and returns the status the
// run ends with.
func (a *approving) checked(plan *core.PresumedMerge, merge string) (bool, int, error) {
	passed, err := a.runCheck(plan, merge)
	var missing *fileMissing
	if errors.As(err, &missing) {
		status, err := a.refuse("the check names %q, and the commit %s whose configuration judges holds no regular file there; the check does not run with a file of the branch", missing.path, plan.JudgedBy)
		return false, status, err
	}
	var leaves *linkLeaves
	if errors.As(err, &leaves) {
		status, err := a.refuse("the merge result holds the symbolic link %q to %q, which leaves the merge result; the check does not run on it", leaves.path, leaves.to)
		return false, status, err
	}
	return passed, 0, err
}

// checkAlone runs the check of an approval and stops: it asks
// nothing, signs nothing and writes nothing (PDR-0010).
func (a *approving) checkAlone(plan *core.PresumedMerge, merge string) (int, error) {
	passed, status, err := a.checked(plan, merge)
	if err != nil || status != 0 {
		return status, err
	}
	if !passed {
		say(a.stderr, "The check failed; nothing is signed and nothing is written.\n")
		return exitInvalid, nil
	}
	say(a.stdout, "\nThe check passed; nothing is signed and nothing is written. The change:\n")
	a.show(plan)
	say(a.stdout, "check    pass\n")
	if len(plan.Missing) > 0 {
		say(a.stdout, "an approval still has to give:\n")
		for _, reason := range plan.Missing {
			say(a.stdout, "    %s: %s\n", reason.Rule, reason.Text)
		}
	}
	return exitValid, nil
}

// show writes what the person approves.
func (a *approving) show(p *core.PresumedMerge) {
	w := a.stdout
	say(w, "target   %s at %s\n", a.query.Target, p.Target)
	say(w, "root     %s\n", p.Root)
	say(w, "branch   %s\n", a.branch)
	showChange(w, p, a.links, a.modules)
	if a.only {
		return
	}
	say(w, "approver %s\n", p.Approver)
	say(w, "roles    %s\n", strings.Join(p.Roles, ", "))
	if p.FourEyesOnly && len(p.Roles) > 0 {
		say(w, "         the change needs none of them: the approval covers no role and counts for four eyes only,\n")
		say(w, "         and for the check where it says pass\n")
	}
}

// showChange writes the change of a presumed merge and what it needs;
// a path in links is named as the symbolic link it is, and one in
// modules as the submodule it is.
func showChange(w io.Writer, p *core.PresumedMerge, links map[string]string, modules map[string]bool) {
	say(w, "tip      %s\n", p.Tip)
	say(w, "judged   by the configuration of %s\n", p.JudgedBy)
	if p.NotApproval != nil {
		say(w, "note     %s: %s\n", p.NotApproval.Rule, p.NotApproval.Text)
	} else if p.Below != nil {
		say(w, "note     %s: %s\n", p.Below.Rule, p.Below.Text)
	}
	say(w, "paths of the change:\n")
	for _, path := range p.Paths {
		if to, link := links[path]; link {
			say(w, "    %q, a %s to %q\n", path, symbolicLink, to)
			continue
		}
		if modules[path] {
			say(w, "    %q, a %s\n", path, submodule)
			continue
		}
		say(w, "    %q\n", path)
	}
	if p.Above {
		say(w, "the target stands above invalid commits, so the merge is a repair (I2);\n")
		say(w, "entered without approval since %s:\n", p.JudgedBy)
		for _, path := range p.Entered {
			say(w, "    %q\n", path)
		}
	}
	needs := "no role"
	if len(p.Needs) > 0 {
		needs = strings.Join(p.Needs, ", ")
	}
	say(w, "needs    %s\n", needs)
	if p.FourEyes == core.FourEyesRequired {
		say(w, "         and four eyes\n")
	}
}

// runCheck runs the check on the merge result, in a new directory.
func (a *approving) runCheck(p *core.PresumedMerge, merge string) (bool, error) {
	for _, f := range p.CheckFiles {
		if f.Missing {
			return false, &fileMissing{f.Path}
		}
	}
	clone := sha256.Sum256([]byte(a.repo.CommonDir()))
	place, err := checkcmd.NewPlace(a.environ, hex.EncodeToString(clone[:8]))
	if err != nil {
		return false, err
	}
	defer place.Remove()
	tree, err := a.repo.TreeOf(merge)
	if err != nil {
		return false, err
	}
	if err := a.repo.Export(tree, place.Merge); err != nil {
		return false, err
	}
	if err := linksStayInside(place.Merge, a.links); err != nil {
		return false, err
	}
	command, err := place.Command(p.Check, p.CheckFiles)
	if err != nil {
		return false, err
	}
	say(a.stdout, "check    %s\n         on the merge result in %s\n", quoted(p.Check), place.Merge)
	for _, f := range p.CheckFiles {
		say(a.stdout, "         %q is taken from the target, not from the branch\n", f.Path)
	}
	return place.Run(command, a.environ, a.stderr)
}

// quoted shows the words of a command so that each is one word: a
// word with a space, or with nothing in it, is not lost among the others.
func quoted(words []string) string {
	out := make([]string, len(words))
	for i, word := range words {
		out[i] = fmt.Sprintf("%q", word)
	}
	return strings.Join(out, " ")
}

// forShell names a branch for the hint as the shell hands it to Git:
// its full ref name in single quotes. Every branch has this one form,
// so a name that the shell would read otherwise, or that a tag has
// too, needs no rule of its own.
func forShell(branch string) string { return quoteShell("refs/heads/" + branch) }

// quoteShell writes a word in single quotes, as the shell hands it
// on unchanged.
func quoteShell(word string) string {
	return "'" + strings.ReplaceAll(word, "'", `'\''`) + "'"
}

// fileMissing is a word of the check below .synapse that names no
// regular file of the judging commit.
type fileMissing struct{ path string }

func (f *fileMissing) Error() string {
	return fmt.Sprintf("the judging commit holds no regular file %q", f.path)
}

// linkLeaves is a symbolic link of the merge result that points
// outside it.
type linkLeaves struct{ path, to string }

func (l *linkLeaves) Error() string {
	return fmt.Sprintf("the symbolic link %q to %q leaves the merge result", l.path, l.to)
}

// linksStayInside refuses a merge result with a symbolic link that
// leads out of its directory. The check is code of the branch, and
// the sandbox it runs in may follow a link at a path it allows: a
// link to a file of the person would open that file. A link that
// leads somewhere is followed as the system follows it; one that
// leads nowhere must not be absolute and must not go up.
func linksStayInside(dir string, links map[string]string) error {
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return err
	}
	paths := make([]string, 0, len(links))
	for path := range links {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		to := links[path]
		at, err := filepath.EvalSymlinks(filepath.Join(root, filepath.FromSlash(path)))
		if err != nil {
			if filepath.IsAbs(to) {
				return &linkLeaves{path, to}
			}
			for _, part := range strings.Split(to, "/") {
				if part == ".." {
					return &linkLeaves{path, to}
				}
			}
			continue
		}
		if at != root && !strings.HasPrefix(at, root+string(os.PathSeparator)) {
			return &linkLeaves{path, to}
		}
	}
	return nil
}

// write signs the statement, writes the approval and moves the branch
// to it, once the judge takes the approval as one that counts.
func (a *approving) write(p *core.PresumedMerge, head, check string) (int, error) {
	st := p.Statement(check)
	armour, err := a.signer.Sign(core.ApprovalNamespace, st.SignedBytes(p.Root))
	if err != nil {
		return 0, err
	}
	var m strings.Builder
	fmt.Fprintf(&m, "Approve %s\n\nApproves: %s\nTarget: %s\n", st.Approves, st.Approves, st.Target)
	for _, role := range st.Roles {
		fmt.Fprintf(&m, "Role: %s\n", role)
	}
	fmt.Fprintf(&m, "Check: %s\nApprover: %s\n\n%s", st.Check, st.Approver, armour)
	approval, err := a.repo.WriteApproval(head, st.Approver, []byte(m.String()))
	if err != nil {
		return 0, err
	}

	// The judge reads the approval before the branch names it.
	report, _, conflicts, err := a.judge(approval)
	if err != nil {
		return 0, err
	}
	if len(conflicts) > 0 || report == nil || report.Verdict == core.Refused {
		return 0, errors.New("the target moved while the approval was written; nothing is changed")
	}
	after, err := report.PresumedMerge(a.approver)
	if err != nil {
		return 0, err
	}
	if why := after.Counted(approval); why != "" {
		return 0, fmt.Errorf("the approval that was written does not count, and the branch is not changed: %s", why)
	}
	if err := a.repo.MoveBranch(a.ref, approval, head); err != nil {
		return 0, fmt.Errorf("the branch %s moved while the approval was written; nothing is changed: %w", a.branch, err)
	}
	say(a.stdout, "approval %s on %s\n", approval, a.branch)
	if len(after.Missing) == 0 {
		// A clone without a remote has nowhere to push.
		push := ""
		if a.repo.HasRemote() {
			push = "push the branch and "
		}
		say(a.stdout, "the merge goes into the target %s\nnothing is missing: %smerge it with git merge --no-ff %s\n", a.query.Target, push, forShell(a.branch))
		return exitValid, nil
	}
	say(a.stdout, "still missing:\n")
	for _, reason := range after.Missing {
		say(a.stdout, "    %s: %s\n", reason.Rule, reason.Text)
	}
	return exitValid, nil
}
