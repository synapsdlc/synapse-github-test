package core

import (
	"errors"
	"sort"
)

// PresumedMerge is what a person approves when they approve a branch now: the
// presumed merge of the branch into the target, as the judge sees it
// (PDR-0004).
type PresumedMerge struct {
	Root     string // of the line
	Target   string // the head of the target, the first parent
	Tip      string
	JudgedBy string // the last valid commit, whose configuration judges
	Paths    []string
	// Above says that the merge stands above invalid commits and has to
	// repair them; Entered are the paths that entered without approval
	// since the last valid commit (I2).
	Above    bool
	Entered  []string
	Needs    []string // the roles of the paths
	FourEyes string
	Check    []string // the check of the judging configuration (M5)
	// CheckFiles are the words of the check that the target gives.
	CheckFiles []CheckFile
	// Refused are the rules the change breaks whoever approves it.
	Refused []Reason
	// NotApproval is the tip where it claims to be an approval (A5).
	NotApproval *Reason
	// Below is the note of a tip without an approval that stands on
	// one (W1).
	Below *Reason
	// Missing is what the approvals that count leave open (M4, M5, F2).
	Missing []Reason
	// Approvals are the approvals on the branch, counting or not.
	Approvals []ApprovalReport
	// Valid says that the merge, made now, is valid.
	Valid bool

	Approver string
	Holds    []string // every role of the approver
	// Roles are the roles the approval names: those the change needs
	// and the approver holds, or all the approver holds where they
	// hold none of these (O11).
	Roles []string
	// FourEyesOnly says that the change needs none of the roles.
	FourEyesOnly bool
}

// CheckFile is a word of the check that names a file below the
// directory of the configuration, such as the settings of a sandbox.
// The check gets that file as the judging commit holds it and not as
// the branch brings it (M5): the branch does not write the limits of
// its own check.
type CheckFile struct {
	Word int // its place in the command
	// Before is what stands before the path in the word: nothing, or
	// an option with its =.
	Before string
	// Path is the path from the top in its plain spelling, whatever
	// spelling the word has.
	Path       string
	Executable bool
	Content    []byte
	// Missing says that the judging commit holds no regular file and
	// no directory at the path.
	Missing bool
	// Directory says that the judging commit holds a directory at the
	// path; Inside are its regular files, at any depth.
	Directory bool
	Inside    []Inside
}

// Inside is a regular file of a directory that the target gives to
// the check, by its path from that directory.
type Inside struct {
	Path       string
	Executable bool
	Content    []byte
}

// inside returns the regular files of a tree at any depth. A link
// or a submodule is left out: the check finds nothing under its
// name.
func (s *store) inside(tree, prefix string) ([]Inside, error) {
	entries, err := s.tree(tree)
	if err != nil {
		return nil, err
	}
	var files []Inside
	for _, e := range entries {
		switch {
		case e.Directory():
			deeper, err := s.inside(e.ID, prefix+e.Name+"/")
			if err != nil {
				return nil, err
			}
			files = append(files, deeper...)
		case e.Regular():
			content, err := s.object(e.ID, "blob")
			if err != nil {
				return nil, err
			}
			files = append(files, Inside{Path: prefix + e.Name, Executable: e.Mode == "100755", Content: content})
		}
	}
	return files, nil
}

// checkFiles finds the words of a check that lead below the
// directory of the configuration or to that directory itself, read as paths from the top: in
// every spelling, and after the = of an option. Another word is
// never a file, whatever the tree holds under its name: the program
// of the check, or an argument such as the goal of make, stays the
// word it is.
func (s *store) checkFiles(tree string, check []string) ([]CheckFile, error) {
	var files []CheckFile
	for i, word := range check {
		before, plain, below := configurationPath(word)
		if !below {
			continue
		}
		e, found, err := s.entryAt(tree, plain)
		if err != nil {
			return nil, err
		}
		if found && e.Directory() {
			inside, err := s.inside(e.ID, "")
			if err != nil {
				return nil, err
			}
			files = append(files, CheckFile{Word: i, Before: before, Path: plain, Directory: true, Inside: inside})
			continue
		}
		if !found || !e.Regular() {
			// The word would name a file of the merge result, which
			// the branch fills: the check must not run with it.
			files = append(files, CheckFile{Word: i, Before: before, Path: plain, Missing: true})
			continue
		}
		content, err := s.object(e.ID, "blob")
		if err != nil {
			return nil, err
		}
		files = append(files, CheckFile{Word: i, Before: before, Path: plain, Executable: e.Mode == "100755", Content: content})
	}
	return files, nil
}

