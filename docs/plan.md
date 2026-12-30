# The plan to release 1.0.0

Status: approved 2026-12-27

The work to release 1.0.0 is cut into eight increments, and
increments 2a to 2d between the second and the third. An increment
is one branch: its tests first, approved and merged by the maintainer
as one change. After each increment the product does more than
before. The order below is the order of work; an increment names the
product decision records (`docs/pdr/`) it fulfils and what it needs
from the maintainer.

The root holds the rules, the threat model, the records and this plan
(PDR-0001), and the maintainer's key with a backup key (PDR-0008);
`docs/founding.md` says how it is founded.

## How an increment is built

- **Tests first.** The first commit of an increment changes only tests
  and what runs them, and `make check` fails at it. The commits after
  it bring the code until `make check` passes, then tidy it while it
  stays passing. The tests of the first commit stand unchanged at the
  tip of the increment. A part that brings no behaviour, such as a
  document, needs no test.
- **One language.** Code and tests use the terms of
  `docs/glossary.md`; a new term enters it in the increment that
  needs it (ADR-0006).
- **The core apart.** Rules go into the core, tools behind ports
  (ADR-0006). An increment that needs something from outside states
  the port first.
- **Read before the end.** The maintainer can read an increment at
  any commit. Only the tip is approved.
- **Agent commits are marked.** A commit that an agent wrote carries
  the trailer `Assisted-by: <harness>:<model>` and no
  `Signed-off-by`. A harness may add lines of its own, such as a
  co-author or a session.

## Increment 1: approvals by hand (PDR-0002, M0)

- The script that writes an approval, with its tests and the
  `Makefile` whose `check` runs them.
- The first merge: the script itself, approved with itself.
- The README names the id of the root.

## Increment 2: `verify` (PDR-0003, M1)

- First commit: the fixture builder (ADR-0005), the passing and the
  failing fixtures that section 10 of `docs/rules.md` lists for every
  rule, the test that no rule lacks one, and the test that holds the
  border of the core (ADR-0006).
- The module and the program's frame; the check command in the rule
  file, sandboxed. Needs: `srt` on the maintainer's machine.
- The configuration: rule file, signers, patterns.
- The line, the root and the kept head.
- The approval: form, signature, roles. Holds the experiment on
  verifying signatures (ADR-0004); a second model reviews this part
  when it stands.
- The merge and the paths; a valid merge with roles, check and four
  eyes; an invalid merge and its repair.
- Output as text and as JSON; the report on a key; tags.
- `verify` on this repository's own history.
- A security review of the whole judge before the maintainer approves.

## Increment 2a: what the reviews of `verify` left (PDR-0003, M1)

Increment 2 was approved with limits that its reviews found and that
`docs/verify.md` names. This increment closes those that need no
other increment; it is a branch of its own, tests first.

- A commit below a tip that is headers alone is read as Git reads
  it, with an empty message, so that the run ends with a verdict. On
  the line or as a tip it is invalid by L6.
- The merge base without the walk to the root: the run keeps for
  every commit the place of the line from which it is reached and the
  highest place of the line it reaches, so a candidate on the line is
  decided without a walk. The test is a line of merges that each have
  the root as a second ancestor, with a bound on its time: the run
  reads every commit once in either way, so a count of commits read
  would not tell them apart.
- The comparison of the signature adapter with
  `ssh-keygen -Y verify -f` over the signers of the fixtures.
- Fixtures for the deep tree and the long line, small enough for
  `make check`; a test of the Git adapter that a commit-graph file
  which lies changes no verdict.
- Fixtures or tests of the command for what no experiment covered:
  a shallow clone, grafts, replace refs, a sha256 repository,
  repairs, `--commit`, `--tag`, `--key`, and two runs at once on one
  clone (L7, T3).

<!-- answered: maintainer, 2026-12-27 -->
- P7 refuses a key that can never verify: an Ed25519 key that is no
  point of prime order, an ECDSA key that is no point of the curve.
  Today such a key passes P7 and counts as a holder's key for P5, so
  a role looks held that nobody can use. The port of the verifier
  gets a question for it. This changes P7 in `docs/rules.md`.

Left to later increments: the signers line of
`scripts/approve-by-hand-test.sh` goes with the script (increment
3), and the tests of `approve` and `init` hold that they write a
signers line without a comment (increments 3 and 4); other versions
of Git, OpenSSH and Go are a matter of the CI jobs (increment 5). A
hardware sk key stays untested until the maintainer tries one;
`docs/verify.md` says so.

## Increment 2b: what the review of increment 2a found

A review of the merged increment 2a found two things, both tried
out before they were taken in.

