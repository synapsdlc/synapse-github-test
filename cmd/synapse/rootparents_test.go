package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"testing"
	"time"

	"javafreedom.org/synapsdlc/internal/core"
	"javafreedom.org/synapsdlc/internal/fixture"
)

// belowTheRoot is the verdict for a commit of the line that lies
// below the root (L5, O35).
const belowTheRoot = "below the root"

// adopted is a world whose root stands above a history (ADR-0007):
// two commits without a configuration, the bottom and the one below
// the root, and the root as a commit on the second that brings the
// configuration in which alice alone holds maintainer.
func adopted(t *testing.T) (w *world, bottom, below string) {
	t.Helper()
	w = newWorld(t)
	bottom = w.Root(file("README.md", "read me\n"), file("docs/guide.md", "the guide\n"))
	below = w.Commit(bottom, file("old.txt", "old\n"))
	w.adopt(below, w.one())
	return w, bottom, below
}

// adopt writes the root as a commit on a history, and has the
// approvals of the world signed over it.
func (w *world) adopt(on string, cfg fixture.Config) string {
	w.t.Helper()
	w.cfg = cfg
	w.root = w.Commit(on, cfg.Edits()...)
	w.FirstRoot = w.root
	return w.root
}

// texts joins what reasons say.
func texts(reasons []core.Reason) string {
	var all []string
	for _, r := range reasons {
		all = append(all, r.Text)
	}
	return strings.Join(all, "\n")
}

// rootIs expects the root of the report and how many commits of the
// line lie below it, none of which the report lists.
func (o *outcome) rootIs(root string, below int, lower ...string) *outcome {
	o.t.Helper()
	expect(o.t, "the root", o.report.Root, root)
	// As a caller reads it, from the report as JSON.
	var read struct {
		Below int `json:"below"`
	}
	if out, err := json.Marshal(o.report); err != nil {
		o.t.Fatal(err)
	} else if err := json.Unmarshal(out, &read); err != nil {
		o.t.Fatal(err)
	}
	expect(o.t, "the number of commits below the root", read.Below, below)
	for _, id := range lower {
		for _, c := range o.report.Commits {
			if c.ID == id {
				o.t.Errorf("the report lists the commit %s, which lies below the root", id)
			}
		}
	}
	return o
}

// aBranchCutBelowTheRoot is a history in which a branch that was cut
// before the adoption is approved on the root and merged (M2, M3).
func aBranchCutBelowTheRoot(t *testing.T) *outcome {
	w, _, below := adopted(t)
	m := w.Merge(w.root, w.ok(w.Commit(below, file("a.txt", "a\n")), w.root, w.alice))
	o := w.judge(m, q())
	expect(t, "the base of the change", o.commit(m).Base, below)
	return o
}

// theFastForwardAroundTheRoot is the commit of the attack on
// ADR-0007: its first parent lies below the root, its second is the
// head of the target, and it holds the configuration. A forge takes
// it as a fast forward.
func theFastForwardAroundTheRoot(t *testing.T) (w *world, head, around string) {
	t.Helper()
	w, _, below := adopted(t)
	head = w.land(w.root, file("a.txt", "a\n"))
	around = w.RawCommit(fixture.Headers(w.Tree(head, file("evil.txt", "evil\n")), below, head), "Merge the target\n")
	return w, head, around
}

