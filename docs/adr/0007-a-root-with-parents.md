# ADR-0007: A root with parents

Status: accepted by the maintainer on 2026-12-29. It was proposed
that day and changed by the attack of a reviewer on another model
(Q13), whose findings stand at the end; what was built from it was
attacked again. It changes what counts as a valid approval. The
choices stand as O33 to O38 and O40 in section 9 of `docs/rules.md`,
each with the maintainer's answer: O33 with another form than the
one proposed first, "The lowest that is accepted" below, the others
as proposed.

It replaces what ADR-0003 says under "Knowing the root" of how the
root is found. That the root is named or kept, and everything else
of ADR-0003, stands.

## Context

Up to release 1.1.0 the root is the commit without parents at the
bottom of the line (L2). A project with a history cannot have that:
its bottom commit is years old and holds no configuration. `init`
therefore founds a new line there. The target restarts at one commit
with the tree of the old head, the earlier history moves to a branch
of its own, every id changes and every open branch is rebased, as
`docs/founding.md` said in section 4 up to release 1.1.0. For a project that others have
cloned, forked and linked to, that cut is the price that keeps it
from adopting synapse.

`ROADMAP.md` names the way out: the root is the lowest commit of the
line whose configuration parses, and what lies below is not judged.

## Decision

### The root is found from the line alone

The line stays the chain of first parents from the head of the
target down to a commit without parents. The **root** is the lowest
commit of that chain whose tree holds a configuration that is
accepted: P5 and P7 do not refuse it. It has no parent or exactly
one.

- The commits of the line below the root are **below the root**.
  They are not judged: not L1, no approval. `verify` follows their
  first parents, and reads of each only whether its tree holds an
  accepted configuration. It has to read them in one way, though: a commit below
  the root that cannot be read in one way (L6), or a tree on the way
  to the rule file that Git's strict checks refuse or that is no
  tree, ends the run without a verdict. Another reader could find
  another root there.
- The root is trusted, not judged, as before. L2 asks of it a tree
  that P8 does not refuse, as today, and that it has at most one
  parent. A root that fails this is invalid, and so is everything
  above it (L4). A higher commit never takes its place.
- A commit below the root that holds a rule file and no accepted
  configuration is history. The report says how many there are.
- A line on which no commit holds an accepted configuration has no
  root and is invalid.
- Every commit above the root is judged as today: it is a merge
  (L1), judged by the last valid commit below it (L3).

A line whose root has no parents is judged exactly as before: its
root is the lowest commit, and it holds an accepted configuration or
the line was never valid.

### The lowest, and not the highest

The other reading, "walk down from the head as long as the commits
are merges; where they end is the root", makes every commit that is
pushed onto the target without a merge a new root: it brings its own
configuration and is trusted. One direct push would found the line
again, and a clone without a kept root would call it valid.

The lowest commit with an accepted configuration is not replaced by
a commit whose first parents lead through it: such a commit stands above the root
and is judged by L1 and L3.

### At most one parent

A commit can leave the root out of its line and still hold every
commit of the target: its first parent is a commit below the root,
its second the head of the target. The forge takes it as a fast
forward. It is then the lowest commit with a configuration on its
own line, and with any number of parents allowed it would be a root: the
attack showed a clone without a kept root calling such a line valid,
under the true configuration, with whatever the commit added.

So a root has at most one parent. The commit above is then an
invalid root, and nothing above it is valid. What is left to someone
who can push is what release 1.1.0 leaves them: a line with a root
of their own, on which only approvals signed over that root count,
by keys that its configuration names. A kept or named root refuses
it (T3); a clone without one trusts the root it finds, as before.

A root with two parents, a merge that brings the configuration, is
not possible with it. `init` writes one parent.

### The lowest that is accepted

`ROADMAP.md` says "whose configuration parses". The proposal was
stricter at first, "whose tree holds the rule file", for one reason:
what parses depends on the version of synapse, and a version that
cannot parse the true root's rule file would pass over the root and
take a higher commit for it, or none.

The maintainer chose the wording of the roadmap, and answered that
reason another way:

- A rule file that was made wrongly needs a simple way out. Under
  "holds the file" the commit that brought it is an invalid root for
  good, and the project cuts its history. Under "is accepted" that
  commit is history, and a commit with a corrected configuration
  above it is the root. The same holds for signers that P7 refuses.
- The version is kept in the configuration, so that an older synapse
  sees that it is older and names the problem. The number is the one
  the rule file states already, `synapse = 1`: the format of the
  configuration, not the version of the program. Every change of
  what P5 or P7 accept raises it. A rule file of a higher format
  states it in its first line, `synapse = <number>` and nothing
  else, so that a synapse which cannot parse the rest still reads
  it. Such a rule file is never passed over: the run ends without a
  verdict and says that a newer synapse is needed.

What is not passed over, besides a higher format: the lowest commit
with an accepted configuration that has two parents, or a tree that
P8 refuses. It is the root, an invalid one. To pass over a commit
with two parents would make the one-parent commit above it a root,
which is the fast forward of "At most one parent" again.