// Signers returns the principals under which the judging
// configuration of the presumed merge holds the key as one that signs
// approvals (A3).
func (r *Report) Signers(key PublicKey) []string {
	if r.judging == nil {
		return nil
	}
	seen := map[string]bool{}
	for _, s := range r.judging.Signers {
		if s.Key.Equal(key) && s.SignsApprovals() {
			seen[s.Principal] = true
		}
	}
	return sortedSet(seen)
}

// Judged says whether a configuration judges the presumed merge: the
// line below it has a valid commit.
func (r *Report) Judged() bool { return r.judging != nil }

// Rootless says that the line has no root: no commit of it holds a
// configuration that is accepted, and Root names its lowest commit,
// which fails L2 in the place of a root.
func (r *Report) Rootless() bool { return r.rootless }

// PresumedMerge says what an approval of the presumed merge by the approver
// holds. The report is one of a run with Query.Presumed.
func (r *Report) PresumedMerge(approver string) (*PresumedMerge, error) {
	if r.query.Presumed == "" || len(r.Commits) < 2 {
		return nil, errors.New("the report judges no presumed merge")
	}
	if r.judging == nil {
		return nil, errors.New("the line has no valid commit, so no configuration judges the change")
	}
	cr := r.Commits[len(r.Commits)-1]
	p := &PresumedMerge{
		Root: r.Root, Target: r.line[len(r.line)-2], Tip: cr.Tip, JudgedBy: cr.JudgedBy,
		Paths: cr.Paths, Above: r.above, Entered: cr.Entered, Needs: cr.Needs, FourEyes: cr.FourEyes,
		Check: r.judging.Check, CheckFiles: r.checkFiles, NotApproval: cr.NotApproval, Below: cr.ApprovalBelow, Approver: approver, Approvals: cr.Approval, Valid: cr.Valid,
	}
	for _, reason := range cr.Reasons {
		switch reason.Rule {
		case "M4", "M5", "F2", "L4", "I2":
			// What approvals give.
		default:
			p.Refused = append(p.Refused, reason)
		}
	}
	p.Missing = p.missing(nil)
	needs := map[string]bool{}
	for _, role := range p.Needs {
		needs[role] = true
	}
	for _, role := range r.judging.RoleNames() {
		if !r.judging.Holds(approver, role) {
			continue
		}
		p.Holds = append(p.Holds, role)
		if needs[role] {
			p.Roles = append(p.Roles, role)
		}
	}
	if len(p.Roles) == 0 {
		p.Roles, p.FourEyesOnly = p.Holds, true
	}
	sort.Strings(p.Roles)
	return p, nil
}

// missing holds the approvals that count, and one more where it is
// given, to M4, M5 and F2 over everything the merge needs.
func (p *PresumedMerge) missing(more *ApprovalReport) []Reason {
	approvals := p.Approvals
	if more != nil {
		approvals = append(append([]ApprovalReport(nil), approvals...), *more)
	}
	needs := map[string]bool{}
	for _, role := range p.Needs {
		needs[role] = true
	}
	return coverage(approvals, needs, p.FourEyes)
}

// Statement is what the approval states, with the check as given:
// pass or none.
func (p *PresumedMerge) Statement(check string) Statement {
	return Statement{Approves: p.Tip, Target: p.Target, Roles: p.Roles, Check: check, Approver: p.Approver}
}

// After returns what stays open once the approval is written.
func (p *PresumedMerge) After(check string) []Reason {
	return p.missing(&ApprovalReport{Approver: p.Approver, Roles: p.Roles, Check: check, Target: p.Target, Counts: true})
}

// Nothing says why the approver has nothing to give, or returns an
// empty string: they hold no role, or the approval would leave open
// exactly what is open now.
func (p *PresumedMerge) Nothing(check string) string {
	if len(p.Holds) == 0 {
		return p.Approver + " holds no role"
	}
	before, after := p.Missing, p.After(check)
	if len(before) != len(after) {
		return ""
	}
	for i := range before {
		if before[i] != after[i] {
			return ""
		}
	}
	return "nothing is missing that " + p.Approver + " could give"
}

// Counted says why the approval with this id does not count in the
// presumed merge, or returns an empty string where it does.
func (p *PresumedMerge) Counted(id string) string {
	for _, a := range p.Approvals {
		if a.ID != id {
			continue
		}
		if a.Counts {
			return ""
		}
		return a.Reason.Rule + ": " + a.Reason.Text
	}
	if p.NotApproval != nil {
		return p.NotApproval.Rule + ": " + p.NotApproval.Text
	}
	return "the judge does not read it as an approval"
}