// rootFixtures are the histories of a root with parents: the table at
// the end of ADR-0007.
func rootFixtures() []fixtureCase {
	return []fixtureCase{
		passing("L2_a_root_with_one_parent", func(t *testing.T) *outcome {
			w, bottom, below := adopted(t)
			m := w.land(w.root, file("a.txt", "a\n"))
			o := w.judge(m, q()).rootIs(w.root, 2, bottom, below)
			expect(t, "the kind of the root", o.commit(w.root).Kind, "root")
			expectList(t, "the kept root", w.Kept("synapse.root"), w.root)
			return o
		}),
		failing("L2_no_commit_of_a_history_holds_the_rule_file", func(t *testing.T) *outcome {
			w := newWorld(t)
			bottom := w.Root(file("README.md", "read me\n"))
			x := w.Commit(bottom, file("a.txt", "a\n"))
			o := w.judge(x, q()).is(core.Invalid).invalid(bottom, "L2").invalid(x, "L1")
			says(t, texts(o.commit(bottom).Reasons), "no commit", core.RuleFilePath)
			expectList(t, "the kept root", w.Kept("synapse.root"))
			return o
		}),
		passing("L2_a_root_above_a_rule_file_that_does_not_parse", func(t *testing.T) *outcome {
			w := newWorld(t)
			bottom := w.Root(file("README.md", "read me\n"))
			bad := w.Commit(bottom, file(core.RuleFilePath, "an earlier attempt\n"))
			// The corrected configuration is the root, and what stands
			// above it is judged.
			good := w.adopt(bad, w.one())
			o := w.judge(w.land(good, file("a.txt", "a\n")), q()).rootIs(good, 2, bottom, bad)
			says(t, strings.Join(o.report.Notes, "\n"), bad, "P5")
			expectList(t, "the kept root", w.Kept("synapse.root"), good)
			return o
		}),
		passing("L2_a_root_above_a_rule_file_that_is_a_directory", func(t *testing.T) *outcome {
			w := newWorld(t)
			bottom := w.Root(file("README.md", "read me\n"))
			bad := w.Commit(bottom, file(core.RuleFilePath+"/inside", "a file below the path\n"))
			plain := w.Commit(bad, remove(core.RuleFilePath+"/inside"), file("b.txt", "b\n"))
			good := w.adopt(plain, w.one())
			return w.judge(w.land(good, file("a.txt", "a\n")), q()).rootIs(good, 3, bottom, bad, plain)
		}),
		passing("L2_a_root_above_signers_that_are_refused", func(t *testing.T) *outcome {
			w := newWorld(t)
			bottom := w.Root(file("README.md", "read me\n"))
			// The rule file parses, and P7 refuses the signers beside it.
			bad := w.Commit(bottom, file(core.RuleFilePath, w.one().RuleFile()), file(core.SignersPath, "alice@example.org no key\n"))
			good := w.adopt(bad, w.one())
			o := w.judge(w.land(good, file("a.txt", "a\n")), q()).rootIs(good, 2, bottom, bad)
			says(t, strings.Join(o.report.Notes, "\n"), bad, "P7")
			return o
		}),
		passing("L2_a_root_above_a_rule_file_that_states_a_higher_format_below_its_first_line", func(t *testing.T) *outcome {
			w := newWorld(t)
			bottom := w.Root(file("README.md", "read me\n"))
			// Only the first line states the format (P5).
			bad := w.Commit(bottom, file(core.RuleFilePath, "# mine\nsynapse = 2\n"))
			good := w.adopt(bad, w.one())
			return w.judge(w.land(good, file("a.txt", "a\n")), q()).rootIs(good, 2, bottom, bad)
		}),
		failing("L2_no_commit_holds_a_configuration_that_is_accepted", func(t *testing.T) *outcome {
			w := newWorld(t)
			bottom := w.Root(file("README.md", "read me\n"))
			bad := w.Commit(bottom, file(core.RuleFilePath, "an earlier attempt\n"))
			top := w.Commit(bad, file("a.txt", "a\n"))
			o := w.judge(top, q()).is(core.Invalid).invalid(bottom, "L2").invalid(bad, "L1").invalid(top, "L1")
			// The run says which rule file it found, and why it is none.
			says(t, texts(o.commit(bottom).Reasons), "no commit", top, "P5")
			expectList(t, "the kept root", w.Kept("synapse.root"))
			return o
		}),
		failing("L2_a_root_whose_tree_P8_refuses_is_not_passed_over", func(t *testing.T) *outcome {
			w := newWorld(t)
			bottom := w.Root(file("Name.txt", "one\n"), file("name.txt", "two\n"))
			// The configuration is accepted, so this commit is the root,
			// and a commit above it never takes its place.
			bad := w.adopt(bottom, w.one())
			top := w.Commit(bad, remove("name.txt"))
			return w.judge(top, q()).is(core.Invalid).rootIs(bad, 1, bottom).invalid(bad, "L2").invalid(top, "L1")
		}),
		failing("L2_a_root_with_two_parents", func(t *testing.T) *outcome {
			w, _, around := theFastForwardAroundTheRoot(t)
			// In a clone that keeps no root: the commit is the lowest of
			// its line with a configuration that is accepted, and no
			// root. It is not passed over.
			o := w.judge(around, q()).is(core.Invalid).invalid(around, "L2")
			expect(t, "the root", o.report.Root, around)
			expectList(t, "the kept root", w.Kept("synapse.root"))
			return o
		}),
		failing("L2_a_merge_above_a_root_with_two_parents", func(t *testing.T) *outcome {
			w, _, around := theFastForwardAroundTheRoot(t)
			// Approved over the commit as if it were the root.
			w.FirstRoot = around
			m := w.land(around, file("b.txt", "b\n"))
			return w.judge(m, q()).is(core.Invalid).invalid(around, "L2").invalid(m, "L4")
		}),
		failing("L2_a_configuration_above_a_root_with_two_parents", func(t *testing.T) *outcome {
			w, _, around := theFastForwardAroundTheRoot(t)
			// A commit with one parent that brings a configuration again
			// stands above the root and is no root.
			other := w.Commit(around, w.two().Edits()...)
			return w.judge(other, q()).is(core.Invalid).rootIs(around, 2).invalid(around, "L2").invalid(other, "L1")
		}),

		passing("L1_commits_with_one_parent_below_the_root", func(t *testing.T) *outcome {
			w, bottom, below := adopted(t)
			return w.judge(w.root, q()).rootIs(w.root, 2, bottom, below)
		}),
		failing("L1_a_commit_with_one_parent_above_a_root_with_a_parent", func(t *testing.T) *outcome {
			w, _, _ := adopted(t)
			x := w.Commit(w.root, file("a.txt", "a\n"))
			return w.judge(x, q()).is(core.Invalid).invalid(x, "L1")
		}),

		passing("L6_a_merge_below_the_root", func(t *testing.T) *outcome {
			w := newWorld(t)
			bottom := w.Root(file("README.md", "read me\n"))
			side := w.Commit(bottom, file("side.txt", "side\n"))
			merged := w.Merge(w.Commit(bottom, file("old.txt", "old\n")), side)
			w.adopt(merged, w.one())
			return w.judge(w.land(w.root, file("a.txt", "a\n")), q()).rootIs(w.root, 3, bottom, merged)
		}),

		passing("L5_a_commit_above_a_root_with_a_parent", func(t *testing.T) *outcome {
			w, _, _ := adopted(t)
			m := w.land(w.root, file("a.txt", "a\n"))
			o := w.judge(w.land(m, file("b.txt", "b\n")), core.Query{Commit: m})
			expect(t, "the commit asked for", o.report.Asked, m)
			return o
		}),
		passing("L5_the_root_with_a_parent", func(t *testing.T) *outcome {
			w, _, _ := adopted(t)
			o := w.judge(w.land(w.root, file("a.txt", "a\n")), core.Query{Commit: w.root})
			expect(t, "the commit asked for", o.report.Asked, w.root)
			return o
		}),
		failing("L5_a_commit_below_the_root", func(t *testing.T) *outcome {
			w, _, below := adopted(t)
			o := w.judge(w.land(w.root, file("a.txt", "a\n")), core.Query{Commit: below}).refused(belowTheRoot, "L5")
			expect(t, "the exit status", exitStatus(o.report), exitNotOnLine)
			expect(t, "the commit asked for", o.report.Asked, below)
			return o
		}),
		failing("L5_a_tag_below_the_root", func(t *testing.T) *outcome {
			w, bottom, _ := adopted(t)
			w.Git("-c", "user.name=Tester", "-c", "user.email=tester@example.org", "tag", "-a", "-m", "before", "v0", bottom)
			o := w.judge(w.land(w.root, file("a.txt", "a\n")), core.Query{Tag: "refs/tags/v0"}).refused(belowTheRoot, "L5")
			expect(t, "the commit asked for", o.report.Asked, bottom)
			return o
		}),

		passing("T3_a_named_root_with_a_parent", func(t *testing.T) *outcome {
			w, _, _ := adopted(t)
			return w.judge(w.land(w.root, file("a.txt", "a\n")), core.Query{Root: w.root})
		}),
		passing("T3_a_kept_root_with_a_parent", func(t *testing.T) *outcome {
			w, _, _ := adopted(t)
			m := w.land(w.root, file("a.txt", "a\n"))
			w.judge(m, q()).is(core.Valid)
			o := w.judge(w.land(m, file("b.txt", "b\n")), q())
			expectList(t, "the kept root", w.Kept("synapse.root"), w.root)
			return o
		}),
		failing("T3_another_root_above_the_same_history", func(t *testing.T) *outcome {
			w, _, below := adopted(t)
			named := w.root
			other := w.adopt(below, w.two())
			return w.judge(w.land(other, file("a.txt", "a\n")), core.Query{Root: named}).refused(core.Refused, "T3")
		}),
		failing("T3_a_kept_root_and_another_root_above_the_same_history", func(t *testing.T) *outcome {
			w, _, below := adopted(t)
			w.judge(w.land(w.root, file("a.txt", "a\n")), q()).is(core.Valid)
			other := w.adopt(below, w.two())
			return w.judge(w.land(other, file("b.txt", "b\n")), q()).refused(core.Refused, "T3")
		}),
		failing("T3_a_named_commit_above_the_root", func(t *testing.T) *outcome {
			w, _, _ := adopted(t)
			m := w.land(w.root, file("a.txt", "a\n"))
			o := w.judge(w.land(m, file("b.txt", "b\n")), core.Query{Root: m}).refused(core.Refused, "T3")
			says(t, texts(o.report.Reasons), "above the root")
			return o
		}),
		failing("T3_a_named_commit_below_the_root", func(t *testing.T) *outcome {
			w, _, below := adopted(t)
			o := w.judge(w.land(w.root, file("a.txt", "a\n")), core.Query{Root: below}).refused(core.Refused, "T3")
			says(t, texts(o.report.Reasons), "below the root")
			return o
		}),
		failing("T3_a_head_below_the_kept_root", func(t *testing.T) *outcome {
			w, _, below := adopted(t)
			w.judge(w.land(w.root, file("a.txt", "a\n")), q()).is(core.Valid)
			// Set back to a commit of the history: not "invalid, no root".
			o := w.judge(below, q()).refused(core.Refused, "T3")
			says(t, texts(o.report.Reasons), "behind the kept root")
			return o
		}),
		failing("T3_the_fast_forward_around_a_kept_root", func(t *testing.T) *outcome {
			w, head, around := theFastForwardAroundTheRoot(t)
			w.judge(head, q()).is(core.Valid)
			o := w.judge(around, q()).refused(core.Refused, "T3")
			expectList(t, "the kept head after the refusal", w.Kept(fixture.HeadKey(fixture.Target)), head)
			return o
		}),

		failing("T3_a_root_above_a_fast_forward_around_a_kept_root", func(t *testing.T) *outcome {
			w, _, below := adopted(t)
			head := w.land(w.root, file("a.txt", "a\n"))
			w.judge(head, q()).is(core.Valid)
			// The commit around the root holds a rule file that does not
			// parse, so it is passed over, and the commit above it is a
			// root with one parent: another root than the kept one.
			around := w.RawCommit(fixture.Headers(w.Tree(head, file(core.RuleFilePath, "none\n")), below, head), "Merge the target\n")
			other := w.Commit(around, w.two().Edits()...)
			o := w.judge(other, q()).refused(core.Refused, "T3")
			expectList(t, "the kept head after the refusal", w.Kept(fixture.HeadKey(fixture.Target)), head)
			return o
		}),

		passing("A3_an_approval_over_a_root_with_a_parent", func(t *testing.T) *outcome {
			w, _, _ := adopted(t)
			return w.judge(w.land(w.root, file("a.txt", "a\n")), q())
		}),
		failing("A3_an_approval_signed_over_the_bottom_commit", func(t *testing.T) *outcome {
			w, bottom, _ := adopted(t)
			a := w.Approve(w.Commit(w.root, file("a.txt", "a\n")), fixture.Approval{By: w.alice, Roles: []string{"maintainer"}, Target: w.root, Root: bottom})
			m := w.Merge(w.root, a)
			return w.judge(m, q()).is(core.Invalid).uncounted(a, "A3").invalid(m, "M4", "M5")
		}),
		failing("A3_an_approval_signed_over_another_holder_of_the_rule_file", func(t *testing.T) *outcome {
			w, _, _ := adopted(t)
			first := w.land(w.root, file("a.txt", "a\n"))
			a := w.Approve(w.Commit(first, file("b.txt", "b\n")), fixture.Approval{By: w.alice, Roles: []string{"maintainer"}, Target: first, Root: first})
			m := w.Merge(first, a)
			return w.judge(m, q()).is(core.Invalid).uncounted(a, "A3").invalid(m, "M4", "M5")
		}),

		passing("M1_a_target_that_is_the_root_with_a_parent", func(t *testing.T) *outcome {
			w, _, _ := adopted(t)
			a := w.ok(w.Commit(w.root, file("a.txt", "a\n")), w.root, w.alice)
			m := w.land(w.root, file("b.txt", "b\n"))
			return w.judge(w.Merge(m, a), q())
		}),
		failing("M1_a_target_below_the_root", func(t *testing.T) *outcome {
			w, _, below := adopted(t)
			a := w.ok(w.Commit(below, file("a.txt", "a\n")), below, w.alice)
			m := w.Merge(w.root, a)
			o := w.judge(m, q()).is(core.Invalid).uncounted(a, "M1").invalid(m, "M4", "M5")
			for _, approval := range o.commit(m).Approval {
				if approval.Reason != nil {
					says(t, approval.Reason.Text, "below the root")
				}
			}
			return o
		}),
		passing("M2_a_base_below_the_root", aBranchCutBelowTheRoot),
		passing("M3_a_branch_cut_below_the_root", aBranchCutBelowTheRoot),
		failing("M3_a_branch_cut_below_the_root_that_changes_a_path_of_the_root", func(t *testing.T) *outcome {
			w, _, below := adopted(t)
			a := w.ok(w.Commit(below, file(core.RuleFilePath, "mine\n")), w.root, w.alice)
			m := w.MergeTree(w.root, a, w.TreeOf(w.root))
			return w.judge(m, q()).is(core.Invalid).invalid(m, "M3")
		}),

		passing("I2_a_repair_above_a_root_with_a_parent", func(t *testing.T) *outcome {
			w, _, _ := adopted(t)
			x := w.Commit(w.root, file("pushed.txt", "pushed\n"))
			m := w.Merge(x, w.ok(w.Commit(x, file("a.txt", "a\n")), x, w.alice))
			o := w.judge(m, q()).invalid(x, "L1")
			expect(t, "a repair", o.commit(m).Repair, true)
			expect(t, "judged by", o.commit(m).JudgedBy, w.root)
			return o
		}),

		passing("L7_the_kept_head_above_a_root_with_a_parent", func(t *testing.T) *outcome {
			w, _, _ := adopted(t)
			m := w.land(w.root, file("a.txt", "a\n"))
			w.judge(m, q()).is(core.Valid)
			expectList(t, "the kept head", w.Kept(fixture.HeadKey(fixture.Target)), m)
			top := w.land(m, file("b.txt", "b\n"))
			o := w.judge(top, q())
			expectList(t, "the kept head", w.Kept(fixture.HeadKey(fixture.Target)), top)
			return o
		}),
		failing("L7_a_merge_on_the_root_that_leaves_out_the_kept_head", func(t *testing.T) *outcome {
			w, _, _ := adopted(t)
			head := w.land(w.root, file("a.txt", "a\n"))
			w.judge(head, q()).is(core.Valid)
			branch := w.ok(w.Commit(head, file("c.txt", "c\n")), w.root, w.alice)
			m := w.MergeTree(w.root, branch, w.TreeOf(branch))
			o := w.judge(m, q()).refused(core.Refused, "L7")
			// The merges left out are those above the root.
			if len(o.report.LeftOut) != 1 || o.report.LeftOut[0].ID != head {
				t.Errorf("the merges left out are %v, expected %s", o.report.LeftOut, head)
			}
			return o
		}),
	}
}

