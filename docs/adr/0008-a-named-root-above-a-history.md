# ADR-0008: A named root above a history

Status: proposed by the agent on 2026-12-30, not decided. It changes
what counts as a valid approval: which commit is the root (L2, L6,
T3, L7). A reviewer on another model attacks it before the
maintainer decides (Q13). The attack is made: its findings stand
below under "The attack", and what the agent proposes after it
under "After the attack", which changes the decision proposed here.
The choices stand as O41 to O45 in section 9 of `docs/rules.md`,
each open.

It is the change that eases an adoption, the candidate of
`ROADMAP.md` and G3 of `docs/plan-after-1.0.md`. Where it is
accepted it changes O34 of ADR-0007, "a named and a kept root
compare", for one case, and leaves the rest of ADR-0007 standing.

## Context

Since 1.2.0 a project with a history adopts synapse with one commit:
the root is the lowest commit of the line whose configuration is
accepted (L2), and what lies below is not judged. Every run finds
that root from the line alone, down to its lowest commit, and
compares it with the named or kept one (T3, O34).

So the history below decides whether a project can adopt at all.
The attack on 1.2.0 showed it, and 1.3.0 changed none of it. An
earlier commit of the line blocks an adoption in four ways:

1. **An accepted configuration of anybody's.** A commit below the
   head holds a rule file and signers that P5 and P7 accept. It is
   the root, also where a later commit removed the two files again.
   `init` refuses ("a line is founded once"). The cases that bring
   it: a try of synapse that was given up; a fork of a project that
   uses synapse, whose own maintainers stand in no signers; a line
   whose only key is lost (T4).
2. **A rule file of a higher format.** A commit below the root whose
   rule file states a format above the one this synapse knows ends
   every run without a verdict (L2).
3. **A commit or a tree that is not read in one way.** A commit
   below the root with a header at another place, an object that
   the clone lacks, or a tree on the way to the rule file that Git's
   strict checks refuse ends every run without a verdict (L6, O35).
   The top tree of every commit is on that way. The case that a
   project of some age meets: a top tree with an entry of the mode
   `100664`, which Git wrote in its first year.
4. **An accepted configuration in a commit that is no root.** The
   lowest commit with an accepted configuration has two parents, or
   a tree that P8 refuses. It is an invalid root, and no higher
   commit takes its place (L2).

In each case the way out is the one from before 1.2.0: a line of its
own, with a cut of the history. That cut is the price that kept a
project from adopting, and the reason for ADR-0007.

## What the root must not pass over, and what it may

A run that finds the root from the line alone, with no word from the
person, has one safe answer for each of the four, and ADR-0007 gives
it. What follows says why, so that the decision below changes only
what can change.

| Below the root | Passed over without a word? | Why |
|---|---|---|
| a rule file that is not accepted | yes, since 1.2.0 | it is history (O33) |
| an accepted configuration (1) | never | the commit above it that claims to be the root is a commit that anyone with a push writes: one commit on the target would found the line again, and a clone that keeps no root would call it valid |
| a higher format (2) | never | a newer synapse may take that commit for the root; an older one that passed over it would find another root |
| a commit or tree read in two ways (3) | never, with one exception below | another reader could find an accepted configuration there, and another root |
| an accepted configuration with two parents (4) | never | to pass over it makes the commit above it a root, which is the fast forward of ADR-0007 |

So nothing more is passed over by a run that was told nothing. What
is left is T3 itself: a re-founding is a line with another root,
from a clone alone it cannot be told from the original, and `verify`
has to be told the root. Each of 1, 2 and 4, and 3 where the
exception does not reach, is a re-founding in all but the cut. The
proposal lets a project re-found in place, and asks of it what T3
asks of every re-founding: that the root is told.

## Decision (proposed)

### A named root ends the walk

A run with `--root <id>` does not look below the named commit
where that commit could be a root:

- it is a commit of the line, the chain of first parents from the
  head of the target;
- it has at most one parent;
- its tree holds a configuration that P5 and P7 accept.

Such a commit is the root of the run. L2 asks of it what it asks of
every root, a tree that P8 does not refuse, and L6 that it is read
in one way; where one fails, the root is invalid or the run has no
verdict, as today. The commits of the line below it are below the
root: not judged and not read. The report counts them as far as the
first parents lead, without reading a tree.

