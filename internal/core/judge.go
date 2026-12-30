package core

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// The verdicts of a run.
const (
	Valid     = "valid"
	Invalid   = "invalid"
	Refused   = "refused"         // L6, L7, T3
	NotPinned = "root not pinned" // T3
	NotOnLine = "not on the line" // L5
	BelowRoot = "below the root"  // L5: a commit of the line that is not judged
)

// Query is what a run of the judge is asked.
type Query struct {
	Target string // the full ref name of the target
	Root   string // the root the caller names, or ""
	Kept   Kept   // what the clone keeps
	Commit string // answer for this commit only (L5), or ""
	Tag    string // answer for the commit this tag names (L5), or ""
	Key    string // list the merges this key took part in (O7), or ""
	// Presumed is a merge of a branch into the head of the target that
	// stands on no ref: the line is judged with it as its head, for
	// approve and check. It is empty where the target itself is judged.
	Presumed string
}

// Kept is what a clone keeps for a target (L7, T3): every value its
// own configuration file holds under the two keys.
type Kept struct {
	Roots []string
	Heads []string
}

// Reason names a rule and says how it was broken.
type Reason struct {
	Rule string `json:"rule"`
	Text string `json:"text"`
}

// Report is the answer of the judge.
type Report struct {
	Target  string   `json:"target"`
	Verdict string   `json:"verdict"`
	Reasons []Reason `json:"reasons,omitempty"` // of a refusal or of "not on the line"
	Root    string   `json:"root,omitempty"`
	// Below is the number of commits of the line below the root. They
	// are not judged and not listed.
	Below int    `json:"below,omitempty"`
	Head  string `json:"head,omitempty"`
	// LastValid is the highest valid commit of the line.
	LastValid string `json:"last_valid,omitempty"`
	// Asked is the commit the verdict is about, where one was named.
	Asked   string         `json:"asked,omitempty"`
	Commits []CommitReport `json:"commits,omitempty"` // the line, the root first
	// Behind says that a refused target is a commit of the kept
	// head's line; LeftOut names the merges a refused line leaves out.
	Behind  bool      `json:"behind,omitempty"`
	LeftOut []LeftOut `json:"left_out,omitempty"`
	// KeyMerges lists the merges the key named in Key took part in.
	Key       string   `json:"key,omitempty"`
	KeyMerges []string `json:"key_merges,omitempty"`
	Notes     []string `json:"notes,omitempty"`

	query Query
	line  []string // from the root up
	index map[string]int
	below map[string]bool // the commits of the line below the root
	// rootless says that the line has no root, and that Root names its
	// lowest commit in the place of one (L2).
	rootless bool
	// judging and above are the configuration that judged the presumed
	// merge and whether it stands above invalid commits.
	judging *Configuration
	above   bool
	// checkFiles are the files that the check of the judging
	// configuration names, as the judging commit holds them.
	checkFiles []CheckFile
}

// LeftOut is a merge of the kept head's line that a refused line does
// not hold.
type LeftOut struct {
	ID                   string `json:"id"`
	ChangesConfiguration bool   `json:"changes_configuration"`
}

// CommitReport is the judgement of one commit on the line.
type CommitReport struct {
	ID      string   `json:"id"`
	Kind    string   `json:"kind"` // root, merge or other
	Valid   bool     `json:"valid"`
	Repair  bool     `json:"repair,omitempty"`
	Reasons []Reason `json:"reasons,omitempty"`
	// JudgedBy is the last valid commit, whose configuration judged.
	JudgedBy string           `json:"judged_by,omitempty"`
	Tip      string           `json:"tip,omitempty"`
	Base     string           `json:"base,omitempty"`
	Paths    []string         `json:"paths,omitempty"`
	Entered  []string         `json:"entered,omitempty"` // of a repair (I2)
	Needs    []string         `json:"needs,omitempty"`   // the roles
	FourEyes string           `json:"four_eyes,omitempty"`
	Approval []ApprovalReport `json:"approvals,omitempty"`
	// NotApproval is the tip where it claims to be an approval and
	// is none (A5).
	NotApproval *Reason `json:"not_approval,omitempty"`
	// ApprovalBelow is the note of a tip that nobody approved and
	// that stands on an approval: a hint for whoever reads check,
	// and no part of the verdict.
	ApprovalBelow *Reason `json:"-"`
}

// ApprovalReport is one approval of a merge.
type ApprovalReport struct {
	ID       string   `json:"id"`
	Approver string   `json:"approver"`
	Roles    []string `json:"roles"`
	Check    string   `json:"check"`
	Target   string   `json:"target"`
	Key      string   `json:"key"`
	Counts   bool     `json:"counts"`
	Reason   *Reason  `json:"reason,omitempty"`

	signed bool
}

// Four eyes, as a report states it.
const (
	FourEyesRequired    = "required"
	FourEyesNotRequired = "not required"
)

type validCommit struct {
	id   string
	tree string
	cfg  *Configuration
}

type judge struct {
	store    *store
	verifier Verifier
	root     string
	index    map[string]int  // commit of the line, from the root up -> its place
	below    map[string]bool // the commits of the line below the root
	// entered holds every ancestor of the commit below the one judged,
	// with the place of the line at which it was first reached: the
	// commits of the line at or above that place reach it, those below
	// do not.
	entered map[string]int
	// tops holds the highest place of the line a commit reaches, -1
	// where it reaches none.
	tops   map[string]int
	last   *validCommit
	broken bool // invalid commits stand above the last valid commit
	// presumed is the merge that stands on no ref, or empty.
	presumed string
}