// TestBelowTheRootIsReadInOneWay holds verify to give no verdict
// where a commit below the root, or a tree on the way to the rule
// file, can be read in more than one way: another reader could find
// another root there (L6, O35).
func TestBelowTheRootIsReadInOneWay(t *testing.T) {
	for name, odd := range map[string]func(w *world, bottom string) string{
		"a parent header at another place": func(w *world, bottom string) string {
			other := w.Root(file("other.txt", "other\n"))
			return w.RawCommit(append(fixture.Headers(w.TreeOf(bottom), bottom), "parent "+other), "A second parent for another reader\n")
		},
		"an id in upper case": func(w *world, bottom string) string {
			return w.RawCommit(fixture.Headers(w.TreeOf(bottom), strings.ToUpper(bottom)), "A parent in upper case\n")
		},
		"a tree that the repository lacks": func(w *world, bottom string) string {
			return w.RawCommit(fixture.Headers(strings.Repeat("1", 40), bottom), "A tree that is not there\n")
		},
		"a top tree that is not sorted": func(w *world, bottom string) string {
			blob := w.Blob("content\n")
			tree := w.RawTree(fixture.RawEntry{Mode: "100644", Name: "b.txt", ID: blob}, fixture.RawEntry{Mode: "100644", Name: "a.txt", ID: blob})
			return w.RawCommit(fixture.Headers(tree, bottom), "A tree out of order\n")
		},
		"a top tree that is a blob": func(w *world, bottom string) string {
			return w.RawCommit(fixture.Headers(w.Blob("no tree\n"), bottom), "A blob for a tree\n")
		},
		"a directory .synapse that is not sorted": func(w *world, bottom string) string {
			blob := w.Blob("content\n")
			inside := w.RawTree(fixture.RawEntry{Mode: "100644", Name: "z", ID: blob}, fixture.RawEntry{Mode: "100644", Name: "a", ID: blob})
			return w.RawCommit(fixture.Headers(w.TreeWith(bottom, fixture.RawEntry{Mode: "40000", Name: ".synapse", ID: inside}), bottom), "A directory out of order\n")
		},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			bottom := w.Root(file("README.md", "read me\n"))
			below := odd(w, bottom)
			// The root holds the files of the bottom and the configuration.
			w.cfg = w.one()
			w.root = w.RawCommit(fixture.Headers(w.Tree(bottom, w.cfg.Edits()...), below), "Found the line\n")
			w.FirstRoot = w.root
			tip := w.RawCommit(fixture.Headers(w.Tree(w.root, file("a.txt", "a\n")), w.root), "A change\n")
			m := w.Merge(w.root, w.ok(tip, w.root, w.alice))
			w.SetTarget(m)
			if report, err := verify(w.Dir, core.Query{Target: fixture.Target}); err == nil {
				var text bytes.Buffer
				writeText(&text, report)
				t.Errorf("verify gives a verdict:\n%s", text.String())
			}
			var stdout, stderr bytes.Buffer
			if status := run([]string{"verify", "-C", w.Dir, "--root", w.root, fixture.Target}, &stdout, &stderr); status != exitError || stdout.Len() != 0 {
				t.Errorf("exit status %d, expected %d\n%s%s", status, exitError, stdout.String(), stderr.String())
			}
			if kept := append(w.Kept("synapse.root"), w.Kept(fixture.HeadKey(fixture.Target))...); len(kept) != 0 {
				t.Errorf("the run kept %v", kept)
			}
		})
	}
}