What this form costs against the first: the root of a line depends
on what one version accepts, and the rule of the format is what
keeps two versions from finding two roots. A change of P5 or P7 that
forgets to raise the number breaks it; `docs/rules.md` states the
rule at P5.

### `--root` and the kept root compare

A named root and a kept root do not choose the root. Every run finds
the root from the line, down to the bottom, and compares (T3). So
two people who judge the same line find the same root, whatever they
name, and a named commit that is higher than the root refuses the
line instead of cutting it.

The cost: a run reads the first-parent chain down to the bottom, one
lookup of a path per commit below the root, in `verify`, `check` and
`approve`. The attack measured the prototype at a millisecond for
each such commit, since it ran one strict check of Git per tree; the
increment looks the path up with fewer processes and says what it
measured. A shallow clone is refused (L6), so a job needs the whole
history, which a founding with a cut did not ask of it.

The other way stops the walk where the kept root is on the line: the
history below a commit is fixed by its id, and the root was found
once by a whole walk. It is not proposed for 1.2.0: two ways to find
the root are two ways to be wrong, and the first is fast enough
where the lookup is.

### What still binds an approval to the root

An approval is signed over the id of the root (A3). A run that took
another commit for the root would find no approval that verifies
above it. The root with parents changes no byte of an approval.

### A target of an approval is not below the root

M1 asks that the `Target` of an approval is on the line at or below
the first parent of the merge. It now also asks: at or above the
root. A commit below the root is not judged, and an approval cannot
name it as the state its approver was shown.

The base of a change may lie below the root. A branch that was cut
before the adoption merges without a rebase, where it changes no
path that the target changed since (M3). Its approvals name a
`Target` at or above the root (M1).

### `init` in a repository with a history

`init` writes the root as a commit whose one parent is the head of
the branch and whose tree is that head's tree with the two files of
the configuration. No branch for the earlier history, no option
`--earlier`, no id that changes. It refuses, as today, where the
branch holds a configuration already; it now asks whether the line
has a root, at any commit and not only at the head, since an
accepted configuration lower down is the root. An earlier attempt
that is not accepted does not stop it, once the head no longer holds
that rule file. It reads the line with the reader of the judge:
the attack built a tree in which Git's own lookup finds no rule file
and the judge finds one. And it refuses where the judge would give
no verdict.

### One kept root for a clone

A clone keeps one root, for all its targets (`synapse.root`). A
project that adopts synapse on `main` and later on a maintenance
branch cut before the adoption has two roots. `verify` of the second
target is then refused by the kept root; with `--root` it judges and
keeps nothing, so that target has no kept head (L7). Proposed for
1.2.0: this limit is stated, in `docs/verify.md` and where `init`
speaks. To keep a root for each target is a change of T3 and L7 of
its own (O40).

## Consequences

- A project with a history adopts synapse with one commit. Clones,
  forks, links and open branches stay as they are.
- A project whose line holds an accepted configuration already has
  its root there. One whose history holds a rule file that is not
  accepted adopts all the same: that commit is history.
- Two versions of synapse find the same root only while the format
  number tells them apart where they accept different things.
- What lies below the root is not protected and not reported as
  valid. `verify --commit` and `--tag` answer "below the root" for a
  commit of the line below it: neither valid nor invalid, with the
  exit status of "not on the line". A release that was tagged before
  the adoption has no verdict.
- The tree of the root holds whatever the history brought there. The
  people who found the line read that tree as the people who found
  a new line read theirs: the root is trusted.
- A version of synapse before 1.2.0 calls a line with such a root
  invalid: it walks to the bottom and finds no configuration there.
  It never calls it valid.
- A line that was valid under 1.1.0 has the same root, the same
  verdict for every commit and the same kept root and head.
- `verify` does more work on a long history: the walk to the bottom.

- A target that is set back below the kept root has no root on its
  line. `verify` refuses it by T3 and says that the target is behind
  the kept root; it does not call it invalid.
- The merges that a refusal of L7 lists as left out are those above
  the root.

## The attack

A reviewer on another model attacked the first form of this proposal
on 2026-12-29, with a prototype of the rule and histories built for
it. What it showed, and what became of it:

| Finding | Shown by | Now |
|---|---|---|
| A commit with a first parent below the root and the head of the target as its second re-founds the line by a fast forward; a clone without a kept root calls it valid. So does a merge of the target into an old branch, pushed by mistake | experiment | a root has at most one parent (O33) |
| One kept root for a clone, several roots in a project with maintenance branches | experiment | stated as a limit; O40 |
| `init` looks the rule file up with Git, the judge with its own reader; an unsorted tree below the root makes `init` found a line that `verify` calls invalid for good | experiment | one reader; no verdict where a tree on the way fails the strict checks (O35, O37) |
| An odd commit below the root, with a `parent` header at another place, is passed over without a word, and another reader finds a lower root | experiment | no verdict (O35) |
| The cost of the walk: a process for each commit below the root | experiment | a cheaper lookup; the cost is named (O34) |
| A head below the kept root read as "invalid, no root" | reading | the refusal of T3 |
| "the lowest holder" accepts nothing that "the lowest that parses" refuses, and blocks an adoption more often | reading | the maintainer chose "the lowest that is accepted", with the format number (O33) |

