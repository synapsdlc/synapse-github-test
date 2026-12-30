# `synapse verify`

`synapse verify` judges the whole line of a target from its root up,
by the rules of `docs/rules.md`, and says for every commit on the
line whether it is valid and why not (PDR-0003). It reads a clone and
nothing else: it runs no code of the repository and needs no network.

```
synapse verify [options] <target>
```

The target is a full ref name, `refs/heads/<branch>` or
`refs/remotes/<remote>/<branch>`; a short name is refused.

| Option | What it does |
|---|---|
| `-C <dir>` | judges the repository in `<dir>` |
| `--root <id>` | refuses a line that does not stand on this root (T3) |
| `--commit <id>` | answers for this commit of the line only (L5); for a commit below the root, "below the root" |
| `--tag <ref>` | answers for the commit that `refs/tags/<tag>` names (L5), also through a tag of a tag. A tag that names no commit, or that states another type than its object has or none, gets no verdict, as Git refuses it: status 2 |
| `--key <key>` | lists the merges this key took part in, a report without a verdict; the key is named as in the signers, `"<type> <base64>"`, without the comment of a `.pub` file and not as a file; another form is refused with the status 2, since "0 merges" would read like an answer. A merge is listed where the line holds it and one of its approvals carries a signature that verifies under the key, also where that approval does not count or the merge is invalid |
| `--json` | writes the report as JSON |

## The exit status

| Status | Verdict |
|---|---|
| 0 | valid: the head of the line is valid, or the commit asked for is |
| 1 | invalid; also a repository that L6 refuses: grafts, a shallow clone |
| 2 | the command could not judge: no repository, no such ref, wrong use, a root or a commit that is no full id, a key in another form than the signers have, a tag that names no commit or that Git refuses |
| 3 | refused by the kept root or the kept head (T3, L7), or by `--root` |
| 4 | root not pinned: no root is named and none can be kept (T3) |
| 5 | the commit asked for is not on the line, or lies below the root (L5) |

## The root

Every run finds the root from the line itself: the lowest commit
whose configuration the rules accept (L2). `--root` and the kept root
do not choose it; the run compares, and refuses a line whose root is
another commit, also where the named commit is on the line above or
below the root. A line that does not hold the named or kept root at
all is refused at once, with the status 3: the run does not search
such a line for a root, so nothing in it changes the answer or what
the answer costs.

The commits of the line below the root are the history from before
the project adopted `synapse`. They are not judged and not listed;
the report says how many there are, in the line `below`, such as
`below  the root: 30 commits of the line, the history from before
it, not judged`. Where some
of them hold a rule file that the rules refuse, a note says how many
and what refuses the highest: they are history as well.

A rule file whose first line states a format above the one this
`synapse` knows ends the run with the status 2: a newer `synapse` may
take that commit for the root, so this one passes over nothing and
asks for the newer one.

A clone keeps one root, for all its targets. A project with a second
target that has a root of its own, such as a maintenance branch that
was cut before the first root, judges that target with `--root`; the
run keeps nothing, so that target has no kept head (O40).

A line with invalid commits below a repair is valid; the invalid
commits are still reported.

## What the clone keeps

Without `--root`, the first run keeps the root it found in the
clone's own Git configuration (`synapse.root`) and says so. Every run
keeps the highest valid commit of the line under
`synapse.<target>.head`, and only moves it up. A later run refuses
another root and a line that does not hold the kept head. A refusal
names the merges that the line leaves out, and says where the target
is only behind.

After the target was set back on purpose, remove the kept head by
hand; the next run trusts the line it finds as a first run does.
The refusal names this command:

```
git config --local --unset synapse.refs/heads/main.head
```

A run with `--root` keeps nothing unless the named root is the kept
one. Where the configuration file cannot be written, nothing is kept
and the report says so. A clone that keeps a head and no root is
refused in every run, also one with `--root`, until the head is
removed as above.

## How the report names a rule

Every reason names one rule of `docs/rules.md`.

- A commit of the line is invalid by every rule it breaks itself: L1,
  L2, L6, P5, P7, P8, P9, M3, M4, M5, F2. L6 stands for a commit, or
  the tip of a merge, that readers do not read alike. The rules M4,
  M5 and F2 are judged over the approvals that count.
- An approval that does not count names the first rule that stops it,
  in this order: W1, A3, A4, M1, M3, M2. One approval that does not
  count changes nothing for the others.
- A commit that claims to be an approval, by a subject that starts
  with `Approve`, and has not the form, is named with A1 or A2. It is
  itself the tip.
- Above invalid commits a merge is first judged like any other. Where
  it passes, it has to be a repair as well (I2): an approval that
  does not name the merge's first parent as its target does not count
  by I2. A merge that is then no repair is invalid by L4; where
  approvals for the repair exist and do not cover everything that
  entered, by L4 and I2.
- A merge whose change has no single base is invalid by M3, and M4,
  M5 and F2 are not judged for it. Its approvals are held to W1, A3,
  A4 and M1 like any other; one that passes these is named with M3,
  because the change has no paths to hold it to.
- A refusal of the whole run names L6, L7 or T3; a commit off the
  line, L5.

