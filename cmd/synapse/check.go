package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strings"

	"javafreedom.org/synapsdlc/internal/adapter/git"
	"javafreedom.org/synapsdlc/internal/core"
)

const checkUsage = `
check:

  synapse check [options] <branch>

Judges the merge of a branch into the target as it would be made now,
and names what is missing: roles, a passing check, four eyes, an
approval whose target is stale (PDR-0006). It runs no code and writes
no ref. The branch is a branch of the clone by its name, a full ref
name below refs/heads/ or refs/remotes/, or the full id of a commit.

  -C <dir>        judge in the repository in <dir>
  --target <ref>  the target, refs/heads/main where not named
  --root <id>     refuse a line that does not stand on this root
  --tree <id>     the tree that the merge commit is to hold; where it
                  is not the tree of the presumed merge, the merge
                  would be invalid (M3)
  --json          write the answer as JSON

Exit status: 0 the merge would be valid, 1 it would be invalid, 2 the
command could not judge, 3 refused by the kept root or head. Where the
line is refused or its root is invalid, no merge was judged and the
answer is refused.
`

// The verdicts of check.
const (
	wouldValid   = "would be valid"
	wouldInvalid = "would be invalid"
	noMerge      = "does not merge"
	// refusedRun: the kept root or head, the named root or L6 refuses
	// the line, or its root is invalid (L4): no merge was judged.
	refusedRun = "refused"
)

// checked is the answer of check.
type checked struct {
	Target    string   `json:"target"`
	At        string   `json:"at,omitempty"` // the head of the target
	Root      string   `json:"root,omitempty"`
	Branch    string   `json:"branch"`
	Head      string   `json:"head"`
	Verdict   string   `json:"verdict"`
	Conflicts []string `json:"conflicts,omitempty"`
	Tip       string   `json:"tip,omitempty"`
	JudgedBy  string   `json:"judged_by,omitempty"`
	Paths     []string `json:"paths,omitempty"`
	// Tree is the tree of the presumed merge: the tree that a merge
	// commit has to hold to be valid (M3).
	Tree string `json:"tree,omitempty"`
	// Kinds names the paths of the change that the merge result holds
	// as a symbolic link or as a submodule.
	Kinds []kind `json:"kinds,omitempty"`
	// Repair says that the target stands above invalid commits;
	// Entered are the paths that entered without approval (I2).
	Repair    bool                  `json:"repair,omitempty"`
	Entered   []string              `json:"entered,omitempty"`
	Needs     []string              `json:"needs,omitempty"`
	FourEyes  string                `json:"four_eyes,omitempty"`
	Approvals []core.ApprovalReport `json:"approvals,omitempty"`
	// Note is the tip where it claims to be an approval and is none
	// (A1): it makes no merge invalid.
	Note *core.Reason `json:"note,omitempty"`
	// Missing is what approvals can give (M4, M5, F2); Refused is what
	// makes the merge invalid whoever approves.
	Missing []core.Reason `json:"missing,omitempty"`
	Refused []core.Reason `json:"refused,omitempty"`

	change  *core.PresumedMerge
	links   map[string]string
	modules map[string]bool
}

// kind is a path that is no plain file, and what a link points to.
type kind struct {
	Path string  `json:"path"`
	Kind string  `json:"kind"`
	To   *string `json:"to,omitempty"`
}

// The kinds of a path that check and approve name.
const (
	symbolicLink = "symbolic link"
	submodule    = "submodule"
)

