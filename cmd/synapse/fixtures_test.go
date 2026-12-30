package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"

	"javafreedom.org/synapsdlc/internal/adapter/sshsig"
	"javafreedom.org/synapsdlc/internal/core"
	"javafreedom.org/synapsdlc/internal/fixture"
)

// A fixture is a history that proves one rule (ADR-0005). Its name
// starts with the rule; a failing fixture is one in which verify
// names that rule.
type fixtureCase struct {
	name  string
	fails bool
	run   func(t *testing.T) *outcome
}

func (f fixtureCase) rule() string { return strings.SplitN(f.name, "_", 2)[0] }

func passing(name string, run func(t *testing.T) *outcome) fixtureCase {
	return fixtureCase{name: name, run: run}
}

func failing(name string, run func(t *testing.T) *outcome) fixtureCase {
	return fixtureCase{name: name, fails: true, run: run}
}

// TestFixtures judges every fixture history. Each signature that
// reaches the verifier is verified by ssh-keygen as well, and the two
// have to agree (ADR-0004).
func TestFixtures(t *testing.T) {
	both := &bothVerifiers{dir: t.TempDir()}
	verifier = both
	defer func() { verifier = sshsig.Verifier{} }()
	t.Run("histories", func(t *testing.T) {
		for _, f := range fixtures() {
			t.Run(f.name, func(t *testing.T) {
				t.Parallel()
				o := f.run(t)
				o.finish(f.rule(), f.fails)
			})
		}
	})
	if both.calls == 0 {
		t.Error("no signature reached the verifier")
	}
	for _, d := range both.differences {
		t.Error(d)
	}
}