- A commit that ends directly after its tree line or after a parent
  line is read since increment 2a, with its tree and its parents.
  Git refuses it ("bogus commit object", "bad parents"): it needs a
  byte after each of these lines. Below a tip the run walked over
  such an object and gave a verdict on a history that Git cannot
  walk. The run reads it as Git does: as no commit, and it ends
  without a verdict, as for an object the repository lacks. A commit
  whose headers go on after the parents and end without the empty
  line stays as O29 has it.
- Of two first runs at once on targets that stand on two roots, the
  second finds the root of the first kept, writes nothing and still
  answered "valid" with exit 0, with no root named or kept for its
  line (T3). The wait for the lock of increment 2a made this easier
  to reach: before, the run that lost the lock answered "root not
  pinned". A run that had to keep its root and finds another one
  kept answers "root not pinned".

Both change `docs/rules.md` (L6, L7 or T3) and `docs/verify.md` in
the same branch.

## Increment 2c: golangci-lint in the check

The maintainer asked for it on 2026-12-27. The check of this
repository gets a linter beside `gofmt` and `go vet`, so that every
merge is held to it.

- The program is the release binary of golangci-lint in one fixed
  version, as the project recommends over `go install`. A target of
  the Makefile loads the archive of that version, holds it to a
  SHA-256 that stands in the repository, and unpacks the program
  outside the tree, at `~/.cache/synapsdlc/bin`, where a check in a
  new directory finds it. This step needs the network and runs outside the
  sandbox; `make check` does not load anything.
- `make check` runs the program with `.golangci.yml`. Where the
  program is missing or of another version, the check fails and
  names the target that loads it.
- The linters are the standard set with `gosec` and `errorlint`.
- What they find in the code of today is repaired in this
  increment. An exception stands at its line with the linter and
  the reason; there is no list of known findings.
- The first commit holds the Makefile, `.golangci.yml` and the
  sandbox settings, and `make check` fails at it by what the
  linters find.
- `docs/verify.md` names the program and its version among what
  building needs.

Security paths this increment changes: `.synapse/sandbox.json` (the
check may read `.golangci.yml`), the `Makefile` that the check runs,
and `.golangci.yml` itself, which decides what the check accepts.
The CI jobs of increment 5 load the same version by the same target.

## Increment 2d: what the review of the whole judge found

A review of the judge as it stands after increment 2c found the
points below. The first four were tried out before they were taken
in; the others rest on reading. It is a branch of its own, tests
first, before increment 3.

- P8, a directory without an entry. The judge keeps what P8 has
  against a tree by the id of the tree, and "holds no entry" depends
  on where the tree stands. After the tree without entries was
  judged at the top, as the base of a branch, a later merge may hold
  a directory without an entry and is valid. The question moves to
  the directory that holds the entry, so that what is kept for a
  tree does not depend on its place. The test is a line of three
  merges that ends in such a directory.
- L6, a commit that starts with a line that goes on. Such an object
  is read as a commit without tree and parents; Git reads no commit
  ("bogus commit object"). Below a tip the run walked over it and
  answered "valid". The run reads it as Git does, as no commit, and
  ends without a verdict (O30).
- L6, an id of the other object format's length. A tree or a parent
  of 64 digits in a sha1 repository, or of 40 in a sha256 one, is
  read; Git reads no commit. The reading of a commit knows the
  length of an id in the repository, and the run ends without a
  verdict.
- A partial clone. Git loads an object that such a clone lacks from
  its remote, so `verify` reached the network, against
  `docs/verify.md`. The Git adapter switches the loading off, and
  the question for a password with it. An object that is missing
  ends the run without a verdict, as the page says; a partial clone
  that holds what the run reads is judged.
- A `git hash-object` that dies, by a signal or for want of memory,
  was read as a failed strict check, and the line was invalid by A1
  or P8. It ends the run without a verdict.
- The store keeps every comparison of two trees until the end of
  the run. That is removed: it grows with the line and saves little.
- Tests of the signature adapter of its own: the arithmetic of the
  curve against the base point, the eight points of small order and
  a key whose y is not below the prime. Today only the tests of the
  command reach it.

<!-- answered: maintainer, 2026-12-27 -->
- L7, a kept head without a kept root in a run with `--root`. L7
  says that it refuses the line, and that a run with `--root` reads
  the kept head only when the named root is the kept one; the code
  followed the second and judged. It refuses the line in every run,
  with the exit status of L7, until a person removes the head. A
  run whose named root is another than the kept one stays as it is.

<!-- answered: maintainer, 2026-12-27 -->
- A partial clone is not refused by L6 like a shallow one: that
  would refuse clones whose line is complete.