// Judge judges the whole line of the target from the root up (L5).
func Judge(repo Repository, verifier Verifier, q Query) (*Report, error) {
	if !strings.HasPrefix(q.Target, "refs/heads/") && !strings.HasPrefix(q.Target, "refs/remotes/") {
		return nil, fmt.Errorf("the target is a full ref name, refs/heads/<branch> or refs/remotes/<remote>/<branch>: %q", q.Target)
	}
	rep := &Report{Target: q.Target, Key: q.Key, query: q}
	refuseRun := func(rule, format string, args ...any) (*Report, error) {
		rep.Verdict = Refused
		rep.Reasons = append(rep.Reasons, Reason{rule, fmt.Sprintf(format, args...)})
		return rep, nil
	}
	if why, err := repo.Refused(); err != nil {
		return nil, err
	} else if why != "" {
		return refuseRun("L6", "%s", why)
	}
	s, err := newStore(repo)
	if err != nil {
		return nil, err
	}
	// What is asked for has its one form: a short id or a key written
	// another way would get an answer that reads like a verdict.
	for _, named := range []struct{ what, id string }{{"the root", q.Root}, {"the commit", q.Commit}} {
		if named.id != "" && (len(named.id) != s.idLength || !isHex(named.id)) {
			return nil, fmt.Errorf("%s is named by its full id: %q", named.what, named.id)
		}
	}
	if q.Key != "" {
		signers, err := ParseSigners([]byte("key " + q.Key + "\n"))
		if err != nil || len(signers) != 1 || len(strings.Split(q.Key, " ")) != 2 {
			return nil, fmt.Errorf("the key is named as in the signers, \"<type> <base64>\" without a comment: %q", q.Key)
		}
	}
	head, found, err := repo.Ref(q.Target)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf("the repository holds no ref %s", q.Target)
	}
	// A presumed merge stands on the head of the target, which is what
	// a refusal names.
	target := head
	if q.Presumed != "" {
		c, err := s.commit(q.Presumed)
		if err != nil {
			return nil, err
		}
		if len(c.Parents) != 2 || c.Parents[0] != head {
			return nil, fmt.Errorf("the presumed merge %s is no merge into the head %s of %s", q.Presumed, head, q.Target)
		}
		head = q.Presumed
	}
	line, err := s.lineOf(head)
	if err != nil {
		return nil, err
	}
	// L2: the root is the lowest commit of the line whose configuration
	// is accepted, and what lies below it is not judged. A line without
	// such a commit has no root: its lowest commit is held to L2 and
	// fails it.
	// T3 comes first: a line that does not hold the named or kept root
	// is refused whatever its own root is, and is not searched for one.
	// So whoever can push a commit neither turns the refusal into a run
	// that could not judge nor makes the run pay for a line of theirs.
	how, pinned := s.pinned(q)
	if pinned != "" && !among(line, pinned) {
		return refuseRun("T3", "%s", s.lacksRoot(target, how, pinned))
	}
	rooted, err := s.rootOf(line, verifier)
	if err != nil {
		return nil, err
	}
	at := rooted.at
	rootless := at < 0
	if rootless {
		at = 0
		// A line without a root has no root to compare with: its lowest
		// commit is held to L2 in the place of one.
		if pinned != "" && pinned != line[0] {
			return refuseRun("T3", "the line has no root, since no commit of it holds a configuration that is accepted, and the %s commit %s is one of its commits", how, pinned)
		}
	} else if rooted.passed > 0 {
		rep.Note("below the root, %d of the commits hold %s and no configuration that is accepted; they are history. The highest, %s, holds a configuration that %s refuses: %s",
			rooted.passed, RuleFilePath, rooted.highest, rooted.why.Rule, rooted.why.Text)
	}
	rep.below = make(map[string]bool, at)
	for _, id := range line[:at] {
		rep.below[id] = true
	}
	line = line[at:]
	rep.line, rep.Head, rep.Root, rep.Below = line, head, line[0], at
	rep.rootless = rootless
	rep.index = make(map[string]int, len(line))
	for i, id := range line {
		rep.index[id] = i
	}

	// T3: the root is named or kept. Neither chooses the root: the run
	// found it from the line and compares.
	if q.Root != "" {
		if q.Root != rep.Root {
			return refuseRun("T3", "%s", s.otherRoot(rep, "named", q.Root))
		}
	} else if len(q.Kept.Roots) > 0 {
		keptRoot, err := s.keptValue(q.Kept.Roots)
		if err != nil {
			return refuseRun("T3", "the kept root is %v", err)
		}
		if keptRoot != rep.Root {
			return refuseRun("T3", "%s", s.otherRoot(rep, "kept", keptRoot))
		}
	}
	// L7: a kept head belongs to a kept root, and the line holds it.
	if len(q.Kept.Roots) == 0 && len(q.Kept.Heads) > 0 {
		return refuseRun("L7", "the clone keeps a head and no root")
	}
	if rep.headKept() && len(q.Kept.Heads) > 0 {
		keptHead, err := s.keptValue(q.Kept.Heads)
		if err != nil {
			return refuseRun("L7", "the kept head is %v", err)
		}
		if _, held := rep.index[keptHead]; !held {
			if err := s.leftOut(rep, keptHead); err != nil {
				return nil, err
			}
			// The way on, for whoever set the target back on purpose.
			way := fmt.Sprintf("where the target was set back on purpose, remove the kept head with git config --local --unset synapse.%s.head (docs/verify.md)", q.Target)
			if rep.Behind {
				return refuseRun("L7", "the target is behind: its head %s is a commit of the line of the kept head %s; %s", head, keptHead, way)
			}
			return refuseRun("L7", "the line does not hold the kept head %s; %s", keptHead, way)
		}
	}

	j := &judge{store: s, verifier: verifier, root: rep.Root, index: rep.index, below: rep.below, entered: map[string]int{}, tops: map[string]int{}, presumed: q.Presumed}
	for i, id := range line {
		c, err := s.commit(id)
		if err != nil {
			return nil, err
		}
		if id == q.Presumed && j.last != nil {
			rep.judging, rep.above = j.last.cfg, j.broken
			if rep.checkFiles, err = s.checkFiles(j.last.tree, j.last.cfg.Check); err != nil {
				return nil, err
			}
		}
		var cr CommitReport
		switch {
		case i == 0 && rootless:
			cr = j.noRoot(c, rooted)
		case i == 0:
			cr, err = j.judgeRoot(c)
		default:
			cr, err = j.judgeCommit(c, i)
		}
		if err != nil {
			return nil, err
		}
		if cr.Valid {
			rep.LastValid = id
		}
		rep.Commits = append(rep.Commits, cr)
		if err := j.reached(c, i); err != nil {
			return nil, err
		}
	}
	rep.Verdict = Invalid
	if rep.Commits[len(line)-1].Valid {
		rep.Verdict = Valid
	}
	if q.Key != "" {
		for _, cr := range rep.Commits {
			for _, a := range cr.Approval {
				if a.signed && a.Key == q.Key {
					rep.KeyMerges = append(rep.KeyMerges, cr.ID)
					break
				}
			}
		}
	}
	if q.Commit != "" || q.Tag != "" {
		if err := s.asked(rep, repo); err != nil {
			return nil, err
		}
	}
	return rep, nil
}

// headKept says whether this run reads and writes the kept head: not
// where a named root is another than the kept one (L7).
func (r *Report) headKept() bool {
	if r.query.Root == "" {
		return len(r.query.Kept.Roots) > 0
	}
	return len(r.query.Kept.Roots) == 1 && r.query.Kept.Roots[0] == r.query.Root
}

