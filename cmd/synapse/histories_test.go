package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/core"
	"javafreedom.org/synapsdlc/internal/fixture"
)

// Short names for what the histories are built from.
var (
	file   = fixture.File
	remove = fixture.Remove
)

type (
	edits   = []fixture.Edit
	config  = fixture.Config
	roleMap = map[string][]string
)

func people(p ...*fixture.Person) []*fixture.Person { return p }

func q() core.Query { return core.Query{} }

// docsWorld is a world in which alice holds maintainer and docs, and
// docs/** needs the role docs.
func docsWorld(t *testing.T) *world {
	w := newWorld(t)
	w.found(config{
		Roles:  roleMap{"maintainer": {w.alice.Name}, "docs": {w.alice.Name}},
		Rules:  []fixture.Rule{{Paths: []string{"docs/**"}, Roles: []string{"docs"}}},
		People: people(w.alice),
	})
	return w
}

// brokenApproval is a history whose only approval breaks its form:
// the commit is no approval by the rule, and so the merge has none.
func brokenApproval(rule, name string, change func(w *world, tip string, a *fixture.Approval)) fixtureCase {
	return failing(rule+"_"+name, func(t *testing.T) *outcome {
		w := solo(t)
		tip := w.Commit(w.root, file("a.txt", "a\n"))
		a := fixture.Approval{By: w.alice, Roles: []string{"maintainer"}, Target: w.root}
		change(w, tip, &a)
		m := w.Merge(w.root, w.Approve(tip, a))
		return w.judge(m, q()).is(core.Invalid).noApproval(m, rule).invalid(m, "M4", "M5")
	})
}

// brokenClause is a brokenApproval of A2 that is held to the clause
// it breaks: verify says these words of the commit that is no approval.
func brokenClause(name, says string, change func(w *world, tip string, a *fixture.Approval)) fixtureCase {
	inner := brokenApproval("A2", name, change)
	return failing(inner.name, func(t *testing.T) *outcome {
		o := inner.run(t)
		for _, c := range o.report.Commits {
			if c.NotApproval != nil && !strings.Contains(c.NotApproval.Text, says) {
				t.Errorf("the commit is no approval because %q, expected %q", c.NotApproval.Text, says)
			}
		}
		return o
	})
}

// signedByGit writes a commit on parent with this tree that carries a
// signature of Git by the person, and has Git verify it: the signature
// is one that Git takes for that person's (F4).
func signedByGit(w *world, by *fixture.Person, tree, parent string) string {
	w.t.Helper()
	headers, message := fixture.Headers(tree, parent), "A signed change\n"
	sig := w.Sign(by.Keys[0], "git", []byte(strings.Join(headers, "\n")+"\n\n"+message), 1)
	armour := strings.Split(strings.TrimSuffix(fixture.Armour(sig.Blob(), 70), "\n"), "\n")
	headers = append(headers, "gpgsig "+armour[0])
	for _, line := range armour[1:] {
		headers = append(headers, " "+line)
	}
	id := w.RawCommit(headers, message)
	signers := filepath.Join(w.t.TempDir(), "signers")
	if err := os.WriteFile(signers, []byte(by.Name+" "+by.Keys[0].Line()+"\n"), 0o600); err != nil {
		w.t.Fatal(err)
	}
	w.Git("-c", "gpg.ssh.allowedSignersFile="+signers, "verify-commit", id)
	return id
}

// badSignature is a history whose only approval has the form and a
// signature that does not hold (A3).
func badSignature(name string, change func(w *world, tip string, a *fixture.Approval)) fixtureCase {
	return failing("A3_"+name, func(t *testing.T) *outcome {
		w := newWorld(t)
		w.alice.Keys = append(w.alice.Keys, w.Key("ssh-ed25519"), w.Key("sk-ssh-ed25519@openssh.com"),
			w.Key("ecdsa-sha2-nistp256"), w.Key("sk-ecdsa-sha2-nistp256@openssh.com"))
		w.alice.Keys[1].Namespaces = "git"
		w.found(config{Roles: roleMap{"maintainer": {w.alice.Name}}, People: people(w.alice, w.bob)})
		tip := w.Commit(w.root, file("a.txt", "a\n"))
		a := fixture.Approval{By: w.alice, Roles: []string{"maintainer"}, Target: w.root}
		change(w, tip, &a)
		approval := w.Approve(tip, a)
		m := w.Merge(w.root, approval)
		return w.judge(m, q()).is(core.Invalid).uncounted(approval, "A3").invalid(m, "M4", "M5")
	})
}

// refusedMerge is a history whose merge brings what the rule refuses.
func refusedMerge(rule, name string, change func(w *world) edits) fixtureCase {
	return failing(rule+"_"+name, func(t *testing.T) *outcome {
		w := solo(t)
		m := w.land(w.root, change(w)...)
		return w.judge(m, q()).is(core.Invalid).invalid(m, rule)
	})
}

// anOldApproval is a history in which an approval written on the root
// is merged after the target moved on in other paths (A7, M1, M2).
func anOldApproval(t *testing.T) *outcome {
	w := solo(t)
	old := w.ok(w.Commit(w.root, file("a.txt", "a\n")), w.root, w.alice)
	m := w.land(w.root, file("b.txt", "b\n"))
	return w.judge(w.Merge(m, old), q())
}

// aMergeAboveAnInvalidCommit is a history in which a change approved
// before an invalid commit is merged above it (L4, I2).
func aMergeAboveAnInvalidCommit(t *testing.T) *outcome {
	w := solo(t)
	old := w.ok(w.Commit(w.root, file("b.txt", "b\n")), w.root, w.alice)
	x := w.Commit(w.root, file("a.txt", "a\n"))
	m := w.Merge(x, old)
	return w.judge(m, q()).is(core.Invalid).invalid(x, "L1").invalid(m, "L4").uncounted(old, "I2")
}

// aRepairAndAMergeAboveIt is a history with an invalid commit, its
// repair and a merge above the repair (L4, I3).
func aRepairAndAMergeAboveIt(t *testing.T) *outcome {
	w := solo(t)
	x := w.Commit(w.root, file("pushed.txt", "pushed\n"))
	m := w.Merge(x, w.ok(w.Commit(x, file("a.txt", "a\n")), x, w.alice))
	o := w.judge(w.land(m, file("b.txt", "b\n")), q()).invalid(x, "L1")
	expectList(t, "the kept head", w.Kept(fixture.HeadKey(fixture.Target)), o.report.Head)
	return o
}

func expect[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s is %v, expected %v", what, got, want)
	}
}

func expectList(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s is %q, expected %q", what, got, want)
	}
}