The documents of the same branch: `docs/rules.md` gets the answer
O31 with what changes in L6, L7 and P8. `docs/verify.md` names L6
among the rules of a commit and M3 and I2 among the reasons of an
approval, says how the approvals of a merge without a single base
are named, which is W1, A3, A4 and M1 before M3, names the field
`key` of the JSON report, and says what a lock file left behind
does and which merges `--key` lists.

Left as they are: `notApproval` and the armour kept with a
signature, which the comparison with `ssh-keygen` reads. Not tried
by this increment: a hardware sk key, and other versions of Git,
OpenSSH and Go (increment 5).

## Increment 3: `approve` (PDR-0004, M2)

- What a change needs: the roles, the paths, what is still missing.
- Running the check of the target on the merge result.
- Showing what is approved, signing, writing the commit; a repair
  shows what entered without approval.
- The script of PDR-0002 is removed; from here the maintainer
  approves with `approve`.

## Increment 4: `init` (PDR-0005, M2)

- `init` in an empty repository: rule file, signers, sandboxed check,
  the root; prints the id of the root.
- `init` in a repository with a history: the new line and the name of
  the earlier one.
- The quickstart in the README, run as a test from an empty
  directory. Needs: the module path served, so that `go install`
  finds it.

## Increment 5: `check` and the CI jobs (PDR-0006, M3)

- `check`: the presumed merge and what is missing.
- The CI job for Forgejo in its two parts. Needs: the CI runner on
  the forge.
- The CI jobs for GitHub and GitLab. Needs: a repository with CI on
  each.

## Increment 5a: what the review of increments 3 to 5 left

A review of `approve`, `init` and `check` left the points below. It
is a branch of its own, tests first, before increment 6.

- A process that the check leaves running. `approve` runs the check
  in a process group of its own and stops the whole group when the
  check command has ended, passed or failed. Such a process that
  holds the output of the check kept `approve` waiting until it
  ended; `approve` now goes on after it stopped the group. A process
  that left the group, by a session of its own, is not stopped; its
  output is no longer read. The terminal sends its signals to the
  group of `approve` alone, so `approve` stops the check where it is
  interrupted.
- Tests of the adapter that runs the check, of its own: the place of
  a run and its removal, the words of the check that name a file of
  the target, the environment and the output of the command, and how
  a program is looked up. Today only the tests of the command reach
  it.
- Tests of the adapter that signs with `ssh-keygen`, of its own:
  where the public key is read, and a signature that `ssh-keygen`
  takes.

The documents of the same branch: `docs/approve.md` says what
happens to a process the check leaves running.

Left as it is: no test of an approval that is written and does not
count, since `ssh-keygen` refuses a key pair that does not match
before `approve` writes.

## Increment 6: the forge (PDR-0007, M3)

- The guide to the forge's settings.
- The test on Forgejo with two principals. Needs: a second principal
  of the maintainer.

## Increment 7: the project governs itself (PDR-0008, M4)

- The CI job on this repository; the contributing guide and the agent
  rules (`AGENTS.md`, a security path).
- `verify` over the whole history; the retro of the first weeks.

Built: the jobs `synapse-judge` and `synapse-verify` in
`.forgejo/workflows`, tried word for word in a throwaway repository
of the forge; `AGENTS.md`, `CONTRIBUTING.md` and a rule for the
security paths; the retro as a draft in `docs/retro-2026-12-28.md`.
Needs from the maintainer: the push of `main`, the settings of
`docs/forge.md` on the repository with the variable `SYNAPSE_ROOT`,
and the answers to the retro.

## Increment 8: the documents and the release (PDR-0009, M5)

- The two diagrams of the vision: the seven phases, and the process
  in lanes.
- The documents: quickstart, the rules, keys and the trust root, the
  forge guide, troubleshooting.
- The release role, the version file, the tag by CI as
  `docs/releasing.md` says (Q9); the job of this repository becomes
  the example of that guide. Needs: a credential with which CI pushes
  the tag.
- The release review with a view on the documents; the release
  change. Needs: the maintainer's approval.

Built so far, as two branches above increment 7: `documents` with
the quickstart, `docs/keys.md`, `docs/troubleshooting.md` and the two
diagrams; `release` with the release role, the rule for `VERSION` and
the job `synapse-tag`, which pushes the tag with the token of the
job. The release review ran on `release`; what it and the second
attack found was closed on four branches above it, and the
maintainer's answers to the open choices followed on a fifth. The
release change brings `VERSION` with `1.0.0` and moves the judge of
the three jobs to a commit of `main` that holds those fixes.

## What the plan does not hold

Estimates (Q14), and anything after 1.0.0; that is in `ROADMAP.md`.