// Keep says what the run writes into the clone, given what the clone
// keeps at the moment of writing, read again under the lock of the
// configuration file (L7, T3). It returns false where nothing is to
// be written.
func (r *Report) Keep(now Kept) (Kept, bool) {
	if r.Verdict != Valid && r.Verdict != Invalid {
		return now, false
	}
	next := Kept{Roots: now.Roots, Heads: now.Heads}
	write := false
	if r.query.Root == "" {
		switch {
		case len(now.Roots) == 0 && len(now.Heads) == 0:
			if len(r.Commits) == 0 || !r.Commits[0].Valid {
				return now, false
			}
			next.Roots = []string{r.Root}
			write = true
		case len(now.Roots) != 1 || now.Roots[0] != r.Root:
			return now, false
		}
	} else if len(now.Roots) != 1 || now.Roots[0] != r.query.Root {
		return now, false
	}
	if r.LastValid == "" {
		return next, write
	}
	switch {
	case len(now.Heads) == 0:
		next.Heads = []string{r.LastValid}
		write = true
	case len(now.Heads) == 1:
		// Only upwards: the new head's line holds the kept one.
		kept, held := r.index[now.Heads[0]]
		if held && kept < r.index[r.LastValid] {
			next.Heads = []string{r.LastValid}
			write = true
		}
	}
	return next, write
}

// WantsRoot says whether the run has to keep the root to be pinned:
// no root was named and the clone kept none (T3).
func (r *Report) WantsRoot() bool {
	return r.query.Root == "" && len(r.query.Kept.Roots) == 0 && (r.Verdict == Valid || r.Verdict == Invalid)
}

// NothingKept records that the clone's configuration could not be
// written. A valid line whose root is neither named nor kept is "root
// not pinned" (T3).
func (r *Report) NothingKept(why string) {
	r.Notes = append(r.Notes, "nothing is kept in this clone: "+why)
	if r.WantsRoot() && r.Verdict == Valid {
		r.Verdict = NotPinned
		r.Reasons = append(r.Reasons, Reason{"T3", "no root is named and none can be kept"})
	}
}

// Note adds a remark to the report.
func (r *Report) Note(format string, args ...any) {
	r.Notes = append(r.Notes, fmt.Sprintf(format, args...))
}

// lineOf returns the line of a head: the chain of first parents down
// to a commit without parents, the lowest first (section 1).
func (s *store) lineOf(head string) ([]string, error) {
	var line []string
	for id := head; ; {
		c, err := s.commit(id)
		if err != nil {
			return nil, err
		}
		line = append(line, id)
		if len(c.Parents) == 0 {
			break
		}
		id = c.Parents[0]
	}
	for i, k := 0, len(line)-1; i < k; i, k = i+1, k-1 {
		line[i], line[k] = line[k], line[i]
	}
	return line, nil
}

// rooting is where a line has its root, and what was passed over on
// the way up to it.
type rooting struct {
	at int // the place of the root on the line, or -1
	// passed counts the commits below the root that hold the rule file
	// and no accepted configuration; highest is the highest of them,
	// and why says what refuses its configuration.
	passed  int
	highest string
	why     *Refusal
}

// standing is how a tree stands to the search for the root.
type standing struct {
	refusal *Refusal // what refuses its configuration, or nil
	newer   string   // the format its rule file states, where this synapse does not know it
	// unclear says which of the two entries is a directory whose
	// object is no tree: a reader that takes the object without the
	// mode finds a file there.
	unclear string
}

// rootOf finds the root of a line: the lowest commit whose
// configuration is accepted (L2, P5, P7). A commit below it that
// holds the rule file and no accepted configuration is history, like
// one that holds none.
//
// Two things end the run without a verdict, since another reader
// could find another root. A commit that is passed over is read in
// one way: it has no header that another reader takes for a parent,
// and no tree on the way to the rule file that readers do not read
// alike (L6). And a rule file that states a format above the one this
// synapse knows is never passed over: a newer synapse may accept it.
func (s *store) rootOf(line []string, verifier Verifier) (rooting, error) {
	found := rooting{at: -1}
	for i, id := range line {
		c, err := s.commit(id)
		if err != nil {
			return found, err
		}
		holds, unclear, err := s.holdsRuleFile(c.Tree)
		if err != nil {
			return found, fmt.Errorf("the commit %s of the line: %w", id, err)
		}
		what := "holds no rule file"
		if holds {
			st, err := s.standingOf(c.Tree, verifier)
			switch {
			case err != nil:
				return found, fmt.Errorf("the commit %s of the line: %w", id, err)
			case st.newer != "":
				return found, fmt.Errorf("the commit %s of the line holds a rule file that states the format %s in its first line, and this synapse knows the format %d: a newer synapse is needed, which may take that commit for the root", id, st.newer, RuleFileFormat)
			case st.refusal == nil:
				found.at = i
				return found, nil
			}
			found.passed++
			found.highest, found.why = id, st.refusal
			if unclear == "" {
				unclear = st.unclear
			}
			what = "holds no configuration that is accepted"
		}
		switch {
		case c.Odd != "":
			return found, fmt.Errorf("the commit %s of the line %s and cannot be read in one way: %s; another reader could find another root", id, what, c.Odd)
		case unclear != "":
			return found, fmt.Errorf("the commit %s of the line %s for this reader, and %s; another reader could find another root", id, what, unclear)
		}
	}
	return found, nil
}

// standingOf says how a tree that holds the rule file stands to the
// search for the root. A line holds the same two files in many
// commits, so the answer is kept for the two entries.
func (s *store) standingOf(tree string, verifier Verifier) (standing, error) {
	var st standing
	var key strings.Builder
	paths := []string{RuleFilePath, SignersPath}
	var entries [2]Entry
	for i, path := range paths {
		e, _, err := s.entryAt(tree, path)
		if err != nil {
			return st, err
		}
		entries[i] = e
		key.WriteString(e.Mode + " " + e.ID + "\n")
	}
	if st, ok := s.standings[key.String()]; ok {
		return st, nil
	}
	rule := entries[0]
	for i, e := range entries {
		if !e.Directory() || st.unclear != "" {
			continue
		}
		if _, problem, err := s.readTree(e.ID); err != nil {
			return st, err
		} else if problem != "" {
			st.unclear = fmt.Sprintf("its entry %s is a directory whose object %s", paths[i], problem)
		}
	}
	if rule.Regular() {
		kind, data, held, err := s.repo.Object(rule.ID)
		if err != nil {
			return st, err
		}
		if !held {
			return st, fmt.Errorf("the repository lacks the object %s", rule.ID)
		}
		if kind == "blob" {
			st.newer = newerFormat(data)
		}
	}
	if st.newer == "" {
		_, err := s.accepted(tree, verifier)
		if err != nil && !errors.As(err, &st.refusal) {
			return st, err
		}
	}
	s.standings[key.String()] = st
	return st, nil
}