// check judges the presumed merge of a branch.
func (s *session) check(args []string) int {
	flags := flag.NewFlagSet("check", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	dir := flags.String("C", ".", "")
	target := flags.String("target", "refs/heads/main", "")
	root := flags.String("root", "", "")
	asJSON := flags.Bool("json", false, "")
	tree := flags.String("tree", "", "")
	named := false
	switch err := flags.Parse(args); {
	case err != nil:
		return s.wrongUse("check", "%v", err)
	case flags.NArg() != 1:
		return s.wrongUse("check", "exactly one branch is named, not %d", flags.NArg())
	}
	flags.Visit(func(f *flag.Flag) { named = named || f.Name == "tree" })
	if named && (len(*tree) < 40 || strings.Trim(*tree, "0123456789abcdef") != "") {
		return s.wrongUse("check", "--tree names a tree by its full id, not %q", *tree)
	}
	answer, status, err := checkBranch(*dir, core.Query{Target: *target, Root: *root}, flags.Arg(0))
	if err == nil && named {
		status, err = answer.holds(*dir, *tree, status)
	}
	if err != nil {
		say(s.stderr, "synapse check: %v\n", err)
		return exitError
	}
	if *asJSON {
		out, err := json.MarshalIndent(answer, "", "  ")
		if err != nil {
			say(s.stderr, "synapse check: %v\n", err)
			return exitError
		}
		say(s.stdout, "%s\n", out)
	} else {
		answer.write(s.stdout)
	}
	return status
}

func checkBranch(dir string, query core.Query, branch string) (*checked, int, error) {
	repo, err := git.Open(dir)
	if err != nil {
		return nil, 0, err
	}
	defer repo.Close()
	head, err := headOf(repo, branch)
	if err != nil {
		return nil, 0, err
	}
	// check reads what the clone keeps and never writes it (L7).
	if query.Kept, err = repo.Kept(query.Target); err != nil {
		return nil, 0, err
	}
	answer := &checked{Target: query.Target, Branch: branch, Head: head}
	report, at, conflicts, err := presume(repo, query, head)
	if err != nil {
		return nil, 0, err
	}
	if len(conflicts) > 0 {
		answer.At, answer.Verdict, answer.Conflicts = at, noMerge, conflicts
		return answer, exitInvalid, nil
	}
	answer.Verdict = wouldInvalid
	if report == nil {
		answer.At = at
		answer.Refused = []core.Reason{{Rule: "M3", Text: "the tip is the head of the target"}}
		return answer, exitInvalid, nil
	}
	if !report.Rootless() {
		answer.Root = report.Root
	}
	if report.Verdict == core.Refused {
		answer.Verdict, answer.Refused = refusedRun, report.Reasons
		return answer, exitStatus(report), nil
	}
	if !report.Judged() {
		answer.Verdict = refusedRun
		answer.Refused = []core.Reason{{Rule: "L4", Text: "the root of the line is invalid, so no configuration judges the change"}}
		if report.Rootless() {
			// The lowest commit says why the line has no root (L2).
			answer.Refused = append(answer.Refused, report.Commits[0].Reasons...)
		}
		return answer, exitInvalid, nil
	}
	p, err := report.PresumedMerge("")
	if err != nil {
		return nil, 0, err
	}
	// A line that was judged has a presumed merge: at names it.
	tree, err := repo.TreeOf(at)
	if err != nil {
		return nil, 0, err
	}
	if answer.links, answer.modules, err = repo.Links(tree); err != nil {
		return nil, 0, err
	}
	answer.change = p
	for _, path := range p.Paths {
		if to, link := answer.links[path]; link {
			answer.Kinds = append(answer.Kinds, kind{Path: path, Kind: symbolicLink, To: &to})
		} else if answer.modules[path] {
			answer.Kinds = append(answer.Kinds, kind{Path: path, Kind: submodule})
		}
	}
	answer.At, answer.Tip, answer.JudgedBy, answer.Paths = p.Target, p.Tip, p.JudgedBy, p.Paths
	answer.Tree = tree
	answer.Repair, answer.Entered, answer.Needs, answer.FourEyes = p.Above, p.Entered, p.Needs, p.FourEyes
	answer.Approvals, answer.Missing, answer.Refused = p.Approvals, p.Missing, p.Refused
	answer.Note = p.NotApproval
	if answer.Note == nil {
		answer.Note = p.Below
	}
	if p.Valid {
		answer.Verdict = wouldValid
		return answer, exitValid, nil
	}
	return answer, exitInvalid, nil
}

// holds compares the tree that a merge commit is to hold with the
// tree of the presumed merge. Where they differ, the merge would be
// invalid whoever approves (M3). A run that judged no merge stays as
// it is.
func (c *checked) holds(dir, tree string, status int) (int, error) {
	repo, err := git.Open(dir)
	if err != nil {
		return 0, err
	}
	defer repo.Close()
	if kind, _, found, err := repo.Object(tree); err != nil {
		return 0, err
	} else if !found || kind != "tree" {
		return 0, fmt.Errorf("the repository holds no tree %s", tree)
	}
	if c.Tree == "" || c.Tree == tree {
		return status, nil
	}
	c.Verdict = wouldInvalid
	c.Refused = append(c.Refused, core.Reason{Rule: "M3", Text: fmt.Sprintf("the merge is to hold the tree %s, and the presumed merge holds the tree %s: what Git is about to commit is not the merge of the tip into the target, as after an option such as -s ours or -X theirs", tree, c.Tree)})
	return exitInvalid, nil
}

// headOf reads the commit a person or a job names: a full ref name,
// the full id of a commit, or the name of a branch of the clone.
func headOf(repo *git.Repository, name string) (string, error) {
	n, err := repo.IDLength()
	if err != nil {
		return "", err
	}
	if len(name) == n && strings.Trim(name, "0123456789abcdef") == "" {
		kind, _, found, err := repo.Object(name)
		if err != nil {
			return "", err
		}
		if !found || kind != "commit" {
			return "", fmt.Errorf("the repository holds no commit %s", name)
		}
		return name, nil
	}
	ref := name
	switch {
	case !strings.HasPrefix(name, "refs/"):
		ref = "refs/heads/" + name
	case !strings.HasPrefix(name, "refs/heads/") && !strings.HasPrefix(name, "refs/remotes/"):
		return "", fmt.Errorf("a full ref name of a branch starts with refs/heads/ or refs/remotes/: %q", name)
	}
	head, found, err := repo.Ref(ref)
	if err != nil {
		return "", err
	}
	if !found {
		return "", fmt.Errorf("the repository holds no ref %s%s", ref, remoteHint(repo, name, ref, ""))
	}
	return head, nil
}

// remoteHint says, of a name that is no branch of the clone, which
// branches of remotes have it, and what the command does with them.
func remoteHint(repo *git.Repository, name, ref, then string) string {
	if !strings.HasPrefix(ref, "refs/heads/") {
		return ""
	}
	remote, err := repo.RemoteBranches(name)
	if err != nil || len(remote) == 0 {
		return ""
	}
	if then == "" {
		return "; a remote holds a branch of that name, which is named by its full ref: " + strings.Join(remote, " or ")
	}
	// The branch gets its own name, without that of the remote.
	_, branch, _ := strings.Cut(strings.TrimPrefix(remote[0], "refs/remotes/"), "/")
	return "; a remote holds a branch of that name, " + strings.Join(remote, " or ") + ", " + then + " " + quoteShell(branch) + " " + quoteShell(remote[0])
}

func (c *checked) write(w io.Writer) {
	say(w, "target   %s", c.Target)
	if c.At != "" {
		say(w, " at %s", c.At)
	}
	say(w, "\n")
	if c.Root != "" {
		say(w, "root     %s\n", c.Root)
	}
	say(w, "branch   %s at %s\n", c.Branch, c.Head)
	if len(c.Conflicts) > 0 {
		say(w, "the branch does not merge into the target without a conflict:\n")
		for _, path := range c.Conflicts {
			say(w, "    %q\n", path)
		}
	}
	if c.change != nil {
		showChange(w, c.change, c.links, c.modules)
		if len(c.Approvals) > 0 {
			say(w, "approvals:\n")
		}
		for _, a := range c.Approvals {
			state := "counts"
			if !a.Counts {
				state = fmt.Sprintf("does not count: %s: %s", a.Reason.Rule, a.Reason.Text)
			}
			say(w, "    %s of %s for %s, check %s: %s\n", a.ID, a.Approver, strings.Join(a.Roles, ", "), a.Check, state)
		}
	}
	switch {
	case len(c.Refused) > 0 && c.Verdict == refusedRun:
		say(w, "refused:\n")
	case len(c.Refused) > 0:
		say(w, "refused, whoever approves:\n")
	}
	for _, reason := range c.Refused {
		say(w, "    %s: %s\n", reason.Rule, reason.Text)
	}
	if len(c.Missing) > 0 {
		say(w, "missing:\n")
	}
	for _, reason := range c.Missing {
		say(w, "    %s: %s\n", reason.Rule, reason.Text)
	}
	say(w, "%s: %s\n", c.Branch, c.Verdict)
}
