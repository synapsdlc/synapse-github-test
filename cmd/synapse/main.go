// The program synapse. Its commands join the core with the adapters
// and hold no rule themselves (ADR-0006).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"syscall"

	"javafreedom.org/synapsdlc/internal/adapter/git"
	"javafreedom.org/synapsdlc/internal/adapter/sshsig"
	"javafreedom.org/synapsdlc/internal/core"
)

// The exit statuses of verify.
const (
	exitValid     = 0
	exitInvalid   = 1 // also a repository that L6 refuses
	exitError     = 2 // the command could not judge
	exitRefused   = 3 // the kept root or the kept head refuses the line (T3, L7)
	exitNotPinned = 4 // no root is named and none can be kept (T3)
	exitNotOnLine = 5 // the commit asked for is not on the line (L5)
)

const usage = `usage: synapse verify [options] <target>
       synapse approve [options] <branch>
       synapse init [options] -- <check> [argument...]
       synapse check [options] <branch>
       synapse help | version

verify:

Judges the whole line of the target from its root up, by the rules of
docs/rules.md. The target is a full ref name: refs/heads/<branch> or
refs/remotes/<remote>/<branch>.

  -C <dir>        judge the repository in <dir>, not the one here
  --root <id>     refuse a line that does not stand on this root
  --commit <id>   answer for this commit of the line only
  --tag <ref>     answer for the commit that refs/tags/<tag> names
  --key <key>     list the merges this key took part in, named as in
                  the signers: "<type> <base64>"
  --json          write the report as JSON

Exit status: 0 valid, 1 invalid, 2 could not judge, 3 refused by the
kept root, the kept head or --root, 4 root not pinned,
5 not on the line or below the root.
` + approveUsage + initUsage + checkUsage

func main() {
	// init prints the root after it moved the branch. Where nobody
	// reads, the signal of the closed pipe would end it with a status
	// that says the founding failed.
	if len(os.Args) > 1 && os.Args[1] == "init" {
		signal.Ignore(syscall.SIGPIPE)
	}
	s := &session{stdin: os.Stdin, stdout: os.Stdout, stderr: os.Stderr, environ: os.Environ()}
	os.Exit(s.run(os.Args[1:]))
}

// session is what a command has around it: where the person types and
// reads, and the environment (ADR-0006).
type session struct {
	stdin          io.Reader
	stdout, stderr io.Writer
	environ        []string
}

// run runs a command that asks the person nothing.
func run(args []string, stdout, stderr io.Writer) int {
	s := &session{stdin: strings.NewReader(""), stdout: stdout, stderr: stderr, environ: os.Environ()}
	return s.run(args)
}

func (s *session) run(args []string) int {
	stdout, stderr := s.stdout, s.stderr
	switch {
	case len(args) > 0 && (args[0] == "help" || asksForHelp(args[0])), len(args) > 1 && asksForHelp(args[1]):
		say(stdout, "%s", usage)
		return exitValid
	case len(args) == 1 && (args[0] == "version" || args[0] == "--version"):
		say(stdout, "synapse %s\n", version())
		return exitValid
	}
	if len(args) > 0 && args[0] == "approve" {
		return s.approve(args[1:])
	}
	if len(args) > 0 && args[0] == "init" {
		return s.found(args[1:])
	}
	if len(args) > 0 && args[0] == "check" {
		return s.check(args[1:])
	}
	if len(args) == 0 {
		return s.wrongUse("", "no command is named")
	}
	if args[0] != "verify" {
		return s.wrongUse("", "%q is no command", args[0])
	}
	flags := flag.NewFlagSet("verify", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	dir := flags.String("C", ".", "")
	root := flags.String("root", "", "")
	commit := flags.String("commit", "", "")
	tag := flags.String("tag", "", "")
	key := flags.String("key", "", "")
	asJSON := flags.Bool("json", false, "")
	switch err := flags.Parse(args[1:]); {
	case err != nil:
		return s.wrongUse("verify", "%v", err)
	case flags.NArg() != 1:
		return s.wrongUse("verify", "exactly one target is named, not %d", flags.NArg())
	case *commit != "" && *tag != "":
		return s.wrongUse("verify", "--commit and --tag are not named together")
	}
	report, err := verify(*dir, core.Query{Target: flags.Arg(0), Root: *root, Commit: *commit, Tag: *tag, Key: *key})
	if err != nil {
		say(stderr, "synapse verify: %v\n", err)
		return exitError
	}
	if *asJSON {
		out, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			say(stderr, "synapse verify: %v\n", err)
			return exitError
		}
		say(stdout, "%s\n", out)
	} else {
		writeText(stdout, report)
	}
	return exitStatus(report)
}