// accepted reads the configuration a tree holds and refuses a key of
// the signers under which no signature can verify (P7).
func (s *store) accepted(tree string, verifier Verifier) (*Configuration, error) {
	cfg, err := s.configuration(tree)
	if err != nil {
		return nil, err
	}
	for _, signer := range cfg.Signers {
		if !verifier.Usable(signer.Key) {
			return nil, refuse("P7", "no signature can verify under the key %s of %s", signer.Key, signer.Principal)
		}
	}
	return cfg, nil
}

// holdsRuleFile says whether a tree holds an entry at the path of the
// rule file, whatever the entry is, and what makes a tree on the way
// there unclear: it fails the strict checks of Git or is no tree.
func (s *store) holdsRuleFile(tree string) (holds bool, unclear string, err error) {
	if found, ok := s.held[tree]; ok {
		return found.holds, found.unclear, nil
	}
	defer func() {
		if err == nil {
			s.held[tree] = heldRuleFile{holds, unclear}
		}
	}()
	names := strings.Split(RuleFilePath, "/")
	current := Entry{Mode: modeDirectory, ID: tree}
	for depth, name := range names {
		// The top tree of a commit below the root is read once and not
		// kept: a long history has as many of them as commits.
		read := s.readTree
		if _, kept := s.trees[current.ID]; depth == 0 && !kept {
			read = s.parseTree
		}
		entries, problem, err := read(current.ID)
		if err != nil {
			return false, "", err
		}
		if problem != "" && unclear == "" {
			unclear = fmt.Sprintf("the tree of %q %s", strings.Join(names[:depth], "/"), problem)
		}
		found := false
		for _, e := range entries {
			if e.Name == name {
				current, found = e.Entry, true
				break
			}
		}
		if !found {
			return false, unclear, nil
		}
		if depth < len(names)-1 && !current.Directory() {
			return false, unclear, nil
		}
	}
	return true, unclear, nil
}

// pinned returns the root that is named or kept, and which of the two
// it is. A kept value that has not its form is left to the comparison
// of T3.
func (s *store) pinned(q Query) (how, root string) {
	if q.Root != "" {
		return "named", q.Root
	}
	if len(q.Kept.Roots) > 0 {
		if kept, err := s.keptValue(q.Kept.Roots); err == nil {
			return "kept", kept
		}
	}
	return "", ""
}

// otherRoot says how a named or kept commit of the line stands to the
// root of the line, which is another commit (T3).
func (s *store) otherRoot(rep *Report, how, other string) string {
	if rep.below[other] {
		return fmt.Sprintf("the %s commit %s lies below the root %s of the line", how, other, rep.Root)
	}
	return fmt.Sprintf("the %s commit %s lies above the root %s of the line, and no commit above the root takes its place", how, other, rep.Root)
}

// among says whether a list of ids holds an id.
func among(ids []string, id string) bool {
	for _, held := range ids {
		if held == id {
			return true
		}
	}
	return false
}

// lacksRoot says how a line stands to a named or kept root that is
// none of its commits (T3).
func (s *store) lacksRoot(head, how, other string) string {
	// A target that was set back to a commit of the history below the
	// root it had.
	if kind, _, found, err := s.repo.Object(other); err == nil && found && kind == "commit" {
		if otherLine, err := s.lineOf(other); err == nil && among(otherLine, head) {
			return fmt.Sprintf("the target is behind the %s root %s: its head %s is a commit of the history below that root", how, other, head)
		}
	}
	if how == "kept" {
		return fmt.Sprintf("the line does not hold the root %s that the clone keeps: it stands on another root", other)
	}
	return fmt.Sprintf("the line does not hold the named root %s: it stands on another root", other)
}

// keptValue holds a kept root or head to its form: one value, the
// full id of a commit the repository holds (L7).
func (s *store) keptValue(values []string) (string, error) {
	if len(values) != 1 {
		return "", errors.New("kept with several values")
	}
	id := values[0]
	if len(id) != s.idLength || !isHex(id) {
		return "", fmt.Errorf("no full id: %q", id)
	}
	kind, _, found, err := s.repo.Object(id)
	if err != nil {
		return "", fmt.Errorf("unreadable: %w", err)
	}
	if !found || kind != "commit" {
		return "", fmt.Errorf("no commit of this repository: %s", id)
	}
	return id, nil
}

// leftOut says how a refused line stands to the kept head (L7).
func (s *store) leftOut(rep *Report, keptHead string) error {
	keptLine, err := s.lineOf(keptHead)
	if err != nil {
		return err
	}
	// The merges left out are those above the root.
	root := 0
	for i, id := range keptLine {
		if id == rep.Root {
			root = i
		}
	}
	for i, id := range keptLine {
		if id == rep.Head {
			rep.Behind = true
		}
		if _, held := rep.index[id]; held || i <= root {
			continue
		}
		c, err := s.commit(id)
		if err != nil {
			return err
		}
		below, err := s.commit(c.Parents[0])
		if err != nil {
			return err
		}
		changes := false
		for _, path := range []string{RuleFilePath, SignersPath} {
			a, hasA, err := s.entryAt(below.Tree, path)
			if err != nil {
				return err
			}
			b, hasB, err := s.entryAt(c.Tree, path)
			if err != nil {
				return err
			}
			if hasA != hasB || a != b {
				changes = true
			}
		}
		rep.LeftOut = append(rep.LeftOut, LeftOut{ID: id, ChangesConfiguration: changes})
	}
	if rep.Behind {
		rep.LeftOut = nil
	}
	return nil
}