func fixtures() []fixtureCase {
	return append(rootFixtures(), []fixtureCase{
		// --- the line ---
		passing("L1_a_root_and_merges", func(t *testing.T) *outcome {
			w := solo(t)
			m := w.land(w.root, file("a.txt", "a\n"))
			return w.judge(w.land(m, file("b.txt", "b\n")), q())
		}),
		failing("L1_a_commit_with_one_parent", func(t *testing.T) *outcome {
			w := solo(t)
			x := w.Commit(w.root, file("a.txt", "a\n"))
			return w.judge(x, q()).is(core.Invalid).invalid(x, "L1")
		}),
		failing("L1_a_commit_with_three_parents", func(t *testing.T) *outcome {
			w := solo(t)
			a := w.Commit(w.root, file("a.txt", "a\n"))
			b := w.Commit(w.root, file("b.txt", "b\n"))
			x := w.RawCommit(fixture.Headers(w.TreeOf(a), w.root, a, b), "Three parents\n")
			return w.judge(x, q()).is(core.Invalid).invalid(x, "L1")
		}),
		passing("L2_a_root_with_a_configuration", func(t *testing.T) *outcome {
			w := solo(t)
			return w.judge(w.root, q())
		}),
		failing("L2_a_root_without_a_configuration", func(t *testing.T) *outcome {
			w := newWorld(t)
			root := w.Root(file("README.md", "read me\n"))
			return w.judge(root, q()).is(core.Invalid).invalid(root, "L2")
		}),
		failing("L2_a_root_with_two_names_that_differ_in_case", func(t *testing.T) *outcome {
			w := newWorld(t)
			root := w.found(w.one(), file("a.txt", "a\n"), file("A.txt", "A\n"))
			return w.judge(root, q()).is(core.Invalid).invalid(root, "L2")
		}),
		passing("L3_the_branch_does_not_judge_its_own_merge", func(t *testing.T) *outcome {
			w := solo(t)
			// The branch adds bob. The root names alice alone, so
			// her approval is enough for this merge and not for the next.
			m := w.Merge(w.root, w.ok(w.Commit(w.root, w.two().Edits()...), w.root, w.alice))
			w.cfg = w.two()
			return w.judge(w.land(m, file("a.txt", "a\n")), q())
		}),
		passing("L4_invalid_until_a_repair", aRepairAndAMergeAboveIt),
		failing("L4_a_merge_above_an_invalid_commit", aMergeAboveAnInvalidCommit),
		failing("L4_a_merge_above_a_refused_root", func(t *testing.T) *outcome {
			w := newWorld(t)
			root := w.Root(file("README.md", "read me\n"))
			m := w.Merge(root, w.Commit(root, file("a.txt", "a\n")))
			return w.judge(m, q()).is(core.Invalid).invalid(root, "L2").invalid(m, "L4")
		}),
		passing("L5_a_tag_on_the_line", func(t *testing.T) *outcome {
			w := solo(t)
			m := w.land(w.root, file("a.txt", "a\n"))
			w.Git("-c", "user.name=Tester", "-c", "user.email=tester@example.org", "tag", "-a", "-m", "one", "v1", m)
			top := w.land(m, file("b.txt", "b\n"))
			o := w.judge(top, core.Query{Tag: "refs/tags/v1"})
			expect(t, "the commit asked for", o.report.Asked, m)
			return o
		}),
		failing("L5_a_commit_off_the_line", func(t *testing.T) *outcome {
			w := solo(t)
			tip := w.Commit(w.root, file("a.txt", "a\n"))
			m := w.Merge(w.root, w.ok(tip, w.root, w.alice))
			return w.judge(m, core.Query{Commit: tip}).refused(core.NotOnLine, "L5")
		}),
		failing("L5_a_tag_off_the_line", func(t *testing.T) *outcome {
			w := solo(t)
			tip := w.Commit(w.root, file("a.txt", "a\n"))
			w.SetRef("refs/tags/v1", tip)
			m := w.Merge(w.root, w.ok(tip, w.root, w.alice))
			return w.judge(m, core.Query{Tag: "refs/tags/v1"}).refused(core.NotOnLine, "L5")
		}),
		passing("L6_a_replacement_ref_is_ignored", func(t *testing.T) *outcome {
			w := solo(t)
			m := w.land(w.root, file("a.txt", "a\n"))
			// With the replacement, Git shows a commit with one parent.
			w.Git("replace", m, w.Commit(w.root, file("evil.txt", "evil\n")))
			return w.judge(m, q())
		}),
		passing("L6_a_commit_graph_file_is_not_read", func(t *testing.T) *outcome {
			w := solo(t)
			w.SetTarget(w.land(w.root, file("a.txt", "a\n")))
			w.Git("commit-graph", "write", "--reachable")
			return w.again(q())
		}),
		failing("L6_grafts", func(t *testing.T) *outcome {
			w := solo(t)
			m := w.land(w.root, file("a.txt", "a\n"))
			if err := os.WriteFile(w.GitDir("info/grafts"), []byte(m+" "+w.root+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			return w.judge(m, q()).refused(core.Refused, "L6")
		}),
		failing("L6_a_shallow_clone", func(t *testing.T) *outcome {
			w := solo(t)
			m := w.land(w.root, file("a.txt", "a\n"))
			if err := os.WriteFile(w.GitDir("shallow"), []byte(m+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			return w.judge(m, q()).refused(core.Refused, "L6")
		}),
		passing("L7_the_kept_head_moves_up", func(t *testing.T) *outcome {
			w := solo(t)
			m := w.land(w.root, file("a.txt", "a\n"))
			w.judge(m, q()).is(core.Valid)
			expectList(t, "the kept head", w.Kept(fixture.HeadKey(fixture.Target)), m)
			top := w.land(m, file("b.txt", "b\n"))
			o := w.judge(top, q())
			expectList(t, "the kept head", w.Kept(fixture.HeadKey(fixture.Target)), top)
			return o
		}),
		passing("L7_the_kept_head_is_the_highest_valid_commit", func(t *testing.T) *outcome {
			w := solo(t)
			m := w.land(w.root, file("a.txt", "a\n"))
			x := w.Commit(m, file("b.txt", "b\n"))
			o := w.judge(x, q()).is(core.Invalid).invalid(x, "L1")
			expectList(t, "the kept head", w.Kept(fixture.HeadKey(fixture.Target)), m)
			return o
		}),
		failing("L7_a_merge_on_an_old_commit_of_the_line", func(t *testing.T) *outcome {
			w := solo(t)
			old := w.land(w.root, file("a.txt", "a\n"))
			head := w.land(old, file("b.txt", "b\n"))
			w.judge(head, q()).is(core.Valid)
			// The branch holds the present head; its merge stands on
			// the old commit and is valid by that commit's configuration.
			branch := w.ok(w.Commit(head, file("c.txt", "c\n")), old, w.alice)
			m := w.MergeTree(old, branch, w.TreeOf(branch))
			o := w.judge(m, q()).refused(core.Refused, "L7")
			expect(t, "behind", o.report.Behind, false)
			if len(o.report.LeftOut) != 1 || o.report.LeftOut[0].ID != head {
				t.Errorf("the merges left out are %v, expected %s", o.report.LeftOut, head)
			}
			expectList(t, "the kept head after the refusal", w.Kept(fixture.HeadKey(fixture.Target)), head)
			return o
		}),
		failing("L7_a_target_that_is_behind", func(t *testing.T) *outcome {
			w := solo(t)
			old := w.land(w.root, file("a.txt", "a\n"))
			w.judge(w.land(old, file("b.txt", "b\n")), q()).is(core.Valid)
			o := w.judge(old, q()).refused(core.Refused, "L7")
			expect(t, "behind", o.report.Behind, true)
			return o
		}),
		failing("L7_a_kept_head_with_two_values", func(t *testing.T) *outcome {
			w := solo(t)
			m := w.land(w.root, file("a.txt", "a\n"))
			w.judge(m, q()).is(core.Valid)
			w.Keep(fixture.HeadKey(fixture.Target), m, w.root)
			return w.again(q()).refused(core.Refused, "L7")
		}),
		failing("L7_a_kept_head_without_a_value", func(t *testing.T) *outcome {
			w := solo(t)
			m := w.land(w.root, file("a.txt", "a\n"))
			w.judge(m, q()).is(core.Valid)
			w.Keep(fixture.HeadKey(fixture.Target), "")
			return w.again(q()).refused(core.Refused, "L7")
		}),
		failing("L7_a_kept_head_that_is_no_id", func(t *testing.T) *outcome {
			w := solo(t)
			m := w.land(w.root, file("a.txt", "a\n"))
			w.judge(m, q()).is(core.Valid)
			w.Keep(fixture.HeadKey(fixture.Target), "nonsense")
			return w.again(q()).refused(core.Refused, "L7")
		}),
		failing("L7_a_kept_head_without_a_kept_root", func(t *testing.T) *outcome {
			w := solo(t)
			m := w.land(w.root, file("a.txt", "a\n"))
			w.Keep(fixture.HeadKey(fixture.Target), m)
			return w.judge(m, q()).refused(core.Refused, "L7")
		}),
		failing("L7_a_kept_head_without_a_kept_root_under_a_named_root", func(t *testing.T) *outcome {
			w := solo(t)
			m := w.land(w.root, file("a.txt", "a\n"))
			w.Keep(fixture.HeadKey(fixture.Target), m)
			return w.judge(m, core.Query{Root: w.root}).refused(core.Refused, "L7")
		}),
		failing("L7_a_kept_head_that_the_repository_lacks", func(t *testing.T) *outcome {
			w := solo(t)
			m := w.land(w.root, file("a.txt", "a\n"))
			w.judge(m, q()).is(core.Valid)
			w.Keep(fixture.HeadKey(fixture.Target), strings.Repeat("1", 40))
			return w.again(q()).refused(core.Refused, "L7")
		}),

		// --- an approval ---
		passing("A1_an_empty_commit_with_four_headers", func(t *testing.T) *outcome {
			w := solo(t)
			return w.judge(w.land(w.root, file("a.txt", "a\n")), q())
		}),
		brokenApproval("A1", "another_header", func(w *world, tip string, a *fixture.Approval) {
			a.Headers = func(h []string) []string { return append(h, "encoding UTF-8") }
		}),
		brokenApproval("A1", "a_signature_of_git", func(w *world, tip string, a *fixture.Approval) {
			a.Headers = func(h []string) []string {
				return append(h, "gpgsig -----BEGIN SSH SIGNATURE-----", " AAAA", " -----END SSH SIGNATURE-----")
			}
		}),
		brokenApproval("A1", "a_header_that_goes_on", func(w *world, tip string, a *fixture.Approval) {
			a.Headers = func(h []string) []string { return append(h, " and more") }
		}),
		brokenApproval("A1", "a_second_parent", func(w *world, tip string, a *fixture.Approval) {
			a.Headers = func(h []string) []string { return slices.Insert(h, 2, "parent "+w.root) }
		}),
		brokenApproval("A1", "another_tree_than_its_parent", func(w *world, tip string, a *fixture.Approval) {
			a.Tree = w.Tree(tip, file("smuggled.txt", "in\n"))
		}),
		brokenApproval("A1", "an_author_that_git_refuses", func(w *world, tip string, a *fixture.Approval) {
			a.Headers = func(h []string) []string {
				h[2] = "author Tester 1798372800 +0000"
				return h
			}
		}),
		passing("A2_several_roles_in_order", func(t *testing.T) *outcome {
			w := docsWorld(t)
			tip := w.Commit(w.root, file("a.txt", "a\n"), file("docs/guide.md", "better\n"))
			return w.judge(w.Merge(w.root, w.ok(tip, w.root, w.alice, "docs", "maintainer")), q())
		}),
		passing("A2_ids_of_the_object_format_sha256", func(t *testing.T) *outcome {
			w := newWorldIn(t, "sha256")
			w.found(w.one())
			return w.judge(w.land(w.root, file("a.txt", "a\n")), q())
		}),
		brokenApproval("A2", "a_carriage_return", func(w *world, tip string, a *fixture.Approval) {
			a.Message = func(m string) string { return strings.Replace(m, "\nCheck", "\r\nCheck", 1) }
		}),
		brokenApproval("A2", "no_line_feed_at_the_end", func(w *world, tip string, a *fixture.Approval) {
			a.Message = func(m string) string { return strings.TrimSuffix(m, "\n") }
		}),
		brokenApproval("A2", "a_line_after_the_signature", func(w *world, tip string, a *fixture.Approval) {
			a.Message = func(m string) string { return m + "Signed-off-by: Tester <tester@example.org>\n" }
		}),
		brokenApproval("A2", "another_trailer", func(w *world, tip string, a *fixture.Approval) {
			a.Message = func(m string) string { return strings.Replace(m, "Check: ", "Reviewed-by: bob\nCheck: ", 1) }
		}),
		brokenApproval("A2", "a_trailer_twice", func(w *world, tip string, a *fixture.Approval) {
			a.Message = func(m string) string { return strings.Replace(m, "Check: pass\n", "Check: pass\nCheck: pass\n", 1) }
		}),
		brokenApproval("A2", "a_subject_that_names_another_id", func(w *world, tip string, a *fixture.Approval) {
			a.Message = func(m string) string { return "Approve " + w.root + m[strings.Index(m, "\n"):] }
		}),
		brokenApproval("A2", "a_short_id", func(w *world, tip string, a *fixture.Approval) {
			a.Message = func(m string) string { return strings.ReplaceAll(m, tip, tip[:12]) }
		}),
		brokenApproval("A2", "an_id_in_upper_case", func(w *world, tip string, a *fixture.Approval) {
			a.Message = func(m string) string { return strings.ReplaceAll(m, w.root, strings.ToUpper(w.root)) }
		}),
		brokenApproval("A2", "a_check_that_is_another_word", func(w *world, tip string, a *fixture.Approval) {
			a.Check = "passed"
		}),
		brokenApproval("A2", "roles_out_of_order", func(w *world, tip string, a *fixture.Approval) {
			a.Roles = []string{"maintainer", "docs"}
		}),
		brokenApproval("A2", "a_role_twice", func(w *world, tip string, a *fixture.Approval) {
			a.Roles = []string{"maintainer", "maintainer"}
		}),
		brokenApproval("A2", "no_role", func(w *world, tip string, a *fixture.Approval) {
			a.Roles = nil
		}),
		brokenApproval("A2", "a_role_that_is_no_role_name", func(w *world, tip string, a *fixture.Approval) {
			a.Roles = []string{"Maintainer"}
		}),
		brokenApproval("A2", "an_approver_that_is_no_principal", func(w *world, tip string, a *fixture.Approval) {
			a.By = &fixture.Person{Name: "alice smith", Keys: w.alice.Keys}
		}),
		brokenApproval("A2", "an_armour_in_lines_of_76", func(w *world, tip string, a *fixture.Approval) {
			a.Width = 76
		}),
		brokenApproval("A2", "an_armour_in_lines_of_64", func(w *world, tip string, a *fixture.Approval) {
			a.Width = 64
		}),
		brokenApproval("A2", "an_armour_in_one_line", func(w *world, tip string, a *fixture.Approval) {
			a.Width = 10000
		}),
		brokenApproval("A2", "an_armour_without_a_signature", func(w *world, tip string, a *fixture.Approval) {
			a.Armour = func(string) string { return "-----BEGIN SSH SIGNATURE-----\n-----END SSH SIGNATURE-----\n" }
		}),
		brokenApproval("A2", "base64_in_another_spelling", func(w *world, tip string, a *fixture.Approval) {
			// The signature of this key ends in ==, which leaves four
			// bits that a lax reader ignores.
			a.Key = w.Key("sk-ssh-ed25519@openssh.com")
			a.Armour = func(armour string) string {
				const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
				i := strings.Index(armour, "==\n-----END")
				if i < 0 {
					w.t.Fatal("the armour does not end in ==")
				}
				other := alphabet[strings.IndexByte(alphabet, armour[i-1])^1]
				return armour[:i-1] + string(other) + armour[i:]
			}
		}),
		brokenApproval("A2", "bytes_after_the_end_of_the_signature", func(w *world, tip string, a *fixture.Approval) {
			var blob []byte
			a.Sig = func(s *fixture.Sig) { blob = s.Blob() }
			a.Armour = func(string) string { return fixture.Armour(append(blob, 0), 70) }
		}),
		brokenApproval("A2", "bytes_after_the_value_of_the_signature", func(w *world, tip string, a *fixture.Approval) {
			a.Sig = func(s *fixture.Sig) { s.Value = append(s.Value, 0) }
		}),
		brokenApproval("A2", "a_field_reserved_that_is_not_empty", func(w *world, tip string, a *fixture.Approval) {
			a.Sig = func(s *fixture.Sig) { s.Reserved = []byte("not approved") }
		}),
		brokenApproval("A2", "another_hash", func(w *world, tip string, a *fixture.Approval) {
			a.Sig = func(s *fixture.Sig) { s.Hash = "sha256" }
		}),
		brokenApproval("A2", "another_namespace", func(w *world, tip string, a *fixture.Approval) {
			a.Namespace = "git"
		}),
		brokenApproval("A2", "another_version", func(w *world, tip string, a *fixture.Approval) {
			a.Sig = func(s *fixture.Sig) { s.Version = 2 }
		}),
		brokenApproval("A2", "a_key_of_another_type", func(w *world, tip string, a *fixture.Approval) {
			a.Key = w.Key("ssh-rsa")
		}),
		brokenApproval("A2", "a_number_that_is_not_in_its_shortest_form", func(w *world, tip string, a *fixture.Approval) {
			a.Key = w.Key("ecdsa-sha2-nistp256")
			a.Sig = func(s *fixture.Sig) {
				value := fixture.Unpack(s.Value)
				numbers := fixture.Unpack(value[1])
				longer := append([]byte{0}, numbers[0]...)
				s.Value = fixture.Pack(value[0], fixture.Pack(longer, numbers[1]))
			}
		}),
		brokenClause("the_trailers_in_another_order", "Approves is missing", func(w *world, tip string, a *fixture.Approval) {
			a.Message = func(m string) string {
				return strings.Replace(m, "Approves: "+tip+"\nTarget: "+w.root+"\n", "Target: "+w.root+"\nApproves: "+tip+"\n", 1)
			}
		}),
		brokenClause("a_trailer_that_is_missing", "Target is missing", func(w *world, tip string, a *fixture.Approval) {
			a.Message = func(m string) string { return strings.Replace(m, "Target: "+w.root+"\n", "", 1) }
		}),
		brokenClause("an_id_of_the_other_object_format", "Target is missing or names no full id", func(w *world, tip string, a *fixture.Approval) {
			a.Message = func(m string) string {
				return strings.Replace(m, "Target: "+w.root+"\n", "Target: "+strings.Repeat("a", 64)+"\n", 1)
			}
		}),
		brokenClause("no_empty_line_after_the_subject", "no empty line follows the subject", func(w *world, tip string, a *fixture.Approval) {
			a.Message = func(m string) string { return strings.Replace(m, "\n\nApproves: ", "\nApproves: ", 1) }
		}),
		brokenClause("no_empty_line_before_the_signature", "no empty line follows the trailers", func(w *world, tip string, a *fixture.Approval) {
			a.Message = func(m string) string { return strings.Replace(m, "\n\n-----BEGIN", "\n-----BEGIN", 1) }
		}),
		brokenClause("two_line_feeds_at_the_end", "at the end of the message", func(w *world, tip string, a *fixture.Approval) {
			a.Message = func(m string) string { return m + "\n" }
		}),
		brokenClause("a_value_of_another_type_than_its_key", "not of the type of its key", func(w *world, tip string, a *fixture.Approval) {
			a.Sig = func(s *fixture.Sig) {
				s.Value = fixture.Pack([]byte("ecdsa-sha2-nistp256"), fixture.Unpack(s.Value)[1])
			}
		}),
		brokenClause("a_value_of_another_length", "has not 64 bytes", func(w *world, tip string, a *fixture.Approval) {
			a.Sig = func(s *fixture.Sig) {
				value := fixture.Unpack(s.Value)
				s.Value = fixture.Pack(value[0], value[1][:63])
			}
		}),
		passing("A3_a_key_of_every_type", func(t *testing.T) *outcome {
			w := newWorld(t)
			w.alice.Keys = append(w.alice.Keys, w.Key("ecdsa-sha2-nistp256"),
				w.Key("sk-ssh-ed25519@openssh.com"), w.Key("sk-ecdsa-sha2-nistp256@openssh.com"))
			head := w.found(w.one())
			for i, key := range w.alice.Keys {
				tip := w.Commit(head, file(string(rune('a'+i))+".txt", "x\n"))
				head = w.Merge(head, w.Approve(tip, fixture.Approval{By: w.alice, Key: key, Roles: []string{"maintainer"}, Target: head}))
			}
			return w.judge(head, q())
		}),
		passing("A3_a_key_for_the_namespace_of_approvals", func(t *testing.T) *outcome {
			w := newWorld(t)
			w.alice.Keys[0].Namespaces = "git,synapse-approval"
			w.found(w.one())
			return w.judge(w.land(w.root, file("a.txt", "a\n")), q())
		}),
		badSignature("other_bytes_than_the_statement", func(w *world, tip string, a *fixture.Approval) {
			a.Signed = func(b []byte) []byte { return append(b, "more\n"...) }
		}),
		badSignature("other_bytes_signed_with_a_security_key", func(w *world, tip string, a *fixture.Approval) {
			a.Key = w.alice.Keys[2]
			a.Signed = func(b []byte) []byte { return append(b, "more\n"...) }
		}),
		badSignature("other_bytes_signed_with_an_ecdsa_key", func(w *world, tip string, a *fixture.Approval) {
			a.Key = w.alice.Keys[3]
			a.Signed = func(b []byte) []byte { return append(b, "more\n"...) }
		}),
		badSignature("other_bytes_signed_with_an_ecdsa_security_key", func(w *world, tip string, a *fixture.Approval) {
			a.Key = w.alice.Keys[4]
			a.Signed = func(b []byte) []byte { return append(b, "more\n"...) }
		}),
		badSignature("a_statement_on_another_root", func(w *world, tip string, a *fixture.Approval) {
			a.Root = tip
		}),
		badSignature("a_signature_made_in_another_namespace", func(w *world, tip string, a *fixture.Approval) {
			a.Namespace = "git"
			a.Sig = func(s *fixture.Sig) { s.Namespace = fixture.Namespace }
		}),
		badSignature("a_key_that_the_signers_do_not_hold", func(w *world, tip string, a *fixture.Approval) {
			a.Key = w.Key("ssh-ed25519")
		}),
		badSignature("the_key_of_another_person", func(w *world, tip string, a *fixture.Approval) {
			a.Key = w.bob.Keys[0]
		}),
		badSignature("a_key_for_another_namespace", func(w *world, tip string, a *fixture.Approval) {
			a.Key = w.alice.Keys[1]
		}),
		badSignature("a_security_key_without_the_user_present", func(w *world, tip string, a *fixture.Approval) {
			a.Key = w.alice.Keys[2]
			a.Flags = new(byte)
		}),
		failing("A3_a_key_that_a_merge_removed", func(t *testing.T) *outcome {
			w := newWorld(t)
			first, second := w.alice.Keys[0], w.Key("ssh-ed25519")
			w.alice.Keys = []*fixture.Key{first, second}
			w.found(w.one())
			without := config{Roles: w.cfg.Roles, People: people(&fixture.Person{Name: w.alice.Name, Keys: []*fixture.Key{first}})}
			m := w.land(w.root, without.Edits()...)
			approval := w.Approve(w.Commit(m, file("a.txt", "a\n")), fixture.Approval{By: w.alice, Key: second, Roles: []string{"maintainer"}, Target: m})
			top := w.Merge(m, approval)
			return w.judge(top, q()).is(core.Invalid).uncounted(approval, "A3").invalid(top, "M4", "M5")
		}),
		passing("A4_the_approver_holds_every_role", func(t *testing.T) *outcome {
			w := docsWorld(t)
			tip := w.Commit(w.root, file("docs/guide.md", "better\n"))
			return w.judge(w.Merge(w.root, w.ok(tip, w.root, w.alice, "docs", "maintainer")), q())
		}),
		failing("A4_a_role_the_approver_does_not_hold", func(t *testing.T) *outcome {
			w := solo(t)
			approval := w.ok(w.Commit(w.root, file("a.txt", "a\n")), w.root, w.alice, "maintainer", "ops")
			m := w.Merge(w.root, approval)
			return w.judge(m, q()).is(core.Invalid).uncounted(approval, "A4").invalid(m, "M4", "M5")
		}),
		passing("A5_a_commit_in_another_form_is_the_tip", func(t *testing.T) *outcome {
			w := solo(t)
			change := w.Commit(w.root, file("a.txt", "a\n"))
			claim := w.RawCommit(fixture.Headers(w.TreeOf(change), change), "Approve of this change\n")
			m := w.Merge(w.root, w.ok(claim, w.root, w.alice))
			o := w.judge(m, q()).noApproval(m, "A2")
			expect(t, "the tip", o.commit(m).Tip, claim)
			return o
		}),
		passing("A6_two_approvals_of_one_person_count_as_one", func(t *testing.T) *outcome {
			w := docsWorld(t)
			tip := w.Commit(w.root, file("a.txt", "a\n"), file("docs/guide.md", "better\n"))
			both := w.ok(w.ok(tip, w.root, w.alice, "docs"), w.root, w.alice, "maintainer")
			return w.judge(w.Merge(w.root, both), q())
		}),
		passing("A7_an_approval_holds_while_its_paths_stand", anOldApproval),

		// --- roles from paths ---
		passing("P1_every_kind_of_change_is_a_path", func(t *testing.T) *outcome {
			w := newWorld(t)
			w.found(w.one(), file("old.txt", "old\n"), file("tool.sh", "#!/bin/sh\n"),
				file("dir/x.txt", "x\n"), file("plain", "plain\n"))
			m := w.land(w.root,
				remove("old.txt"),
				fixture.Exec("tool.sh", "#!/bin/sh\n"),
				fixture.Link("link", "README.md"),
				fixture.Module("module", w.root),
				remove("dir/x.txt"), file("dir", "a file now\n"),
				remove("plain"), file("plain/inside.txt", "a directory now\n"),
			)
			o := w.judge(m, q())
			expectList(t, "the paths", o.commit(m).Paths,
				"dir", "dir/x.txt", "link", "module", "old.txt", "plain", "plain/inside.txt", "tool.sh")
			return o
		}),
		passing("P2_the_roles_of_every_matching_rule", func(t *testing.T) *outcome {
			w := newWorld(t)
			w.found(config{
				Roles: roleMap{"maintainer": {w.alice.Name}, "docs": {w.alice.Name}, "writer": {w.alice.Name}},
				Rules: []fixture.Rule{
					{Paths: []string{"docs/**"}, Roles: []string{"docs"}},
					{Paths: []string{"**/*.md"}, Roles: []string{"writer"}},
				},
				People: people(w.alice),
			})
			tip := w.Commit(w.root, file("docs/guide.md", "better\n"))
			m := w.Merge(w.root, w.ok(tip, w.root, w.alice, "docs", "writer"))
			o := w.judge(m, q())
			expectList(t, "the roles the change needs", o.commit(m).Needs, "docs", "writer")
			return o
		}),
		passing("P3_a_path_without_a_rule_needs_the_default", func(t *testing.T) *outcome {
			w := docsWorld(t)
			m := w.Merge(w.root, w.ok(w.Commit(w.root, file("a.txt", "a\n")), w.root, w.alice))
			// And default adds nothing where a rule matches.
			top := w.Merge(m, w.ok(w.Commit(m, file("docs/guide.md", "better\n")), m, w.alice, "docs"))
			o := w.judge(top, q())
			expectList(t, "the roles of a.txt", o.commit(m).Needs, "maintainer")
			expectList(t, "the roles of docs/guide.md", o.commit(top).Needs, "docs")
			return o
		}),
		passing("P4_every_role_approves_a_change_of_the_rule_file", func(t *testing.T) *outcome {
			w := docsWorld(t)
			changed := w.cfg
			changed.Check = []string{"make", "test"}
			tip := w.Commit(w.root, changed.Edits()...)
			m := w.Merge(w.root, w.ok(tip, w.root, w.alice, "docs", "maintainer"))
			o := w.judge(m, q())
			expectList(t, "the roles the change needs", o.commit(m).Needs, "docs", "maintainer")
			return o
		}),
		passing("P5_a_rule_file_in_another_spelling", func(t *testing.T) *outcome {
			w := newWorld(t)
			w.found(w.one(), file(".synapse/rules.toml", `synapse = 0x1
check = ['make', """check"""]
default = ["maintainer", "maintainer"]
roles."maintainer" = ["alice@example.org"]
rule = [{paths = ["docs/**"], roles = ["maintainer"]}]
`))
			return w.judge(w.land(w.root, file("docs/guide.md", "better\n")), q())
		}),
		refusedMerge("P5", "an_unknown_key", func(w *world) edits {
			return edits{file(".synapse/rules.toml", w.cfg.RuleFile()+"\n[notify]\nmail = \"all\"\n")}
		}),
		refusedMerge("P5", "toml_of_a_later_version", func(w *world) edits {
			text := strings.Replace(w.cfg.RuleFile(), "[roles]\nmaintainer = [\"alice@example.org\"]\n",
				"roles = {maintainer = [\"alice@example.org\"],\n}\n", 1)
			if text == w.cfg.RuleFile() {
				w.t.Fatal("the rule file was not changed")
			}
			return edits{file(".synapse/rules.toml", text)}
		}),
		refusedMerge("P5", "a_holder_who_is_no_principal_of_the_signers", func(w *world) edits {
			c := w.one()
			c.Roles = roleMap{"maintainer": {w.alice.Name, "carol@example.org"}}
			return c.Edits()
		}),
		refusedMerge("P5", "a_holder_without_a_key_that_signs_approvals", func(w *world) edits {
			key := *w.alice.Keys[0]
			key.Namespaces = "git"
			c := w.one()
			c.People = people(&fixture.Person{Name: w.alice.Name, Keys: []*fixture.Key{&key}})
			return c.Edits()
		}),
		refusedMerge("P5", "a_rule_file_that_is_a_symbolic_link", func(w *world) edits {
			// The link holds the text of a rule file as the name it points to.
			return edits{fixture.Link(".synapse/rules.toml", w.cfg.RuleFile())}
		}),
		refusedMerge("P5", "no_signers", func(w *world) edits {
			return edits{remove(".synapse/allowed_signers")}
		}),
		passing("P6_a_removed_key_leaves_the_merges_below_valid", func(t *testing.T) *outcome {
			w := newWorld(t)
			first, second := w.alice.Keys[0], w.Key("ssh-ed25519")
			w.alice.Keys = []*fixture.Key{first, second}
			w.found(w.one())
			tip := w.Commit(w.root, file("a.txt", "a\n"))
			m := w.Merge(w.root, w.Approve(tip, fixture.Approval{By: w.alice, Key: second, Roles: []string{"maintainer"}, Target: w.root}))
			without := config{Roles: w.cfg.Roles, People: people(&fixture.Person{Name: w.alice.Name, Keys: []*fixture.Key{first}})}
			return w.judge(w.land(m, without.Edits()...), q())
		}),
		passing("P7_comments_empty_lines_and_namespaces", func(t *testing.T) *outcome {
			w := newWorld(t)
			w.alice.Keys[0].Namespaces = "git,synapse-approval"
			w.found(w.one(), file(".synapse/allowed_signers", "# who signs\n\n"+w.one().SignersFile()))
			return w.judge(w.land(w.root, file("a.txt", "a\n")), q())
		}),
		refusedMerge("P7", "a_pattern_in_place_of_a_principal", func(w *world) edits {
			return edits{file(".synapse/allowed_signers", w.cfg.SignersFile()+"*@example.org "+w.bob.Keys[0].Line()+"\n")}
		}),
		refusedMerge("P7", "a_certificate_authority", func(w *world) edits {
			return edits{file(".synapse/allowed_signers", w.cfg.SignersFile()+"bob@example.org cert-authority "+w.bob.Keys[0].Line()+"\n")}
		}),
		refusedMerge("P7", "a_date_of_validity", func(w *world) edits {
			return edits{file(".synapse/allowed_signers", w.cfg.SignersFile()+"bob@example.org valid-before=\"20300101\" "+w.bob.Keys[0].Line()+"\n")}
		}),
		refusedMerge("P7", "one_key_on_two_lines", func(w *world) edits {
			return edits{file(".synapse/allowed_signers", w.cfg.SignersFile()+"bob@example.org "+w.alice.Keys[0].Line()+"\n")}
		}),
		refusedMerge("P7", "a_key_of_another_type", func(w *world) edits {
			return edits{file(".synapse/allowed_signers", w.cfg.SignersFile()+"bob@example.org "+w.Key("ssh-rsa").Line()+"\n")}
		}),
		refusedMerge("P7", "a_carriage_return", func(w *world) edits {
			return edits{file(".synapse/allowed_signers", strings.ReplaceAll(w.cfg.SignersFile(), "\n", "\r\n"))}
		}),
		passing("P8_names_in_other_scripts", func(t *testing.T) *outcome {
			w := solo(t)
			return w.judge(w.land(w.root, file("ä.txt", "a\n"), file("Ä.txt", "A\n"), file("docs/日本語.md", "x\n")), q())
		}),
		refusedMerge("P8", "two_names_that_differ_in_case", func(w *world) edits {
			return edits{file("docs/a.md", "a\n"), file("docs/A.md", "A\n")}
		}),
		refusedMerge("P8", "a_control_byte_in_a_name", func(w *world) edits {
			return edits{file("a\tb.txt", "x\n")}
		}),
		refusedMerge("P8", "a_name_that_is_not_utf8", func(w *world) edits {
			return edits{file("a\xff.txt", "x\n")}
		}),
		failing("P8_a_directory_without_an_entry", func(t *testing.T) *outcome {
			w := solo(t)
			tree := w.TreeWith(w.root, fixture.RawEntry{Mode: "40000", Name: "empty", ID: w.RawTree()})
			return w.landTree(tree).invalid("merge", "P8")
		}),
		failing("P8_a_directory_without_an_entry_after_a_base_without_entries", func(t *testing.T) *outcome {
			w := solo(t)
			// A branch whose first commit holds no entry and whose tip
			// holds the tree of the root again.
			none := w.RawTree()
			bare := w.RawCommit(fixture.Headers(none, w.root), "Remove everything\n")
			back := w.RawCommit(fixture.Headers(w.TreeOf(w.root), bare), "Bring it back\n")
			first := w.MergeTree(w.root, w.ok(back, w.root, w.alice), w.TreeOf(w.root))
			// A second branch from that first commit: the base of its
			// change is the commit without an entry.
			tip := w.RawCommit(fixture.Headers(w.Tree("", file("new.txt", "new\n")), bare), "Add a file\n")
			second := w.MergeTree(first, w.ok(tip, first, w.alice), w.Tree(first, file("new.txt", "new\n")))
			w.judge(second, q()).is(core.Valid)
			tree := w.TreeWith(second, fixture.RawEntry{Mode: "40000", Name: "empty", ID: none})
			last := w.RawCommit(fixture.Headers(tree, second), "A directory without an entry\n")
			m := w.MergeTree(second, w.ok(last, second, w.alice), tree)
			return w.judge(m, q()).is(core.Invalid).invalid(m, "P8")
		}),
		failing("P8_a_mode_that_git_does_not_write", func(t *testing.T) *outcome {
			w := solo(t)
			tree := w.TreeWith(w.root, fixture.RawEntry{Mode: "040000", Name: "padded", ID: w.Git("rev-parse", w.root+":docs")})
			return w.landTree(tree).invalid("merge", "P8")
		}),
		passing("P9_a_pattern_matches_the_directory_itself", func(t *testing.T) *outcome {
			w := docsWorld(t)
			// A link takes the place of the directory docs.
			tip := w.Commit(w.root, remove("docs/guide.md"), fixture.Link("docs", "elsewhere"))
			m := w.Merge(w.root, w.ok(tip, w.root, w.alice, "docs"))
			o := w.judge(m, q())
			expectList(t, "the roles the change needs", o.commit(m).Needs, "docs")
			return o
		}),
		refusedMerge("P9", "a_pattern_with_a_bracket", func(w *world) edits {
			c := w.one()
			c.Rules = []fixture.Rule{{Paths: []string{"docs/[a-z]*"}, Roles: []string{"maintainer"}}}
			return c.Edits()
		}),

		// --- a valid merge ---
		passing("W1_the_tip_below_two_approvals", func(t *testing.T) *outcome {
			w := pair(t)
			tip := w.Commit(w.root, file("a.txt", "a\n"))
			m := w.Merge(w.root, w.ok(w.ok(tip, w.root, w.alice), w.root, w.bob))
			o := w.judge(m, q())
			expect(t, "the tip", o.commit(m).Tip, tip)
			return o
		}),
		failing("W1_an_approval_of_another_commit", func(t *testing.T) *outcome {
			w := solo(t)
			tip := w.Commit(w.root, file("a.txt", "a\n"))
			approval := w.Approve(tip, fixture.Approval{By: w.alice, Roles: []string{"maintainer"}, Target: w.root, Tip: w.root})
			m := w.Merge(w.root, approval)
			return w.judge(m, q()).is(core.Invalid).uncounted(approval, "W1").invalid(m, "M4", "M5")
		}),
		passing("M1_a_target_below_the_first_parent", anOldApproval),
		failing("M1_a_target_off_the_line", func(t *testing.T) *outcome {
			w := solo(t)
			tip := w.Commit(w.root, file("a.txt", "a\n"))
			approval := w.ok(tip, tip, w.alice)
			m := w.Merge(w.root, approval)
			return w.judge(m, q()).is(core.Invalid).uncounted(approval, "M1").invalid(m, "M4", "M5")
		}),
		passing("M2_the_target_moved_on_in_other_paths", anOldApproval),
		failing("M2_the_target_changed_a_path_of_the_change", func(t *testing.T) *outcome {
			w := solo(t)
			m := w.land(w.root, file("a.txt", "one\n"))
			approval := w.ok(w.Commit(m, file("a.txt", "two\n")), w.root, w.alice)
			top := w.Merge(m, approval)
			return w.judge(top, q()).is(core.Invalid).uncounted(approval, "M2").invalid(top, "M4", "M5")
		}),
		passing("M2_the_base_of_the_change_is_below_the_target", anOldApproval),
		failing("M2_the_base_moved_after_the_approval", func(t *testing.T) *outcome {
			w := solo(t)
			m := w.land(w.root, file("a.txt", "new\n"))
			// A branch that holds the change of the target as a commit of
			// its own, and takes it back.
			same := w.Commit(w.root, file("a.txt", "new\n"))
			old := w.ok(w.Commit(same, remove("a.txt"), file("q.txt", "q\n")), m, w.alice)
			// Another branch from that commit takes in the target and is
			// merged: the base of the first branch is now that commit.
			sync := w.ok(w.Commit(w.Merge(same, m), file("r.txt", "r\n")), m, w.alice)
			above := w.Merge(m, sync)
			top := w.Merge(above, old)
			o := w.judge(top, q()).is(core.Invalid).uncounted(old, "M2").invalid(top, "M4", "M5")
			expectList(t, "the paths at the merge", o.commit(top).Paths, "a.txt", "q.txt")
			return o
		}),
		passing("M4_an_approval_that_does_not_count_beside_two_that_do", func(t *testing.T) *outcome {
			w := pair(t)
			tip := w.Commit(w.root, file("a.txt", "a\n"))
			first := w.ok(tip, w.root, w.alice)
			broken := w.ok(first, tip, w.bob) // its target is off the line
			m := w.Merge(w.root, w.ok(broken, w.root, w.bob))
			return w.judge(m, q()).uncounted(broken, "M1")
		}),
		failing("M3_a_path_below_a_changed_path", func(t *testing.T) *outcome {
			w := solo(t)
			// The target puts a file in the place of the directory.
			m := w.land(w.root, remove("docs/guide.md"), file("docs", "flat\n"))
			approval := w.ok(w.Commit(w.root, file("docs/new.md", "new\n")), m, w.alice)
			top := w.MergeTree(m, approval, w.TreeOf(m))
			return w.judge(top, q()).is(core.Invalid).invalid(top, "M3")
		}),
		failing("M3_a_tip_without_a_merge_base", func(t *testing.T) *outcome {
			w := solo(t)
			other := w.Root(file("x.txt", "x\n"))
			approval := w.ok(w.Commit(other, file("a.txt", "a\n")), w.root, w.alice)
			top := w.MergeTree(w.root, approval, w.TreeOf(w.root))
			return w.judge(top, q()).is(core.Invalid).uncounted(approval, "M3").invalid(top, "M3")
		}),
		passing("M3_a_directory_goes_with_its_last_leaf", func(t *testing.T) *outcome {
			w := solo(t)
			return w.judge(w.land(w.root, remove("docs/guide.md")), q())
		}),
		passing("M3_both_sides_change_other_paths", func(t *testing.T) *outcome {
			w := solo(t)
			branch := w.ok(w.Commit(w.root, file("docs/new.md", "new\n")), w.root, w.alice)
			m := w.land(w.root, file("docs/guide.md", "better\n"), file("a.txt", "a\n"))
			return w.judge(w.Merge(m, branch), q())
		}),
		passing("M3_a_branch_that_took_in_the_target", func(t *testing.T) *outcome {
			w := solo(t)
			m := w.land(w.root, file("a.txt", "a\n"))
			// The branch reaches the root on one way and the target on another.
			took := w.Merge(w.Commit(w.root, file("b.txt", "b\n")), m)
			top := w.Merge(m, w.ok(w.Commit(took, file("c.txt", "c\n")), m, w.alice))
			o := w.judge(top, q())
			expect(t, "the base", o.commit(top).Base, m)
			expectList(t, "the paths", o.commit(top).Paths, "b.txt", "c.txt")
			return o
		}),
		passing("M3_a_branch_from_a_merged_branch", func(t *testing.T) *outcome {
			w := solo(t)
			merged := w.Commit(w.root, file("a.txt", "a\n"))
			m := w.Merge(w.root, w.ok(merged, w.root, w.alice))
			// The base is a commit that the target reaches by a second parent.
			top := w.Merge(m, w.ok(w.Commit(merged, file("b.txt", "b\n")), m, w.alice))
			o := w.judge(top, q())
			expect(t, "the base", o.commit(top).Base, merged)
			expectList(t, "the paths", o.commit(top).Paths, "b.txt")
			return o
		}),
		failing("M3_two_merge_bases", func(t *testing.T) *outcome {
			w := solo(t)
			a := w.Commit(w.root, file("a.txt", "a\n"))
			b := w.Commit(w.root, file("b.txt", "b\n"))
			m := w.Merge(w.root, w.ok(a, w.root, w.alice))
			m = w.Merge(m, w.ok(b, m, w.alice))
			// The branch merged a and b itself, the other way round.
			tip := w.Commit(w.Merge(b, a), file("c.txt", "c\n"))
			approval := w.ok(tip, m, w.alice)
			top := w.MergeTree(m, approval, w.Tree(m, file("c.txt", "c\n")))
			return w.judge(top, q()).is(core.Invalid).invalid(top, "M3").uncounted(approval, "M3")
		}),
		failing("M3_a_tip_that_the_target_holds_already", func(t *testing.T) *outcome {
			w := solo(t)
			m := w.land(w.root, file("a.txt", "a\n"))
			top := w.MergeTree(m, w.root, w.TreeOf(m))
			return w.judge(top, q()).is(core.Invalid).invalid(top, "M3")
		}),
		failing("M3_a_path_changed_on_both_sides", func(t *testing.T) *outcome {
			w := solo(t)
			m := w.land(w.root, file("a.txt", "the target\n"))
			approval := w.ok(w.Commit(w.root, file("a.txt", "the branch\n")), m, w.alice)
			top := w.MergeTree(m, approval, w.Tree(m, file("a.txt", "the branch\n")))
			return w.judge(top, q()).is(core.Invalid).invalid(top, "M3")
		}),
		failing("M3_a_path_above_a_changed_path", func(t *testing.T) *outcome {
			w := solo(t)
			m := w.land(w.root, file("docs/new.md", "new\n"))
			// The branch puts a file in the place of the directory.
			approval := w.ok(w.Commit(w.root, remove("docs/guide.md"), file("docs", "flat\n")), m, w.alice)
			top := w.MergeTree(m, approval, w.TreeOf(m))
			return w.judge(top, q()).is(core.Invalid).invalid(top, "M3")
		}),
		failing("M3_a_leaf_below_a_directory_the_target_emptied", func(t *testing.T) *outcome {
			w := solo(t)
			m := w.land(w.root, remove("docs/guide.md"), file("manual/guide.md", "the guide\n"))
			approval := w.ok(w.Commit(w.root, file("docs/new.md", "new\n")), m, w.alice)
			top := w.MergeTree(m, approval, w.Tree(m, file("docs/new.md", "new\n")))
			return w.judge(top, q()).is(core.Invalid).invalid(top, "M3")
		}),
		failing("M3_a_leaf_below_a_directory_the_branch_emptied", func(t *testing.T) *outcome {
			w := solo(t)
			m := w.land(w.root, file("docs/new.md", "new\n"))
			approval := w.ok(w.Commit(w.root, remove("docs/guide.md"), file("manual/guide.md", "the guide\n")), m, w.alice)
			top := w.MergeTree(m, approval, w.Tree(m, remove("docs/guide.md"), file("manual/guide.md", "the guide\n")))
			return w.judge(top, q()).is(core.Invalid).invalid(top, "M3")
		}),
		failing("M3_a_merge_that_holds_a_path_in_another_state", func(t *testing.T) *outcome {
			w := solo(t)
			approval := w.ok(w.Commit(w.root, file("a.txt", "approved\n")), w.root, w.alice)
			m := w.MergeTree(w.root, approval, w.Tree(approval, file("a.txt", "not approved\n")))
			return w.judge(m, q()).is(core.Invalid).invalid(m, "M3")
		}),
		failing("M3_a_merge_that_changes_more_than_the_branch", func(t *testing.T) *outcome {
			w := solo(t)
			approval := w.ok(w.Commit(w.root, file("a.txt", "a\n")), w.root, w.alice)
			m := w.MergeTree(w.root, approval, w.Tree(approval, file("smuggled.txt", "in\n")))
			return w.judge(m, q()).is(core.Invalid).invalid(m, "M3")
		}),
		passing("M4_two_people_cover_the_roles", func(t *testing.T) *outcome {
			w := newWorld(t)
			w.found(config{
				Roles:  roleMap{"maintainer": {w.alice.Name}, "docs": {w.bob.Name}},
				Rules:  []fixture.Rule{{Paths: []string{"docs/**"}, Roles: []string{"docs"}}},
				People: people(w.alice, w.bob),
			})
			tip := w.Commit(w.root, file("a.txt", "a\n"), file("docs/guide.md", "better\n"))
			return w.judge(w.Merge(w.root, w.ok(w.ok(tip, w.root, w.alice), w.root, w.bob, "docs")), q())
		}),
		failing("M4_a_role_that_no_approval_covers", func(t *testing.T) *outcome {
			w := docsWorld(t)
			tip := w.Commit(w.root, file("a.txt", "a\n"), file("docs/guide.md", "better\n"))
			m := w.Merge(w.root, w.ok(tip, w.root, w.alice))
			return w.judge(m, q()).is(core.Invalid).invalid(m, "M4")
		}),
		failing("M4_a_change_of_the_rule_file_without_every_role", func(t *testing.T) *outcome {
			w := docsWorld(t)
			changed := w.cfg
			changed.Rules = nil
			m := w.Merge(w.root, w.ok(w.Commit(w.root, changed.Edits()...), w.root, w.alice))
			return w.judge(m, q()).is(core.Invalid).invalid(m, "M4")
		}),
		passing("M5_one_approval_carries_the_check", func(t *testing.T) *outcome {
			w := pair(t)
			tip := w.Commit(w.root, file("a.txt", "a\n"))
			unchecked := w.Approve(tip, fixture.Approval{By: w.alice, Roles: []string{"maintainer"}, Target: w.root, Check: "none"})
			return w.judge(w.Merge(w.root, w.ok(unchecked, w.root, w.bob)), q())
		}),
		failing("M5_no_approval_carries_the_check", func(t *testing.T) *outcome {
			w := solo(t)
			tip := w.Commit(w.root, file("a.txt", "a\n"))
			m := w.Merge(w.root, w.Approve(tip, fixture.Approval{By: w.alice, Roles: []string{"maintainer"}, Target: w.root, Check: "none"}))
			return w.judge(m, q()).is(core.Invalid).invalid(m, "M5")
		}),
		passing("M6_a_merge_with_four_eyes", func(t *testing.T) *outcome {
			w := pair(t)
			return w.judge(w.land(w.root, file("a.txt", "a\n")), q())
		}),

		// --- four eyes ---
		passing("F1_two_people_with_roles", func(t *testing.T) *outcome {
			w := pair(t)
			m := w.land(w.root, file("a.txt", "a\n"))
			o := w.judge(m, q())
			expect(t, "four eyes", o.commit(m).FourEyes, core.FourEyesRequired)
			return o
		}),
		passing("F2_a_second_approver_for_a_role_the_change_does_not_need", func(t *testing.T) *outcome {
			w := newWorld(t)
			w.found(config{
				Roles:  roleMap{"maintainer": {w.alice.Name}, "docs": {w.bob.Name}},
				Rules:  []fixture.Rule{{Paths: []string{"docs/**"}, Roles: []string{"docs"}}},
				People: people(w.alice, w.bob),
			})
			tip := w.Commit(w.root, file("a.txt", "a\n"))
			return w.judge(w.Merge(w.root, w.ok(w.ok(tip, w.root, w.alice), w.root, w.bob, "docs")), q())
		}),
		failing("F2_one_approver_of_two_people", func(t *testing.T) *outcome {
			w := pair(t)
			m := w.Merge(w.root, w.ok(w.Commit(w.root, file("a.txt", "a\n")), w.root, w.alice))
			return w.judge(m, q()).is(core.Invalid).invalid(m, "F2")
		}),
		failing("F2_two_keys_of_one_person", func(t *testing.T) *outcome {
			w := newWorld(t)
			w.alice.Keys = append(w.alice.Keys, w.Key("ssh-ed25519"))
			w.found(w.two())
			tip := w.Commit(w.root, file("a.txt", "a\n"))
			again := w.Approve(w.ok(tip, w.root, w.alice), fixture.Approval{By: w.alice, Key: w.alice.Keys[1], Roles: []string{"maintainer"}, Target: w.root})
			m := w.Merge(w.root, again)
			return w.judge(m, q()).is(core.Invalid).invalid(m, "F2")
		}),
		passing("F3_one_person_alone", func(t *testing.T) *outcome {
			w := solo(t)
			m := w.land(w.root, file("a.txt", "a\n"))
			o := w.judge(m, q())
			expect(t, "four eyes", o.commit(m).FourEyes, core.FourEyesNotRequired)
			return o
		}),
		passing("F4_a_signature_of_git_on_the_tip", func(t *testing.T) *outcome {
			w := pair(t)
			tip := signedByGit(w, w.bob, w.Tree(w.root, file("a.txt", "a\n")), w.root)
			return w.judge(w.Merge(w.root, w.ok(w.ok(tip, w.root, w.alice), w.root, w.bob)), q())
		}),
		passing("F4_a_signature_of_git_is_no_second_approver", func(t *testing.T) *outcome {
			w := pair(t)
			// Bob signed the tip as Git signs, and alice alone approves.
			tip := signedByGit(w, w.bob, w.Tree(w.root, file("a.txt", "a\n")), w.root)
			m := w.Merge(w.root, w.ok(tip, w.root, w.alice))
			return w.judge(m, q()).is(core.Invalid).invalid(m, "F2")
		}),

		// --- an invalid merge and its repair ---
		passing("I1_an_invalid_commit_changes_no_judging_configuration", func(t *testing.T) *outcome {
			w := solo(t)
			mallory := w.Person("mallory@example.org")
			taken := config{Roles: roleMap{"maintainer": {mallory.Name}}, People: people(mallory)}
			x := w.Commit(w.root, taken.Edits()...)
			// Alice still approves, and takes the push back.
			back := w.Commit(x, w.cfg.Edits()...)
			m := w.Merge(x, w.ok(back, x, w.alice))
			return w.judge(m, q()).invalid(x, "L1")
		}),
		passing("I2_a_repair_with_the_roles_of_what_entered", func(t *testing.T) *outcome {
			w := docsWorld(t)
			x := w.Commit(w.root, file("docs/pushed.md", "pushed\n"))
			m := w.Merge(x, w.ok(w.Commit(x, file("a.txt", "a\n")), x, w.alice, "docs", "maintainer"))
			o := w.judge(m, q()).invalid(x, "L1")
			expect(t, "a repair", o.commit(m).Repair, true)
			expectList(t, "what entered", o.commit(m).Entered, "docs/pushed.md")
			return o
		}),
		failing("I2_a_repair_without_a_role_of_what_entered", func(t *testing.T) *outcome {
			w := docsWorld(t)
			x := w.Commit(w.root, file("docs/pushed.md", "pushed\n"))
			m := w.Merge(x, w.ok(w.Commit(x, file("a.txt", "a\n")), x, w.alice))
			return w.judge(m, q()).is(core.Invalid).invalid(x, "L1").invalid(m, "L4", "I2")
		}),
		failing("I2_an_approval_from_before_the_invalid_commit", aMergeAboveAnInvalidCommit),
		failing("I2_an_old_approval_beside_one_that_repairs", func(t *testing.T) *outcome {
			w := solo(t)
			old := w.ok(w.Commit(w.root, file("b.txt", "b\n")), w.root, w.alice)
			x := w.Commit(w.root, file("a.txt", "a\n"))
			// The second approval names the invalid commit as its target.
			m := w.Merge(x, w.ok(old, x, w.alice))
			o := w.judge(m, q()).invalid(x, "L1").uncounted(old, "I2")
			expect(t, "a repair", o.commit(m).Repair, true)
			return o
		}),
		passing("I3_the_line_is_valid_again_above_a_repair", aRepairAndAMergeAboveIt),

		// --- the trust root ---
		passing("T2_trust_is_handed_over_by_a_valid_merge", func(t *testing.T) *outcome {
			w := solo(t)
			handed := config{Roles: roleMap{"maintainer": {w.bob.Name}}, People: people(w.bob)}
			m := w.land(w.root, handed.Edits()...)
			return w.judge(w.Merge(m, w.ok(w.Commit(m, file("a.txt", "a\n")), m, w.bob)), q())
		}),
		passing("T3_the_first_run_keeps_the_root", func(t *testing.T) *outcome {
			w := solo(t)
			m := w.land(w.root, file("a.txt", "a\n"))
			w.judge(m, q()).is(core.Valid)
			expectList(t, "the kept root", w.Kept("synapse.root"), w.root)
			return w.again(q())
		}),
		passing("T3_a_named_root_keeps_nothing", func(t *testing.T) *outcome {
			w := solo(t)
			o := w.judge(w.land(w.root, file("a.txt", "a\n")), core.Query{Root: w.root})
			expectList(t, "the kept root", w.Kept("synapse.root"))
			expectList(t, "the kept head", w.Kept(fixture.HeadKey(fixture.Target)))
			return o
		}),
		passing("T3_a_named_root_where_nothing_can_be_kept", func(t *testing.T) *outcome {
			w := solo(t)
			defer w.Lock()()
			return w.judge(w.land(w.root, file("a.txt", "a\n")), core.Query{Root: w.root})
		}),
		failing("T3_another_root_than_the_kept_one", func(t *testing.T) *outcome {
			w := solo(t)
			w.judge(w.land(w.root, file("a.txt", "a\n")), q()).is(core.Valid)
			// The line is founded again, with the same people.
			again := w.Root(append(w.cfg.Edits(), file("README.md", "founded again\n"))...)
			tip := w.Commit(again, file("a.txt", "a\n"))
			m := w.Merge(again, w.Approve(tip, fixture.Approval{By: w.alice, Roles: []string{"maintainer"}, Target: again, Root: again}))
			o := w.judge(m, q()).refused(core.Refused, "T3")
			expectList(t, "the kept root after the refusal", w.Kept("synapse.root"), w.root)
			return o
		}),
		failing("T3_a_kept_root_without_a_value", func(t *testing.T) *outcome {
			w := solo(t)
			w.Keep("synapse.root", "")
			return w.judge(w.land(w.root, file("a.txt", "a\n")), q()).refused(core.Refused, "T3")
		}),
		failing("T3_a_kept_root_that_is_no_id", func(t *testing.T) *outcome {
			w := solo(t)
			w.Keep("synapse.root", "nonsense")
			return w.judge(w.land(w.root, file("a.txt", "a\n")), q()).refused(core.Refused, "T3")
		}),
		failing("T3_two_kept_roots", func(t *testing.T) *outcome {
			w := solo(t)
			m := w.land(w.root, file("a.txt", "a\n"))
			w.Keep("synapse.root", w.root, m)
			return w.judge(m, q()).refused(core.Refused, "T3")
		}),
		failing("T3_another_root_than_the_named_one", func(t *testing.T) *outcome {
			w := solo(t)
			m := w.land(w.root, file("a.txt", "a\n"))
			return w.judge(m, core.Query{Root: m}).refused(core.Refused, "T3")
		}),
		failing("T3_no_root_named_and_none_can_be_kept", func(t *testing.T) *outcome {
			w := solo(t)
			defer w.Lock()()
			return w.judge(w.land(w.root, file("a.txt", "a\n")), q()).refused(core.NotPinned, "T3")
		}),
	}...)
}

// landTree merges a branch whose one commit holds exactly this tree,
// approved by alice, and judges it. The outcome knows the merge as
// "merge".
func (w *world) landTree(tree string) *outcome {
	w.t.Helper()
	tip := w.RawCommit(fixture.Headers(tree, w.root), "A tree written by hand\n")
	m := w.MergeTree(w.root, w.ok(tip, w.root, w.alice), tree)
	o := w.judge(m, q()).is(core.Invalid)
	o.alias = map[string]string{"merge": m}
	return o
}