// TestARuleFileOfAHigherFormatEndsTheRun holds verify to give no
// verdict where a commit of the line, below the root it would find,
// holds a rule file whose first line states a format that this
// synapse does not know: a newer synapse may take that commit for the
// root, so this one says that it is older and passes over nothing.
func TestARuleFileOfAHigherFormatEndsTheRun(t *testing.T) {
	for name, ruleFile := range map[string]string{
		"the next format":             "synapse = 2\n\ncheck = [\"make\"]\n",
		"a number of many digits":     "synapse = 100000000000000000000000000\n",
		"a first line and nothing":    "synapse = 2",
		"a format that parses as 1":   "synapse = 2\n" + strings.TrimPrefix(fixture.Config{Roles: map[string][]string{"maintainer": {"alice@example.org"}}}.RuleFile(), "synapse = 1\n"),
		"a rule file that is removed": "",
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			bottom := w.Root(file("README.md", "read me\n"))
			newer := w.Commit(bottom, file(core.RuleFilePath, "synapse = 2\n"), file(core.SignersPath, w.one().SignersFile()))
			if ruleFile != "" {
				newer = w.Commit(bottom, file(core.RuleFilePath, ruleFile), file(core.SignersPath, w.one().SignersFile()))
			}
			// A configuration of this format above it, and a merge.
			on := newer
			if ruleFile == "" {
				on = w.Commit(newer, remove(core.RuleFilePath), remove(core.SignersPath))
			}
			w.adopt(on, w.one())
			w.SetTarget(w.land(w.root, file("a.txt", "a\n")))
			for _, named := range [][]string{nil, {"--root", w.root}} {
				var stdout, stderr bytes.Buffer
				status := run(append(append([]string{"verify", "-C", w.Dir}, named...), fixture.Target), &stdout, &stderr)
				if status != exitError || stdout.Len() != 0 {
					t.Errorf("exit status %d, expected %d\n%s%s", status, exitError, stdout.String(), stderr.String())
				}
				says(t, stderr.String(), newer, "newer synapse")
			}
			if kept := append(w.Kept("synapse.root"), w.Kept(fixture.HeadKey(fixture.Target))...); len(kept) != 0 {
				t.Errorf("the run kept %v", kept)
			}
		})
	}
}