// asked answers for one commit or for the commit a tag names (L5).
func (s *store) asked(rep *Report, repo Repository) error {
	id := rep.query.Commit
	if rep.query.Tag != "" {
		if !strings.HasPrefix(rep.query.Tag, "refs/tags/") {
			return fmt.Errorf("a tag is named by its full ref name, refs/tags/<tag>: %q", rep.query.Tag)
		}
		named, found, err := repo.Ref(rep.query.Tag)
		if err != nil {
			return err
		}
		if !found {
			return fmt.Errorf("the repository holds no ref %s", rep.query.Tag)
		}
		// stated is the type that the tag above states of the object.
		stated := ""
		for id = named; ; {
			kind, data, found, err := repo.Object(id)
			if err != nil {
				return err
			}
			if !found {
				return fmt.Errorf("the repository lacks the object %s", id)
			}
			if stated != "" && stated != kind {
				// Git refuses such a tag, and another reader could follow it.
				return fmt.Errorf("the tag %s states that %s is a %s, and it is a %s", rep.query.Tag, id, stated, kind)
			}
			if kind == "commit" {
				break
			}
			// Git reads the object in the first line of a tag and its
			// type in the second.
			lines := strings.SplitN(string(data), "\n", 3)
			next, ok := strings.CutPrefix(lines[0], "object ")
			if kind != "tag" || !ok || !isHex(next) {
				return fmt.Errorf("the tag %s names no commit", rep.query.Tag)
			}
			if len(lines) < 2 || !strings.HasPrefix(lines[1], "type ") || lines[1] == "type " {
				return fmt.Errorf("the tag %s states no type of the object %s it names", rep.query.Tag, next)
			}
			// Git reads the name of a tag in its third line and no tag
			// without it.
			if len(lines) < 3 || !strings.HasPrefix(lines[2], "tag ") {
				return fmt.Errorf("the tag %s does not state its name in its third line, and Git reads no tag", rep.query.Tag)
			}
			id, stated = next, strings.TrimPrefix(lines[1], "type ")
		}
	}
	rep.Asked = id
	i, held := rep.index[id]
	if rep.below[id] {
		rep.Verdict = BelowRoot
		rep.Reasons = append(rep.Reasons, Reason{"L5", fmt.Sprintf("the commit %s lies below the root %s of %s and is not judged", id, rep.Root, rep.Target)})
		return nil
	}
	if !held {
		rep.Verdict = NotOnLine
		rep.Reasons = append(rep.Reasons, Reason{"L5", fmt.Sprintf("the commit %s is not on the line of %s", id, rep.Target)})
		return nil
	}
	rep.Verdict = Invalid
	if rep.Commits[i].Valid {
		rep.Verdict = Valid
	}
	return nil
}

// reached adds a judged commit of the line and all its ancestors to
// the commits that the next one's first parent reaches. What was not
// reached before entered at this place.
func (j *judge) reached(c *Commit, place int) error {
	j.entered[c.ID] = place
	stack := append([]string(nil), c.Parents...)
	for len(stack) > 0 {
		id := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if _, ok := j.entered[id]; ok {
			continue
		}
		j.entered[id] = place
		p, err := j.store.commit(id)
		if err != nil {
			return err
		}
		stack = append(stack, p.Parents...)
	}
	return nil
}

// top returns the highest place of the line a commit reaches, itself
// counted: its own place on the line, else the highest of its
// parents, else -1.
func (j *judge) top(id string) (int, error) {
	stack := []string{id}
	for len(stack) > 0 {
		at := stack[len(stack)-1]
		if _, ok := j.tops[at]; ok {
			stack = stack[:len(stack)-1]
			continue
		}
		if place, on := j.index[at]; on {
			j.tops[at] = place
			continue
		}
		c, err := j.store.commit(at)
		if err != nil {
			return 0, err
		}
		t, ready := -1, true
		for _, p := range c.Parents {
			pt, ok := j.tops[p]
			if !ok {
				stack = append(stack, p)
				ready = false
			} else if pt > t {
				t = pt
			}
		}
		if ready {
			j.tops[at] = t
		}
	}
	return j.tops[id], nil
}

// configuration reads the configuration a tree holds, as the search
// for the root accepts it.
func (j *judge) configuration(tree string) (*Configuration, error) {
	return j.store.accepted(tree, j.verifier)
}

// noRoot reports the lowest commit of a line on which no commit holds
// a configuration that is accepted (L2).
func (j *judge) noRoot(c *Commit, found rooting) CommitReport {
	j.broken = true
	text := "no commit of the line holds " + RuleFilePath + ", so the line has no root"
	if found.passed > 0 {
		text = fmt.Sprintf("no commit of the line holds a configuration that is accepted, so the line has no root: %d of its commits hold %s, and the highest, %s, holds a configuration that %s refuses: %s",
			found.passed, RuleFilePath, found.highest, found.why.Rule, found.why.Text)
	}
	return CommitReport{ID: c.ID, Kind: "root", Reasons: []Reason{{"L2", text}}}
}

// judgeRoot holds the root to L2.
func (j *judge) judgeRoot(c *Commit) (CommitReport, error) {
	cr := CommitReport{ID: c.ID, Kind: "root"}
	if c.Odd != "" {
		cr.Reasons = append(cr.Reasons, Reason{"L6", "the root cannot be read in one way: " + c.Odd})
	}
	if len(c.Parents) > 1 {
		// Such a commit can leave the root out of its line and hold
		// every commit of the target (ADR-0007).
		cr.Reasons = append(cr.Reasons, Reason{"L2", fmt.Sprintf("the lowest commit of the line with a configuration that is accepted has %d parents, and a root has at most one", len(c.Parents))})
	}
	cfg, err := j.configuration(c.Tree)
	var refusal *Refusal
	switch {
	case errors.As(err, &refusal):
		cr.Reasons = append(cr.Reasons, Reason{"L2", "the root holds a configuration that " + refusal.Rule + " refuses: " + refusal.Text})
	case err != nil:
		return cr, err
	}
	if text, err := j.store.oddTree(c.Tree); err != nil {
		return cr, err
	} else if text != "" {
		cr.Reasons = append(cr.Reasons, Reason{"L2", "the root holds a tree that P8 refuses: " + text})
	}
	if len(cr.Reasons) == 0 {
		cr.Valid = true
		j.last = &validCommit{id: c.ID, tree: c.Tree, cfg: cfg}
	} else {
		j.broken = true
	}
	return cr, nil
}