Below an invalid line the text names the last valid head, the
`last_valid` of the JSON. Where a commit above it is no merge (L1),
it names the way back for a commit that is not pushed:
`git branch <name> <head>` keeps what stands above,
`git reset --hard <the last valid head>` takes it back, and the
change comes again as a branch that is approved and merged. The
reset moves the branch that is checked out and drops what is not
committed, so the text asks for the branch of the line and for
nothing uncommitted. For the branch of a remote it names no
command: what stands there is pushed.

## The JSON report

The report holds `target`, `verdict`, `root`, `below` (the number of
commits below the root, where there are some), `head`, `last_valid`
and `commits`, the root first. On a line without a root, `root` is
its lowest commit, which is invalid by L2. A commit holds `id`, `kind` (`root`,
`merge` or `other`), `valid`, `repair`, `reasons`, `judged_by` (the
last valid commit, whose configuration judged it), `tip`, `base`,
`paths`, `entered` (of a repair), `needs` (the roles), `four_eyes`
(`required` or `not required`), `approvals` and `not_approval`. An
approval holds `id`, `approver`, `roles`, `check`, `target`, `key`,
`counts` and `reason`. A refused run holds `reasons`, `behind` and
`left_out`. `asked` is the commit a verdict with `--commit` or
`--tag` is about; `key` and `key_merges` answer `--key`; `notes` say
what was kept and what was passed over below the root. The verdicts
are `valid`, `invalid`, `refused`, `root not pinned`, `not on the
line` and `below the root`.

## What it does not bound

- An object the repository lacks ends the run with an error and no
  verdict. So does a commit that Git itself does not read: one that
  ends directly after its tree or after a parent, one that does not
  start with its tree, one that names its tree or a parent by an id
  of another length than the repository's. So does a
  `git hash-object` that dies or fails for another reason than a
  check: it checked nothing.
- A partial clone lacks objects on purpose, and `verify` loads none
  of them. It judges such a clone where the clone holds what the run
  reads: the commits, their trees and the two files of the
  configuration at every commit of the line.
- The merge base needs a walk only where a tip has several
  ancestors on the side of the line that are off the line: a commit
  of the line among them is decided by what the run keeps for every
  commit. The walk goes no lower than the lowest of them and not
  below a commit that the line reached before the earliest of them.
  A line of 12000 merges, each with the root as a second ancestor,
  took half a second. A line of merges whose tips each have two such
  ancestors far apart, both off the line, still costs a walk for
  each merge.
- Two runs at once on one clone: a run waits up to one second for
  the lock of the clone's configuration file. A run that does not
  get it keeps nothing and says so in a note; a first run, which has
  no root named or kept, then answers "root not pinned" (T3). A
  first run that gets the lock and finds the root of another line
  kept answers the same. A run that is killed while it writes can
  leave the lock behind, the file `config.lock` in the Git
  directory. Every later run then keeps nothing, and Git cannot
  write the configuration either, until a person removes the file.
- The walk below the root reads every commit of the line down to
  the lowest and looks the rule file up in each, in every run of
  `verify`, `check` and `approve`. A line with 4000 commits below the
  root, each with a top tree of its own, was judged in under half a
  second; one with 100 000 such commits and 50 entries in each top
  tree took ten seconds and 140 MB, whatever the length of the
  commit messages: the run keeps none of them. The time grows with
  the entries of the top trees, each of which Git checks strictly; a
  top tree that many commits hold is read once. Naming or keeping
  the root saves none of it. The commits below the root
  that are not on the line, such as those of merged branches, are
  walked as well and cost about a third of that each. `approve`
  judges twice, before the check and after it. A shallow
  clone is refused (L6), so a job needs the whole history. A clone
  without blobs (`--filter=blob:none`) lacks the rule files of the
  commits below the root that hold one and are not checked out, and
  the run ends without a verdict where it needs one of them.

## What it needs

- Git 2.40 or later. `verify` applies Git's strict checks to single
  objects with `git hash-object` (A1, P8), which checks an object
  from that version on; with an older Git `verify` refuses to run.
  It was tested with Git 2.56.1. The switch that stops the loading
  in a partial clone, `GIT_NO_LAZY_FETCH`, is known to Git from
  version 2.45 on; an older Git still loads from the remote.
- Nothing of OpenSSH: signatures are verified in Go (ADR-0004). The
  tests verify every signature with `ssh-keygen` as well, of OpenSSH
  10.6.

## Building it

```
make lint-tool
make build
.cache/synapse verify refs/heads/main
```

`make check` runs `gofmt`, `go vet`, golangci-lint and all tests.
The linter is the release binary of golangci-lint 2.16.0, which
`make lint-tool` loads once from the releases of that project, holds
to the SHA-256 in `scripts/golangci-lint.sha256` and puts at
`~/.cache/synapsdlc/bin/golangci-lint-<version>`, outside the tree,
where the sandbox may read it; this step alone needs the network.
Without the program, or with another version, the check fails and
names the target. `.golangci.yml` names the linters: the standard
set with `gosec` and `errorlint`. An exception stands at its line as
`//nolint:<linter>` with the reason. A new version changes the
`Makefile` and the checksum file together.

The rule file names `make check` inside the
sandbox of `.synapse/sandbox.json`, which lets the check read the
listed parts of the repository, write below `.cache` and reach no
network. A new directory at the top that the check has to read
enters that list.
