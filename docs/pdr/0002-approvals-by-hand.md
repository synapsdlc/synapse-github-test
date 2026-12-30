# PDR-0002: Approvals by hand until `approve` exists

Status: approved 2026-12-27

## Context

Every commit on the line of this repository above the root has to be
a merge with approvals (PDR-0008). `synapse approve` comes with
PDR-0004. Until then the maintainer still has to approve the
documents, `verify` and `approve` itself.

## Decision

A short script writes an approval exactly in the form of ADR-0001: it
builds the bytes, signs them with `ssh-keygen -Y sign` in the
namespace `synapse-approval`, and writes the commit with
`git commit-tree`. The maintainer runs it and merges with
`git merge --no-ff`. The script has tests and is removed when
`approve` exists.

The check until the first code exists is the script's own test.

<!-- answered: maintainer, 2026-12-27 -->
The script runs no check. `Check: pass` is the word of the person who
approves that they ran the check of the target's rule file on the
merge result and it passed; the script cannot tell. `approve` runs
the check itself (increment 3).

The line itself is founded by hand as well, until `init` exists:
`docs/founding.md` holds the steps, for this project and for any
other.

<!-- answered: maintainer, 2026-12-27 -->
The root is founded with the rule file in the form of ADR-0002, so
that the configuration of the root parses under the rules. The check
it names, `make check`, comes with the script; the sandbox around it
follows with the increment of `verify`.

## Done when

The maintainer approved and merged the script's own branch with the
script, and the approvals it wrote pass `verify` once `verify` exists.

## Consequences

- From the first merge on, the history of this repository is a
  fixture for `verify`.
- A mistake in the script shows at the latest when `verify` judges
  the history; then the line is repaired by the rules (I2).