// judgeCommit judges a commit of the line above the root.
func (j *judge) judgeCommit(c *Commit, place int) (CommitReport, error) {
	cr := CommitReport{ID: c.ID, Kind: "merge"}
	invalid := func(rule, format string, args ...any) {
		cr.Reasons = append(cr.Reasons, Reason{rule, fmt.Sprintf(format, args...)})
	}
	if c.Odd != "" {
		// Git and another reader could take different commits for its
		// tree and its parents.
		cr.Kind = "other"
		invalid("L6", "the commit cannot be read in one way: %s", c.Odd)
		j.broken = true
		return cr, nil
	}
	if len(c.Parents) != 2 {
		cr.Kind = "other"
		parents := fmt.Sprintf("%d parents", len(c.Parents))
		if len(c.Parents) == 1 {
			parents = "1 parent"
		}
		invalid("L1", "a commit on the line with %s is no merge", parents)
		j.broken = true
		return cr, nil
	}
	if j.last == nil {
		invalid("L4", "the root is invalid, so no commit above it is valid")
		return cr, nil
	}
	cfg := j.last.cfg
	cr.JudgedBy = j.last.id
	first, err := j.store.commit(c.Parents[0])
	if err != nil {
		return cr, err
	}

	// P8, and the configuration the merge brings (P5).
	if text, err := j.store.oddTree(c.Tree); err != nil {
		return cr, err
	} else if text != "" {
		invalid("P8", "%s", text)
	}
	brought, err := j.configuration(c.Tree)
	var refusal *Refusal
	switch {
	case errors.As(err, &refusal):
		invalid(refusal.Rule, "the merge brings a refused configuration: %s", refusal.Text)
	case err != nil:
		return cr, err
	}

	// W1: the approvals and the tip.
	tip, found, err := j.walk(c.Parents[1], &cr)
	if err != nil {
		return cr, err
	}
	cr.Tip = tip.ID
	if tip.Odd != "" {
		invalid("L6", "the tip cannot be read in one way: %s", tip.Odd)
	}
	// P8 of the trees the change is read from: where readers disagree
	// about their leaves, the approver saw another change.
	merge := c.Tree
	unclear := func(what string, c *Commit) error {
		if c.Tree == merge {
			return nil // P8 names the tree of the merge above
		}
		text, err := j.store.unclearTree(c.Tree)
		if err == nil && text != "" {
			invalid("P8", "the %s holds a tree that readers do not read alike: %s", what, text)
		}
		return err
	}
	if err := unclear("tip", tip); err != nil {
		return cr, err
	}

	// M3: the base, the paths and the merge result.
	var paths map[string]Change
	base, noBase, err := j.base(tip.ID)
	if err != nil {
		return cr, err
	}
	if noBase != "" {
		invalid("M3", "%s", noBase)
	} else {
		cr.Base = base.ID
		if err := unclear("base", base); err != nil {
			return cr, err
		}
		if paths, err = j.store.diff(base.Tree, tip.Tree); err != nil {
			return cr, err
		}
		cr.Paths = sortedPaths(paths)
		if why, err := j.mergeResult(c, first, base, tip, paths); err != nil {
			return cr, err
		} else if why != "" {
			invalid("M3", "%s", why)
		}
	}

	// The approvals that count (section 5).
	for i := range found {
		a := &found[i]
		if err := j.judgeApproval(a, cfg, tip, first, base, place, paths); err != nil {
			return cr, err
		}
		cr.Approval = append(cr.Approval, a.report)
	}

	needs := map[string]bool{}
	for path := range paths {
		for _, role := range cfg.RolesOf(path) {
			needs[role] = true
		}
	}
	cr.FourEyes = FourEyesNotRequired
	if len(cfg.People()) >= 2 {
		cr.FourEyes = FourEyesRequired
	}
	cr.Needs = sortedSet(needs)
	if noBase == "" {
		// M4, M5 and F2 need the paths of the change.
		cr.Reasons = append(cr.Reasons, coverage(cr.Approval, needs, cr.FourEyes)...)
	}

	// A presumed merge that is invalid so far is held to I2 as well:
	// what it would need as a repair is what approve and check name.
	already := len(cr.Reasons) > 0
	if j.broken && (!already || c.ID == j.presumed && noBase == "") {
		// I2: above invalid commits, only a repair is valid.
		entered, err := j.store.diff(j.last.tree, first.Tree)
		if err != nil {
			return cr, err
		}
		cr.Entered = sortedPaths(entered)
		for path := range entered {
			for _, role := range cfg.RolesOf(path) {
				needs[role] = true
			}
		}
		cr.Needs = sortedSet(needs)
		attempt := false
		for i := range cr.Approval {
			a := &cr.Approval[i]
			if !a.Counts {
				continue
			}
			if a.Target != first.ID {
				a.Counts = false
				a.Reason = &Reason{"I2", "the approval does not name the first parent of the repair as its target"}
				continue
			}
			attempt = true
		}
		missing := coverage(cr.Approval, needs, cr.FourEyes)
		switch {
		case already:
			// Invalid by the rules above; nothing is added.
		case len(missing) > 0:
			invalid("L4", "the commit stands above invalid commits and does not repair them")
			if attempt {
				var texts []string
				for _, m := range missing {
					texts = append(texts, m.Text)
				}
				invalid("I2", "the repair is not approved for all that entered since %s: %s", j.last.id, strings.Join(texts, "; "))
			}
		default:
			cr.Repair = true
		}
	}

	if len(cr.Reasons) == 0 {
		cr.Valid = true
		j.last = &validCommit{id: c.ID, tree: c.Tree, cfg: brought}
		j.broken = false
	} else {
		j.broken = true
	}
	return cr, nil
}