What held: with a kept or a named root no line without the root
passed; the chain below the root is fixed by the root's id; a branch
cut below the root merges, fails M3 where it changes a path that
changed since, and fails M1 with a `Target` below the root; an
approval binds to one root (A3); the suite of 1.1.0 passes on the
prototype, and 1.1.0 never calls a line with such a root valid.

### The attack on what was built

Two reviewers on another model attacked the built rule, "the lowest
that is accepted", on 2026-12-29, each with histories of its own and
the release 1.1.0 beside it. Neither got a valid verdict for a commit
without an approval in a clone that keeps or names the true root.
What they showed, and what became of it:

| Finding | Shown by | Now |
|---|---|---|
| The commit of a fast forward around the root with a rule file of a higher format, or a header read in two ways, ended the run without a verdict (status 2) where a kept or named root has to refuse (status 3): whoever can push chose "could not judge" | experiment, both reviewers | T3 comes first: a line without the named or kept root is refused and not searched |
| Such a line made the run pay before the refusal: 11 s and 3.3 GB for 4000 commits with wide top trees, where 1.1.0 took 0.08 s | experiment | the same: 0.1 s and 12 MB |
| An entry of the configuration below the root with the mode of a directory and a blob as its object was passed over, and Git prints a valid rule file for that path | experiment, both reviewers | no verdict (L6, O35) |
| Every top tree below the root was kept for the run: 1 GB for 100 000 commits | experiment | the top trees below the root are not kept: 140 MB |
| The program that checks one tree after the other named, for a refused tree, what Git wrote of an earlier tree that passed | experiment | the last word of a check counts |
| On a line without a root, a named commit was said to lie "above the root" | experiment | the refusal says that the line has no root |
| Spellings of a higher format that the guard does not take for one (`synapse=2`, a comment before it, CRLF) are passed over; two versions would find two roots if a later one read them as a format | experiment | P5 says that no synapse accepts them, and the maintainer confirmed it (O33). Nothing holds a later version to it but that sentence |
| An earlier commit of the line blocks the adoption for good: an accepted configuration of anybody's, even removed again, is the root; a rule file that states a higher format, or a top tree that Git's strict checks refuse (the mode 100664 of early Git), ends every run. 1.1.0 founded with a cut there | experiment | not changed: it follows from "the lowest that is accepted" (O33) and from "no verdict" below the root (O35). The way out is a line of its own, as before 1.2.0. The maintainer's answer: so for 1.2.0; a change that eases it is a candidate for a later version |
| A clone without blobs gives no verdict where a commit below the root holds a rule file | experiment | stated as a limit in `docs/verify.md` |
| `init` calls an accepted commit with two parents "the root of its line", and `verify` calls that root invalid; the report of a line without a root prints its lowest commit as `root` | experiment | not changed; the texts are known |

What held: the fast forward around the root is the class that 1.1.0
has as well, valid in a clone without a root and refused by a kept
or named one; the answers kept for two entries cannot be taken for
those of others; an approval binds to one root in both directions; a
branch cut below the root, a `Target` below it, `--commit` and
`--tag` below it, a second target with `--root`, and a commit above
the root that states a higher format (invalid, no end of the run)
answer as the rules say.

## The fixtures the rules need

Each is a history in `cmd/synapse`, with the rule it names:

| Rule | Passes | Fails |
|---|---|---|
| L2 | a root with one parent; a root without parents, as before; a root above a rule file that does not parse, above one that is a directory, above signers that P7 refuses | no commit holds the rule file; none holds an accepted configuration; a root with two parents, the fast forward of the attack, also with a configuration above it; a root whose tree P8 refuses, with a commit above it that mends the tree |
| L2, no verdict | — | a rule file below the root whose first line states a higher format, in `verify` and in `init` |
| L1 | commits with one parent below the root are not judged | a commit with one parent above the root |
| L6 | plain commits below the root, with one parent and with two | below the root: a commit with a `parent` header at another place, an object that the repository lacks, a top tree that is not sorted, the rule file or the signers as a directory that names a blob: no verdict |
| L5 | a commit and a tag above the root | a commit and a tag below the root: "below the root" |
| T3 | the named and the kept root are the root with a parent | two roots above one history: the named root refuses the other line; a named commit above the root refuses the line; a head below the kept root; a line without the kept or named root whose own root cannot be found; a named commit on a line without a root |
| A3 | an approval over the root with parents | an approval signed over the bottom commit, or over another holder of the rule file |
| M1 | a `Target` that is the root | a `Target` below the root |
| M2, M3 | a branch cut below the root, approved on a `Target` above it | such a branch that changes a path the root changed |
| I2 | a repair whose last valid commit is the root with parents | — |
| L7 | the kept head above a root with parents | a line that leaves out the kept head, as before |
| `init` | the root above a history; `verify` in a new clone agrees; the root above an earlier attempt that is not accepted | a line that has a root below its head; a line on which the judge gives no verdict |