// TestALongHistoryBelowTheRootIsWalkedInTime bounds what the walk to
// the bottom costs (O34): every commit below the root has a top tree
// of its own, and the run looks the rule file up in each.
func TestALongHistoryBelowTheRootIsWalkedInTime(t *testing.T) {
	const commits = 4000
	w := newWorld(t)
	var stream bytes.Buffer
	for i := range commits {
		content := fmt.Sprintf("%d\n", i)
		fmt.Fprintf(&stream, "commit refs/heads/history\ncommitter Tester <tester@example.org> 1798372800 +0000\ndata 7\nChange\n\nM 100644 inline counter.txt\ndata %d\n%s\n", len(content), content)
	}
	cmd := exec.Command("git", "-C", w.Dir, "fast-import", "--quiet") //nolint:gosec // G204: git in the repository of the test.
	cmd.Stdin = &stream
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git fast-import: %v\n%s", err, out)
	}
	w.adopt(w.Git("rev-parse", "refs/heads/history"), w.one())
	w.SetTarget(w.land(w.root, file("a.txt", "a\n")))
	start := time.Now()
	w.again(q()).is(core.Valid).rootIs(w.root, commits)
	if took := time.Since(start); took > 4*time.Second {
		t.Errorf("judging a line with %d commits below the root took %v", commits, took.Round(time.Millisecond))
	}
}
