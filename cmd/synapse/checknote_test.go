package main

import (
	"encoding/json"
	"strings"
	"testing"

	"javafreedom.org/synapsdlc/internal/fixture"
)

// A tip that claims to be an approval and is none (A1) makes no
// merge invalid: check names it as a note, in the text and in the
// JSON, and keeps `refused` for what the rules refuse whoever
// approves (the plan after 1.0.0, F3).
func TestCheckNamesATipThatIsNoApprovalAsANote(t *testing.T) {
	d := soloWith(t, "sha1", passes...)
	change := d.Commit(d.root, fixture.File("a.txt", "a\n"))
	claim := d.RawCommit(fixture.Headers(d.TreeOf(change), change), "Approve of this change\n")
	text := "the commit " + claim + " is no approval and so itself the tip: "

	type noted struct {
		Verdict string
		Tip     string
		Note    *struct{ Rule, Text string }
		Refused []struct{ Rule, Text string }
		Missing []struct{ Rule, Text string }
	}
	judged := func(wantStatus int, verdict string) noted {
		t.Helper()
		a := d.check("topic")
		if a.status != wantStatus || !strings.HasSuffix(a.out, "topic: "+verdict+"\n") {
			t.Errorf("exit status %d\n%s%s", a.status, a.out, a.errors)
		}
		says(t, a.out, "note     A2: "+text)
		if strings.Contains(a.out, "refused") || strings.Count(a.out, text) != 1 {
			t.Errorf("the text names the tip under refused, or more than once:\n%s", a.out)
		}
		a = d.check("--json", "topic")
		var got noted
		if err := json.Unmarshal([]byte(a.out), &got); err != nil {
			t.Fatalf("%v\n%s", err, a.out)
		}
		expect(t, "the status of --json", a.status, wantStatus)
		expect(t, "the verdict", got.Verdict, verdict)
		expect(t, "the tip", got.Tip, claim)
		if got.Note == nil || got.Note.Rule != "A2" || !strings.HasPrefix(got.Note.Text, text) {
			t.Errorf("the JSON holds no note of the tip by A2:\n%s", a.out)
		}
		if len(got.Refused) > 0 || strings.Contains(a.out, `"refused"`) {
			t.Errorf("the JSON holds the tip under refused:\n%s", a.out)
		}
		return got
	}

	// A change whose tip is an ordinary commit has no note.
	d.branch("topic", change)
	if a := d.check("topic"); strings.Contains(a.out, "note ") {
		t.Errorf("the text holds a note of an ordinary tip:\n%s", a.out)
	}
	if a := d.check("--json", "topic"); strings.Contains(a.out, `"note"`) {
		t.Errorf("the JSON holds a note of an ordinary tip:\n%s", a.out)
	}

	// Without an approval the merge would be invalid by what is
	// missing, not by the tip.
	d.branch("topic", claim)
	if got := judged(wouldBeInvalid, "would be invalid"); len(got.Missing) == 0 {
		t.Errorf("nothing is missing on a tip that nobody approved")
	}

	// Approved, the merge would be valid, and the note stays.
	d.branch("topic", d.ok(claim, d.root, d.alice))
	judged(wouldBeValid, "would be valid")
	// What check says of the presumed merge, verify says of the merge.
	o := d.merged("topic")
	o.noApproval(o.report.Head, "A2").finish("", false)
}