// asksForHelp says whether an option asks how synapse is used. It
// is read as the first word or directly after the command: later it
// may be a word of the check that init is given.
func asksForHelp(option string) bool {
	return option == "--help" || option == "-help" || option == "-h"
}

// version names the version this program was built from, as the Go
// toolchain recorded it: the tag, or a name made from the commit.
func version() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return "of no recorded version"
	}
	return info.Main.Version
}

// wrongUse says why a command was used wrongly, then how it is used,
// and the reason again. The usage is longer than a screen: the reason
// above it scrolls away, and the one below it is the last line.
func (s *session) wrongUse(command, format string, args ...any) int {
	name := "synapse"
	if command != "" {
		name += " " + command
	}
	reason := fmt.Sprintf("%s: "+format+"\n", append([]any{name}, args...)...)
	say(s.stderr, "%s\n%s\n%s", reason, usage, reason)
	return exitError
}

// several names a number of things: 1 merge, 2 merges.
func several(n int, one string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %ss", n, one)
}

// verifier is the adapter that verifies signatures.
var verifier core.Verifier = sshsig.Verifier{}

// verify judges the target in the repository of dir and keeps the
// root and the head in the clone (T3, L7).
func verify(dir string, query core.Query) (*core.Report, error) {
	repo, err := git.Open(dir)
	if err != nil {
		return nil, err
	}
	defer repo.Close()
	if query.Kept, err = repo.Kept(query.Target); err != nil {
		return nil, err
	}
	report, err := core.Judge(repo, verifier, query)
	if err != nil {
		return nil, err
	}
	if report.Verdict != core.Valid && report.Verdict != core.Invalid {
		return report, nil
	}
	keep(repo, report, query)
	return report, nil
}

// keep writes the root and the head of a judged line into the clone
// and notes what it kept (T3, L7).
func keep(repo *git.Repository, report *core.Report, query core.Query) {
	if _, write := report.Keep(query.Kept); !write {
		switch {
		case query.Root == "":
		case len(query.Kept.Roots) == 0:
			report.Note("nothing is kept in this clone: a root is named and the clone keeps none")
		case len(query.Kept.Roots) != 1 || query.Kept.Roots[0] != query.Root:
			report.Note("nothing is kept in this clone: the named root is not the kept root")
		}
		return
	}
	kept, err := repo.Keep(query.Target, report.Keep)
	if err != nil {
		report.NothingKept(err.Error())
		return
	}
	if report.WantsRoot() && (len(kept.Roots) != 1 || kept.Roots[0] != report.Root) {
		// Another run kept its root since this one read what is kept.
		report.NothingKept("it keeps another root by now")
		return
	}
	if len(query.Kept.Roots) == 0 && len(kept.Roots) == 1 {
		report.Note("this clone now keeps the root %s", kept.Roots[0])
	}
	if len(kept.Heads) == 1 && (len(query.Kept.Heads) != 1 || query.Kept.Heads[0] != kept.Heads[0]) {
		report.Note("this clone now keeps the head %s", kept.Heads[0])
	}
}