// TestEveryRuleHasItsFixtures holds the fixtures to the three lists of
// section 10 of docs/rules.md (O23).
func TestEveryRuleHasItsFixtures(t *testing.T) {
	page, err := os.ReadFile(filepath.Join("..", "..", "docs", "rules.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(page)
	section := text[strings.Index(text, "\n## 10. "):]
	list := func(title string) map[string]bool {
		start := strings.Index(section, "- **"+title+":**")
		if start < 0 {
			t.Fatalf("section 10 has no list %q", title)
		}
		rest := strings.ReplaceAll(section[start+len("- **"+title+":**"):], "\n", " ")
		rest = rest[:strings.Index(rest, ".")]
		rules := map[string]bool{}
		for _, rule := range regexp.MustCompile(`\b[A-Z][0-9]+\b`).FindAllString(rest, -1) {
			rules[rule] = true
		}
		return rules
	}
	none, passOnly, passAndFail := list("No fixture"), list("A passing fixture only"), list("A passing and a failing fixture")

	// Every rule of the page stands in exactly one list.
	for _, m := range regexp.MustCompile(`(?m)^- \*\*([A-Z][0-9]+)\.\*\*`).FindAllStringSubmatch(text, -1) {
		n := 0
		for _, l := range []map[string]bool{none, passOnly, passAndFail} {
			if l[m[1]] {
				n++
			}
		}
		if n != 1 {
			t.Errorf("the rule %s stands in %d lists of section 10", m[1], n)
		}
	}

	passes, fails := map[string]bool{}, map[string]bool{}
	for _, f := range fixtures() {
		rule := f.rule()
		if !passOnly[rule] && !passAndFail[rule] {
			t.Errorf("the fixture %s names the rule %s, which section 10 gives no fixture", f.name, rule)
		}
		if f.fails {
			fails[rule] = true
			if !passAndFail[rule] {
				t.Errorf("the fixture %s fails for %s, which section 10 gives no failing fixture", f.name, rule)
			}
		} else {
			passes[rule] = true
		}
	}
	var missing []string
	for rule := range passOnly {
		if !passes[rule] {
			missing = append(missing, rule+" has no passing fixture")
		}
	}
	for rule := range passAndFail {
		if !passes[rule] {
			missing = append(missing, rule+" has no passing fixture")
		}
		if !fails[rule] {
			missing = append(missing, rule+" has no failing fixture")
		}
	}
	sort.Strings(missing)
	for _, m := range missing {
		t.Error(m)
	}
}

// bothVerifiers verifies with the adapter and with ssh-keygen.
type bothVerifiers struct {
	dir         string
	mu          sync.Mutex
	calls       int
	differences []string
}

func (b *bothVerifiers) Verify(sig core.Signature, signed []byte) (bool, error) {
	ours, err := sshsig.Verifier{}.Verify(sig, signed)
	if err != nil {
		return ours, err
	}
	b.mu.Lock()
	b.calls++
	b.mu.Unlock()
	f, err := os.CreateTemp(b.dir, "sig")
	if err != nil {
		return ours, err
	}
	file := f.Name()
	defer func() { _ = os.Remove(file) }() // the directory of the test goes anyway
	if _, err := f.Write(sig.Armour); err != nil {
		return ours, err
	}
	if err := f.Close(); err != nil {
		return ours, err
	}
	//nolint:gosec // G204: ssh-keygen with a file of the test.
	cmd := exec.Command("ssh-keygen", "-Y", "check-novalidate", "-n", sig.Namespace, "-s", file)
	cmd.Stdin = bytes.NewReader(signed)
	out, err := cmd.CombinedOutput()
	theirs := err == nil
	if ours != theirs {
		b.mu.Lock()
		b.differences = append(b.differences, "the adapter says "+boolText(ours)+" and ssh-keygen "+boolText(theirs)+": "+strings.TrimSpace(string(out)))
		b.mu.Unlock()
	}
	return ours, nil
}

func boolText(b bool) string {
	if b {
		return "verified"
	}
	return "not verified"
}

// --- the world of a fixture ---

// world is a repository with two people and a root.
type world struct {
	*fixture.Repo
	t     *testing.T
	alice *fixture.Person
	bob   *fixture.Person
	cfg   fixture.Config
	root  string
}

func newWorld(t *testing.T) *world { return newWorldIn(t, "sha1") }

func newWorldIn(t *testing.T, format string) *world {
	w := &world{Repo: fixture.NewFormat(t, format), t: t}
	w.alice = w.Person("alice@example.org")
	w.bob = w.Person("bob@example.org")
	return w
}

// one is the configuration in which alice alone holds the role
// maintainer.
func (w *world) one() fixture.Config {
	return fixture.Config{Roles: map[string][]string{"maintainer": {w.alice.Name}}, People: []*fixture.Person{w.alice}}
}

// two is the configuration in which alice and bob hold the role
// maintainer.
func (w *world) two() fixture.Config {
	return fixture.Config{
		Roles:  map[string][]string{"maintainer": {w.alice.Name, w.bob.Name}},
		People: []*fixture.Person{w.alice, w.bob},
	}
}

// found writes the root with a configuration and a few files.
func (w *world) found(cfg fixture.Config, more ...fixture.Edit) string {
	w.t.Helper()
	w.cfg = cfg
	edits := append(cfg.Edits(), fixture.File("README.md", "read me\n"), fixture.File("docs/guide.md", "the guide\n"))
	w.root = w.Root(append(edits, more...)...)
	return w.root
}

// solo is a world whose root names alice alone.
func solo(t *testing.T) *world {
	w := newWorld(t)
	w.found(w.one())
	return w
}

// pair is a world whose root names alice and bob.
func pair(t *testing.T) *world {
	w := newWorld(t)
	w.found(w.two())
	return w
}

// ok writes an approval of by in the form of the rules; the role is
// maintainer where none is named.
func (w *world) ok(on, target string, by *fixture.Person, roles ...string) string {
	w.t.Helper()
	if len(roles) == 0 {
		roles = []string{"maintainer"}
	}
	return w.Approve(on, fixture.Approval{By: by, Roles: roles, Target: target})
}

// land changes files on a branch from first, has alice approve it,
// and bob as well where the configuration names both, and merges it.
func (w *world) land(first string, edits ...fixture.Edit) string {
	w.t.Helper()
	top := w.ok(w.Commit(first, edits...), first, w.alice)
	if len(w.cfg.People) > 1 {
		top = w.ok(top, first, w.bob)
	}
	return w.Merge(first, top)
}

// judge moves the target to head and runs verify.
func (w *world) judge(head string, q core.Query) *outcome {
	w.t.Helper()
	w.SetTarget(head)
	return w.again(q)
}

// again runs verify on the target as it stands.
func (w *world) again(q core.Query) *outcome {
	w.t.Helper()
	if q.Target == "" {
		q.Target = fixture.Target
	}
	report, err := verify(w.Dir, q)
	if err != nil {
		w.t.Fatalf("verify: %v", err)
	}
	return &outcome{t: w.t, report: report, seen: map[string]bool{}}
}

// --- what a fixture expects ---

// outcome holds a report to what a fixture expects. Whatever the
// fixture does not mention has to be in order: every commit valid,
// every approval counting, the verdict valid.
type outcome struct {
	t       *testing.T
	report  *core.Report
	seen    map[string]bool
	alias   map[string]string // names a fixture gives to commits
	verdict bool
}

func rulesOf(reasons []core.Reason) string {
	var rules []string
	for _, r := range reasons {
		rules = append(rules, r.Rule)
	}
	return strings.Join(rules, " ")
}

// is expects the verdict.
func (o *outcome) is(verdict string) *outcome {
	o.t.Helper()
	o.verdict = true
	if o.report.Verdict != verdict {
		o.t.Errorf("the verdict is %q, expected %q\n%s", o.report.Verdict, verdict, o.text())
	}
	return o
}

// refused expects a refusal that names exactly these rules.
func (o *outcome) refused(verdict string, rules ...string) *outcome {
	o.t.Helper()
	o.is(verdict)
	o.seen["reasons"] = true
	if got := rulesOf(o.report.Reasons); got != strings.Join(rules, " ") {
		o.t.Errorf("the run names %q, expected %q\n%s", got, strings.Join(rules, " "), o.text())
	}
	return o
}

func (o *outcome) commit(id string) *core.CommitReport {
	o.t.Helper()
	for i := range o.report.Commits {
		if o.report.Commits[i].ID == id {
			return &o.report.Commits[i]
		}
	}
	o.t.Fatalf("the report holds no commit %s\n%s", id, o.text())
	return nil
}

// invalid expects a commit of the line to be invalid by exactly these
// rules.
func (o *outcome) invalid(id string, rules ...string) *outcome {
	o.t.Helper()
	if named, ok := o.alias[id]; ok {
		id = named
	}
	o.seen[id] = true
	c := o.commit(id)
	if got := rulesOf(c.Reasons); c.Valid || got != strings.Join(rules, " ") {
		o.t.Errorf("the commit %s names %q, expected %q\n%s", id, got, strings.Join(rules, " "), o.text())
	}
	return o
}

// uncounted expects an approval not to count by exactly this rule.
func (o *outcome) uncounted(approval, rule string) *outcome {
	o.t.Helper()
	o.seen[approval] = true
	for _, c := range o.report.Commits {
		for _, a := range c.Approval {
			if a.ID != approval {
				continue
			}
			if a.Counts || a.Reason == nil || a.Reason.Rule != rule {
				o.t.Errorf("the approval %s does not fail by %s\n%s", approval, rule, o.text())
			}
			return o
		}
	}
	o.t.Errorf("the report holds no approval %s\n%s", approval, o.text())
	return o
}

// noApproval expects the tip of a merge to be named as a commit that
// is no approval, by this rule.
func (o *outcome) noApproval(merge, rule string) *outcome {
	o.t.Helper()
	o.seen["tip of "+merge] = true
	c := o.commit(merge)
	if c.NotApproval == nil || c.NotApproval.Rule != rule {
		o.t.Errorf("the tip of %s is not named as no approval by %s\n%s", merge, rule, o.text())
	}
	return o
}

func (o *outcome) text() string {
	var b bytes.Buffer
	writeText(&b, o.report)
	return b.String()
}

// finish holds everything the fixture did not mention to be in order,
// and the fixture to its rule: a failing fixture names it, a passing
// one does not.
func (o *outcome) finish(rule string, fails bool) {
	o.t.Helper()
	named := map[string]bool{}
	for _, r := range o.report.Reasons {
		named[r.Rule] = true
	}
	if !o.verdict {
		o.is(core.Valid)
	}
	if len(o.report.Reasons) > 0 && !o.seen["reasons"] {
		o.t.Errorf("the run names %q, which the fixture does not expect", rulesOf(o.report.Reasons))
	}
	for _, c := range o.report.Commits {
		for _, r := range c.Reasons {
			named[r.Rule] = true
		}
		if !c.Valid && !o.seen[c.ID] {
			o.t.Errorf("the commit %s is invalid by %q, which the fixture does not expect", c.ID, rulesOf(c.Reasons))
		}
		if c.NotApproval != nil {
			named[c.NotApproval.Rule] = true
			if !o.seen["tip of "+c.ID] {
				o.t.Errorf("the tip of %s is named as no approval by %s, which the fixture does not expect", c.ID, c.NotApproval.Rule)
			}
		}
		for _, a := range c.Approval {
			if a.Counts {
				continue
			}
			named[a.Reason.Rule] = true
			if !o.seen[a.ID] {
				o.t.Errorf("the approval %s does not count by %s, which the fixture does not expect", a.ID, a.Reason.Rule)
			}
		}
	}
	if fails && !named[rule] {
		o.t.Errorf("a failing fixture of %s, and verify does not name the rule\n%s", rule, o.text())
	}
	if !fails && named[rule] {
		o.t.Errorf("a passing fixture of %s, and verify names the rule\n%s", rule, o.text())
	}
}