// coverage holds the approvals that count to M4, M5 and F2.
func coverage(approvals []ApprovalReport, needs map[string]bool, fourEyes string) []Reason {
	var reasons []Reason
	covered := map[string]bool{}
	people := map[string]bool{}
	pass := false
	for _, a := range approvals {
		if !a.Counts {
			continue
		}
		people[a.Approver] = true
		if a.Check == "pass" {
			pass = true
		}
		for _, role := range a.Roles {
			covered[role] = true
		}
	}
	var missing []string
	for role := range needs {
		if !covered[role] {
			missing = append(missing, role)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		reasons = append(reasons, Reason{"M4", "no approval that counts covers the role " + strings.Join(missing, ", ")})
	}
	if !pass {
		reasons = append(reasons, Reason{"M5", "no approval that counts carries Check: pass"})
	}
	if fourEyes == FourEyesRequired && len(people) < 2 {
		reasons = append(reasons, Reason{"F2", fmt.Sprintf("four eyes: the approvals that count come from %d of 2 people", len(people))})
	}
	return reasons
}

func sortedSet(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for s := range set {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

type foundApproval struct {
	commit    *Commit
	statement Statement
	signature Signature
	report    ApprovalReport
}

// walk goes down from the second parent of a merge: every commit in
// the form of an approval is taken as one, the first that is not is
// the tip (W1).
func (j *judge) walk(from string, cr *CommitReport) (*Commit, []foundApproval, error) {
	var found []foundApproval
	for id := from; ; {
		c, err := j.store.commit(id)
		if err != nil {
			return nil, nil, err
		}
		message, err := j.store.message(id)
		if err != nil {
			return nil, nil, err
		}
		st, sig, why, err := j.approvalForm(c, message)
		if err != nil {
			return nil, nil, err
		}
		if why != nil {
			if strings.HasPrefix(string(message), "Approve ") {
				cr.NotApproval = &Reason{why.Rule, fmt.Sprintf("the commit %s is no approval and so itself the tip: %s", c.ID, why.Text)}
			}
			if len(found) == 0 && cr.NotApproval == nil {
				if cr.ApprovalBelow, err = j.approvalBelow(c); err != nil {
					return nil, nil, err
				}
			}
			return c, found, nil
		}
		found = append(found, foundApproval{commit: c, statement: st, signature: sig, report: ApprovalReport{
			ID: c.ID, Approver: st.Approver, Roles: st.Roles, Check: st.Check, Target: st.Target, Key: sig.Key.String(),
		}})
		id = c.Parents[0]
	}
}

// approvalBelow notes a tip without an approval whose first parent
// has the form of an approval: commits were added after somebody
// approved, and the approval names the commit it stands on, below
// the tip (W1).
func (j *judge) approvalBelow(tip *Commit) (*Reason, error) {
	if len(tip.Parents) == 0 {
		return nil, nil
	}
	parent, err := j.store.commit(tip.Parents[0])
	if err != nil {
		return nil, err
	}
	message, err := j.store.message(parent.ID)
	if err != nil {
		return nil, err
	}
	st, _, why, err := j.approvalForm(parent, message)
	if err != nil || why != nil {
		return nil, err
	}
	// The approval approves the commit it stands on: the first below
	// it that has not the form of an approval. One that names another
	// commit approved nothing here.
	below := parent
	for {
		if below, err = j.store.commit(below.Parents[0]); err != nil {
			return nil, err
		}
		if message, err = j.store.message(below.ID); err != nil {
			return nil, err
		}
		if _, _, why, err := j.approvalForm(below, message); err != nil {
			return nil, err
		} else if why != nil {
			break
		}
	}
	if st.Approves != below.ID {
		return nil, nil
	}
	return &Reason{"W1", fmt.Sprintf("the commit %s below the tip is an approval of %s, a commit below the tip %s: what was committed after it is not approved; approve the tip", parent.ID, below.ID, tip.ID)}, nil
}

// approvalForm says whether a commit has the form of an approval (A1,
// A2), and if not, by which rule.
func (j *judge) approvalForm(c *Commit, message []byte) (Statement, Signature, *Refusal, error) {
	var st Statement
	var sig Signature
	if len(c.Parents) != 1 || !c.hasApprovalHeaders() {
		return st, sig, notApproval("A1", "it has not exactly the headers tree, parent, author and committer"), nil
	}
	parent, err := j.store.commit(c.Parents[0])
	if err != nil {
		return st, sig, nil, err
	}
	if parent.Tree != c.Tree {
		return st, sig, notApproval("A1", "its tree is not the tree of its parent"), nil
	}
	st, sig, err = ParseApproval(message, j.store.idLength)
	var refusal *Refusal
	if errors.As(err, &refusal) {
		return st, sig, refusal, nil
	}
	raw, err := j.store.object(c.ID, "commit")
	if err != nil {
		return st, sig, nil, err
	}
	if problem, err := j.store.repo.Strict("commit", raw); err != nil {
		return st, sig, nil, err
	} else if problem != "" {
		return st, sig, notApproval("A1", "the commit fails the strict checks of Git: %s", problem), nil
	}
	return st, sig, nil, nil
}

// judgeApproval says whether an approval counts (section 5).
func (j *judge) judgeApproval(a *foundApproval, cfg *Configuration, tip, first, base *Commit, place int, paths map[string]Change) error {
	fail := func(rule, format string, args ...any) error {
		a.report.Reason = &Reason{rule, fmt.Sprintf(format, args...)}
		return nil
	}
	st := a.statement
	ok, err := j.verifier.Verify(a.signature, st.SignedBytes(j.root))
	if err != nil {
		return err
	}
	a.report.signed = ok
	if st.Approves != tip.ID {
		return fail("W1", "the approval names %s and the tip is %s", st.Approves, tip.ID)
	}
	var signer *Signer
	for i := range cfg.Signers {
		if cfg.Signers[i].Principal == st.Approver && cfg.Signers[i].Key.Equal(a.signature.Key) {
			signer = &cfg.Signers[i]
		}
	}
	switch {
	case signer == nil:
		return fail("A3", "the signers of %s hold no line of %s with the key of the signature", j.last.id, st.Approver)
	case !signer.SignsApprovals():
		return fail("A3", "the key of the signature does not sign approvals")
	case !ok:
		return fail("A3", "the signature does not verify over the statement on the root %s", j.root)
	case a.signature.Key.SecurityKey() && !a.signature.UserPresent():
		return fail("A3", "the signature does not state that the user was present")
	}
	for _, role := range st.Roles {
		if !cfg.Holds(st.Approver, role) {
			return fail("A4", "%s does not hold the role %s", st.Approver, role)
		}
	}
	at, held := j.index[st.Target]
	if j.below[st.Target] {
		return fail("M1", "the target %s lies below the root, where no commit is judged", st.Target)
	}
	if !held || at > place-1 {
		return fail("M1", "the target %s is no commit of the line at or below the first parent", st.Target)
	}
	if base == nil {
		return fail("M3", "the change has no paths to hold the approval to")
	}
	// The change that was approved is the change from this base. Where
	// the target of the approval does not reach the base, the approver
	// was shown a change from another one, with other paths [O32].
	if j.entered[base.ID] > at {
		return fail("M2", "the base %s of the change is no ancestor of the target of the approval: the change was another one when it was approved", base.ID)
	}
	target, err := j.store.commit(st.Target)
	if err != nil {
		return err
	}
	since, err := j.store.diff(target.Tree, first.Tree)
	if err != nil {
		return err
	}
	for _, path := range sortedPaths(paths) {
		if _, differs := since[path]; differs {
			return fail("M2", "the path %q differs between the target of the approval and the first parent", path)
		}
	}
	a.report.Counts = true
	return nil
}

// base returns the one merge base of a tip and the first parent, whose
// ancestors are j.entered, or says why M3 refuses.
func (j *judge) base(tip string) (*Commit, string, error) {
	if _, ok := j.entered[tip]; ok {
		return nil, "the tip is an ancestor of the first parent", nil
	}
	var candidates []string
	seen := map[string]bool{tip: true}
	stack := []string{tip}
	for len(stack) > 0 {
		id := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if _, ok := j.entered[id]; ok {
			candidates = append(candidates, id)
			continue
		}
		c, err := j.store.commit(id)
		if err != nil {
			return nil, "", err
		}
		for _, p := range c.Parents {
			if !seen[p] {
				seen[p] = true
				stack = append(stack, p)
			}
		}
	}
	if len(candidates) > 1 {
		var err error
		if candidates, err = j.highest(candidates); err != nil {
			return nil, "", err
		}
	}
	switch len(candidates) {
	case 0:
		return nil, "the tip and the first parent have no merge base", nil
	case 1:
		c, err := j.store.commit(candidates[0])
		return c, "", err
	}
	return nil, "the tip and the first parent have more than one merge base", nil
}

// highest returns the candidates that no other candidate reaches. All
// of them are ancestors of the first parent. A candidate on the line
// is decided by the places kept for every commit; only among the
// candidates off the line a walk decides.
func (j *judge) highest(candidates []string) ([]string, error) {
	// The highest place of the line a candidate reaches, how many
	// reach it, and the highest candidate on the line.
	high, many, onLine := -1, 0, -1
	for _, id := range candidates {
		t, err := j.top(id)
		if err != nil {
			return nil, err
		}
		switch {
		case t > high:
			high, many = t, 1
		case t == high:
			many++
		}
		if place, on := j.index[id]; on && place > onLine {
			onLine = place
		}
	}
	below := map[string]bool{}
	var off []string // the candidates off the line that no candidate on it reaches
	for _, id := range candidates {
		if place, on := j.index[id]; on {
			// Another candidate reaches the line at or above its place.
			below[id] = high > place || many > 1
		} else if j.entered[id] <= onLine {
			below[id] = true
		} else {
			off = append(off, id)
		}
	}
	if len(off) > 1 {
		// The walk goes no lower than the lowest of them, since a commit
		// reaches only commits of a lower generation, and not below a
		// commit that entered before the earliest of them, since such a
		// commit reaches none of them. A commit of the line reaches
		// those that entered at or below its place.
		target := map[string]bool{}
		lowest, earliest, line := -1, -1, -1
		for _, id := range off {
			target[id] = true
			g, err := j.store.generation(id)
			if err != nil {
				return nil, err
			}
			if lowest < 0 || g < lowest {
				lowest = g
			}
			if e := j.entered[id]; earliest < 0 || e < earliest {
				earliest = e
			}
		}
		walked := map[string]bool{}
		var stack []string
		for _, from := range off {
			c, err := j.store.commit(from)
			if err != nil {
				return nil, err
			}
			stack = append(stack[:0], c.Parents...)
			for len(stack) > 0 {
				id := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				if walked[id] {
					continue
				}
				walked[id] = true
				if target[id] {
					below[id] = true
				}
				if place, on := j.index[id]; on {
					if place > line {
						line = place
					}
					continue
				}
				if j.entered[id] < earliest {
					continue
				}
				if g, err := j.store.generation(id); err != nil {
					return nil, err
				} else if g <= lowest {
					continue
				}
				p, err := j.store.commit(id)
				if err != nil {
					return nil, err
				}
				stack = append(stack, p.Parents...)
			}
		}
		for _, id := range off {
			if j.entered[id] <= line {
				below[id] = true
			}
		}
	}
	var bases []string
	for _, id := range candidates {
		if !below[id] {
			bases = append(bases, id)
		}
	}
	return bases, nil
}

// mergeResult holds a merge to the last three points of M3 and
// returns what breaks them, or an empty string.
func (j *judge) mergeResult(merge, first, base, tip *Commit, paths map[string]Change) (string, error) {
	s := j.store
	theirs, err := s.diff(base.Tree, first.Tree)
	if err != nil {
		return "", err
	}
	above := map[string]bool{} // every directory above a path the first parent changed
	for path := range theirs {
		for dir := parentOf(path); dir != ""; dir = parentOf(dir) {
			above[dir] = true
		}
	}
	for _, path := range sortedPaths(paths) {
		if _, both := theirs[path]; both || above[path] {
			return fmt.Sprintf("the path %q or a path below it differs between the base and the first parent as well", path), nil
		}
		for dir := parentOf(path); dir != ""; dir = parentOf(dir) {
			if _, both := theirs[dir]; both {
				return fmt.Sprintf("the path %q lies below %q, which differs between the base and the first parent", path, dir), nil
			}
		}
	}
	// No side adds a leaf below a directory the other side emptied.
	emptied := func(added map[string]Change, other string) (string, error) {
		for _, path := range sortedPaths(added) {
			if c := added[path]; c.Old != nil || c.New == nil {
				continue
			}
			for dir := parentOf(path); dir != ""; dir = parentOf(dir) {
				was, found, err := s.entryAt(base.Tree, dir)
				if err != nil {
					return "", err
				}
				if !found || !was.Directory() {
					continue
				}
				now, found, err := s.entryAt(other, dir)
				if err != nil {
					return "", err
				}
				if !found || !now.Directory() {
					return fmt.Sprintf("the leaf %q is added below the directory %q, which the other side emptied", path, dir), nil
				}
			}
		}
		return "", nil
	}
	if why, err := emptied(paths, first.Tree); err != nil || why != "" {
		return why, err
	}
	if why, err := emptied(theirs, tip.Tree); err != nil || why != "" {
		return why, err
	}
	// The tree of the merge is the first parent's with the change.
	got, err := s.diff(first.Tree, merge.Tree)
	if err != nil {
		return "", err
	}
	for _, path := range sortedPaths(got) {
		if _, ours := paths[path]; !ours {
			return fmt.Sprintf("the merge changes %q, which is no path of the change", path), nil
		}
	}
	for _, path := range sortedPaths(paths) {
		want, have := paths[path], got[path]
		if !sameEntry(want.Old, have.Old) || !sameEntry(want.New, have.New) {
			return fmt.Sprintf("the merge does not hold %q as the tip does", path), nil
		}
	}
	return "", nil
}

func sameEntry(a, b *Entry) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// parentOf returns the directory above a path, "" at the top.
func parentOf(path string) string {
	i := strings.LastIndexByte(path, '/')
	if i < 0 {
		return ""
	}
	return path[:i]
}