func exitStatus(report *core.Report) int {
	switch report.Verdict {
	case core.Valid:
		return exitValid
	case core.Invalid:
		return exitInvalid
	case core.NotPinned:
		return exitNotPinned
	case core.NotOnLine, core.BelowRoot:
		return exitNotOnLine
	case core.Refused:
		for _, reason := range report.Reasons {
			if reason.Rule == "L6" {
				return exitInvalid
			}
		}
		return exitRefused
	}
	return exitError
}

// say writes a part of the answer. A write that fails changes
// nothing: the exit status carries the verdict.
func say(w io.Writer, format string, args ...any) {
	_, _ = fmt.Fprintf(w, format, args...)
}

// wayBack names the last valid head of an invalid line: the commit
// the line is set back to where what stands above it is not pushed.
// Above a commit that is no merge (L1) it names the command, which
// moves the branch that is checked out and drops what is not
// committed, and says so; for the branch of a remote it names none.
func wayBack(w io.Writer, r *core.Report) {
	last, plain := "", false
	for _, c := range r.Commits {
		if c.Valid {
			last, plain = c.ID, false
			continue
		}
		for _, reason := range c.Reasons {
			plain = plain || reason.Rule == "L1"
		}
	}
	if last == "" {
		return
	}
	say(w, "note: the last valid head of the line is %s\n", last)
	switch {
	case !plain:
	case strings.HasPrefix(r.Target, "refs/remotes/"):
		say(w, "note: a commit above it is no merge (L1), and it is pushed: the line is mended where it is kept, not in this clone\n")
	default:
		say(w, "note: a commit above it is no merge (L1). Where it is not pushed, keep what stands above with git branch <name> %s,\n      then, with the branch of the line checked out and nothing uncommitted, take it back with git reset --hard %s\n      and bring the change as a branch that is approved and merged with git merge --no-ff\n", r.Head, last)
	}
}

func writeText(w io.Writer, r *core.Report) {
	say(w, "target %s\n", r.Target)
	if r.Root != "" {
		say(w, "root   %s\n", r.Root)
	}
	if r.Below > 0 {
		say(w, "below  the root: %s of the line, the history from before it, not judged\n", several(r.Below, "commit"))
	}
	for _, c := range r.Commits {
		state := "valid"
		if !c.Valid {
			state = "invalid"
		}
		extra := ""
		if c.Repair {
			extra += ", a repair"
		}
		if c.Valid && c.FourEyes == core.FourEyesNotRequired {
			extra += ", four eyes was not required"
		}
		say(w, "%s %-5s %s%s\n", c.ID, c.Kind, state, extra)
		for _, reason := range c.Reasons {
			say(w, "    %s: %s\n", reason.Rule, reason.Text)
		}
		if c.NotApproval != nil {
			say(w, "    %s: %s\n", c.NotApproval.Rule, c.NotApproval.Text)
		}
		for _, a := range c.Approval {
			if a.Counts {
				continue
			}
			say(w, "    the approval %s of %s does not count: %s: %s\n", a.ID, a.Approver, a.Reason.Rule, a.Reason.Text)
		}
	}
	for _, reason := range r.Reasons {
		say(w, "%s: %s\n", reason.Rule, reason.Text)
	}
	for _, left := range r.LeftOut {
		what := ""
		if left.ChangesConfiguration {
			what = ", which changes the configuration"
		}
		say(w, "    the line leaves out the merge %s%s\n", left.ID, what)
	}
	if r.Key != "" {
		say(w, "the key took part in %s", several(len(r.KeyMerges), "merge"))
		if len(r.KeyMerges) > 0 {
			say(w, ": %s", strings.Join(r.KeyMerges, " "))
		}
		say(w, "\n")
	}
	for _, note := range r.Notes {
		say(w, "note: %s\n", note)
	}
	if r.Verdict == core.Invalid && r.Asked == "" {
		wayBack(w, r)
	}
	if r.Asked != "" {
		say(w, "%s: %s\n", r.Asked, r.Verdict)
		return
	}
	say(w, "%s: %s\n", r.Target, r.Verdict)
}