A named commit that could not be a root, with two parents or
without an accepted configuration, ends no walk: the run goes as
today, down to the lowest commit, and T3 compares. So every merge
of a valid line, named as the root, is refused as today.

A run without `--root` in a clone that keeps no root walks to the
lowest commit, as today, and finds the root of L2. Nothing changes
for it: not the root, not a verdict, not a run without a verdict.

What changes is one answer. Today a named commit above the root of
L2 refuses the line (T3, "above the root of the line"). With this
proposal it is the root, where it could be one.

Which commits that are: only commits that the lower root does not
call valid. Above a root every valid commit is a merge with two
parents (L1), and a root has at most one. So a named root above the
root of L2 is a commit with one parent on the first-parent chain,
which under the lower root is invalid by L1, with everything above
it until a repair. Nobody names a root inside a valid line and cuts
it; the name chooses between two lines that exclude each other, the
one below the commit and the one that starts with it.

### The kept root ends the walk too

Where the clone keeps a root and the line holds it, the run does
not look below it either. The history below a commit is fixed by
its id, and the root was accepted when it was kept. This is the
"other way" of O34, which ADR-0007 called safe and did not take, to
have one way to find the root. It comes with this proposal because
a root that was named once must stay the root of that clone without
the name, and it ends the walk that D1 of the plan left ("the
search for the ancestors of the root"): `verify`, `check` and
`approve` in a clone with a kept root read no commit below it.

A line that does not hold the kept root is refused before anything
of it is read, as today.

### A named root is kept where none is

Today a run with `--root` keeps nothing in a clone that keeps no
root. With this proposal it keeps the named root, when the line is
judged on it and the clone's configuration can be written, and says
so, as the first run without a name does. Otherwise a project with a
named root above a history would have no kept root and no kept head
(L7) in any clone, and would name the root in every run.

Where a root is kept, a run with `--root` reads and writes as today:
the named root decides for that run, and the kept one is neither
read nor changed.

### `init` founds above an earlier root where it is told to

`init` refuses, as today, where the line has a root already, at the
head or below it, and where the judge would give no verdict. With
the new option `--anew` it founds all the same: it writes the root
as one commit above the head, as O37 says, with the two files of the
new configuration in the place of whatever the head holds there. It
then says, on the standard error and with the id, that the line
holds an earlier root or cannot be read below, that this root is the
root only for whoever names it, and the command to name it:
`synapse verify --root <id> refs/heads/<branch>`.

`--anew` without need, on a line that has no root and reads well, is
a wrong use: the plain `init` founds there, and its root needs no
name.

### The mode `100664` is read as Git reads it

One exception to 3, for a run that was told nothing. A tree below
the root whose only fault for Git's strict checks is an entry of the
mode `100664` is read as Git's ordinary checks read it: the entry is
a regular file. Every reader of Git takes that mode for a file, and
Git's own `fsck` passes it outside its strict form, as the one mode
of early Git. The entry is not on the way to the rule file where it
is not `.synapse` itself or a file of the configuration: there the
exception does not hold, and the run ends without a verdict as
today.

At the root and above it nothing changes: P8 and L6 judge those
trees as today.

## What is not proposed

- **A root that says so itself.** The rule file of the adopting root
  could state that the line starts with it, for example by naming
  its parent, and a run without a name could then take the highest
  such commit for the root. Then one commit pushed onto the target
  founds the line again for every clone that keeps no root, which
  is the "highest" reading that ADR-0007 refused. A name keeps the
  run that was told nothing as it is.
- **To pass over a higher format, or a root with two parents.** The
  reasons of the table hold. Below a named or kept root they are
  not read any more, which is all the ease they get.
- **A shallow clone above a named root.** A job would then need only
  the history above the root. L6 refuses a shallow clone for its own
  reasons, and this proposal does not touch them.
- **A kept root for each target** (O40). It stays a change of its
  own.

## Consequences

- A project that a commit of its history blocked adopts synapse
  with `init --anew` and no cut: no id changes, no branch is
  rebased. So does a fork of a project that uses synapse, and a
  project whose only key is lost: T4's "founds the line anew" no
  longer means a cut.
- Such a project has to tell its root, in its `README.md`, in the
  job (`check --root`, the variable `SYNAPSE_ROOT` of `ci/*.yml`)
  and to every newcomer. A run that is told nothing finds the
  earlier root, or none, or gives no verdict; it never calls the
  line valid.
- **A named root is now a choice, where it was a check.** Today a
  person who names a commit that is not the root of L2 is refused,
  whatever the line holds. With this proposal a person who names a
  commit that somebody pushed onto the target, with one parent and
  a configuration of their own, gets the line judged from that
  commit, and valid where its author approved what follows. The
  person was told a wrong root; T3 always rested on the root being
  told rightly, and a re-founding by a cut that is pushed with
  force passes a wrongly told root today. What is new: the plain
  push of one commit is enough, where it took a push with force.
  A target that takes no push (`docs/forge.md`) lets neither
  through: what reaches it is a merge, and a merge is no root.
- So the id of the root is not taken from the clone that is judged.
  A `README.md` of the head names whatever the head's author wrote.
  `docs/verify.md`, `docs/quickstart.md` and `AGENTS.md` say where
  the id comes from: from the project by another way than the
  clone, or from a clone that kept it earlier.
- A clone that keeps the earlier root refuses nothing and calls the
  line invalid from the new root on (L1): its holder is told the
  new root as after every re-founding, removes the kept root and
  head by hand (L7, "Nothing kept") and names the new one.
- Two people who judge one line may now stand on two roots: the one
  who was told nothing on the root of L2, the one who names a commit
  on that commit. They never both call a commit valid that only one
  of the roots covers: an approval is signed over the id of its root
  (A3), and the named root is invalid under the lower one.
- `verify`, `check` and `approve` in a clone with a kept root, and
  every run with a named one, no longer pay for the history below.
  A first run without a name pays as today.
- A line that 1.3.0 finds valid has the same root and the same
  verdicts in a run without `--root`, and in a run that names its
  root. No byte of an approval changes.
- A version before this one refuses the named root above a history
  (T3). It never calls such a line valid.

## The attack

Made on 2026-12-30 by a reviewer on another model, in a clone of
its own at the commit of this proposal, with the unchanged code and
a prototype of O41 to O45 beside it (Git 2.98.0, Go 1.27.5). Its
verdict: not to be taken as written. With the true root named or
kept, no commit became valid that 1.3.0 calls invalid, and a run
without a name in a clone that keeps nothing went as before. What
it showed, the worst first:

1. **One plain push and a misread id give a valid line, and it
   stays** (O41, O43, O42). R, a valid merge, then X2 pushed with
   one parent and a configuration of the attacker's, then a merge
   that the attacker approved over X2. 1.3.0 refuses `--root X2`
   with the status 3. The prototype says valid and keeps X2; the
   next run without a name says valid; when the target is set back,
   that clone says "the target is behind the kept root", which reads
   as "fetch later". The `README.md` of the head, where every
   document of synapse sends a newcomer for the id, names X2. No
   push with force is needed, so a protection that only refuses
   forced pushes does not stop it. The proposal named this cost;
   the attack shows how little it takes.
2. **`approve --root X2` signs an honest approval over the
   attacker's root** (O41) in a clone that keeps R, and says nothing
   of the kept root. A3 keeps the approval from counting under R; it
   counts on the attacker's line.
3. **"A merge is no root" holds only for a merge commit.** A commit
   of a branch with a configuration, merged with an "update branch"
   and brought to the target by a fast forward, lies on the line
   with one parent. So does every commit that a forge writes by
   rebase or squash. O41 is safe only on a target that takes merge
   commits only.
4. **"Its only fault is the mode `100664`" cannot be read from
   Git's words** (O45). Git names `badFilemode` once for any bad
   mode, and last of several faults; the tree check keeps the last
   word. A top tree with `040000 .synapse` and a `100664` entry
   passed the prototype, and Git reads an accepted configuration
   there: two readers, two roots. Sound is only: the tree with each
   `100664` written as `100644` passes the strict checks.
5. **O45 misses where the mode lives.** Git keeps an unchanged tree
   byte for byte, so the head of such a project still holds the mode
   in a lower tree, and P8 refuses it at the root and above, where
   O45 changes nothing. `init` refuses until a file in each such
   directory changes.
6. **What a clone keeps goes wrong and stays so** (O43, O44). After
   `init --anew` the text of `init` sends the founder to a run
   without a name, which keeps the earlier root; O43 keeps a root
   for the whole clone from a run on any ref, also the branch of a
   pull request.
7. **"Reads no commit below" is not so.** The line is read to its
   lowest commit before T3, and the ancestors of the root are
   walked: 1.5 s with 100 000 commits below (9.6 s before). A commit
   that the clone lacks below the named root still ends the run.
   Reading nothing below would break O36, the merge base of a branch
   cut below the root.
8. **`init --anew`** stops at its own refusal of files that are in
   the index; founds a root that a merge with `--no-ff` leaves off
   the line; cannot tell "without need" from "with need" but by the
   whole walk; and `ci/github.yml` and `ci/gitlab.yml` name no root,
   so they refuse every pull request after it.
9. **"Two lines that exclude each other" is not so.** A repair that
   is approved over both roots is valid on both lines. What held:
   no commit that only one root covers is valid under both.

## After the attack (proposed)

The agent withdraws O43 and the wording of O45, and proposes O41 in
another form. The choice between the two forms is the maintainer's
(O41).

- **`--root` compares, as today.** A run that names a commit above
  the root of the line is refused (T3). A project that never founds
  anew keeps what 1.3.0 gives: a misread id is refused.
- **Founding anew is one act of a person in a clone**, apart from
  every ordinary run: a command of its own, such as `synapse root
  --anew <id>`, that shows the earlier root, how many valid merges
  and which people the clone leaves with it, says that the id must
  come from another place than this clone, asks, and writes a
  record into the clone. Only a clone with that record stands on a
  root above the root of the line; `verify`, `check` and `approve`
  say in every run that they do. A job gets the same by a variable
  that the forge holds and a pull request cannot set.
- **`init --anew`** (O44) founds above an earlier root, takes the
  old files out of the index itself, prints the command above and
  no run without a name, and says how the root reaches a target
  that takes no push. It asks for no proof of need. The jobs of
  `ci/` take the root from a variable, all three.
- **The kept root ends no walk** (O42 withdrawn for now): the cost
  is 1.5 s for 100 000 commits, and the merge base needs the
  ancestors (O36). It may come back as a change of its own.
- **The mode `100664`** (O45), below the root: a tree passes where
  it passes the strict checks with each `100664` written as
  `100644`. P8 at the root and above stays; the documents say that
  a project of that age changes a file in each such directory
  before it founds.
- The documents say before any code where the id of a root comes
  from: never from the clone that is judged.

The smaller form that the reviewer also named: O41 as first
proposed, without O43, a named run keeps nothing and says loudly
that its root stands above the root of the line. It needs no new
command, and every run in which a person typed a wrong id calls the
attacker's line valid (1 without its staying, 2 and 3).

Not tried by the attack: other readers of Git (JGit, go-git,
libgit2), an older Git, a repository with sha256, two runs at once.

## The fixtures the rules need

Each is a history in `cmd/synapse`, with the rule it names:

| Rule | Passes | Fails |
|---|---|---|
| T3, L2 | a named root above an earlier accepted configuration, also one that a later commit removed; above a rule file of a higher format; above a commit with a header at another place and above a tree that is not sorted; above an accepted configuration with two parents | the same four lines in a run that names nothing: the earlier root with everything above it invalid, or no verdict, as in 1.3.0 |
| T3 | — | a named commit that is not on the first-parent chain; one that holds no accepted configuration, and one with two parents: refused as in 1.3.0, after the walk to the lowest commit |
| L2, L6 | — | a named commit with one parent and an accepted configuration whose tree P8 refuses: an invalid root; one that is itself not read in one way: no verdict |
| T3, L1 | — | a merge of a valid line, named: refused as in 1.3.0, and no cut |
| A3 | approvals signed over the named root count above it | approvals signed over the earlier root, above the named one |
| M1 | a `Target` that is the named root | a `Target` below the named root |
| T3, L7 | a run with `--root` in a clone that keeps none keeps the named root and the head; the next run without a name stands on it and reads nothing below | a clone that keeps the earlier root: the line is invalid from the new root on, and nothing kept is changed; a clone that keeps a root, with another named: nothing kept is read or changed |
| T3 | a kept root on the line: no commit below it is read, shown by a history below it that would end the run | a line that does not hold the kept root, refused before it is read, as today |
| L6 | a top tree below the root with an entry of the mode `100664`, in a run that names nothing | the mode `100664` on `.synapse`, on the rule file or on the signers below the root: no verdict; any other fault of a tree below the root: no verdict, as today |
| `init` | `--anew` above an earlier root, above a higher format, above a tree that is not read in one way; `verify --root` with the id it printed says valid | `--anew` on a line without a root that reads well: a wrong use; `init` without it on each of those lines: refused as today |
