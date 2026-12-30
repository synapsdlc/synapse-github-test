# PDR-0006: `check` and the CI job

Status: approved 2026-12-27

## Context

`verify` judges what is merged. Authors and the forge need the answer
before the merge: would this branch, merged now, be valid?

## Decision

`synapse check` judges a presumed merge of a branch into the target and
names what is missing: roles, a passing check, four eyes, a stale
target.

`check` judges against the target as the forge holds it. It names the
root it stands on and asks for no pinned root: on a pull request the
protected target is what the forge prevents changes to, and the job
claims nothing about whether that target is the true one.

A published CI job uses it, for Forgejo first, then GitHub and GitLab,
in two parts: a build without credentials, and the judging, which runs
no code of the branch and uses the `synapse` and the rules of the
target. Its result is a status that blocks the merge button. A status
is no approval and counts for nothing in `verify`.

## Done when

On a pull request the status is red until the approvals cover every
role, and green afterwards, on each of the three forges.

## Consequences

- The job of a pull request needs no setting. A project that also
  runs `verify` over the whole line in CI names the root there, from
  a variable of the forge and never from a file in the repository: a
  re-founded line would bring its own file.
- The job fetches the whole history of the target; `verify` and
  `check` refuse a shallow clone.

- The forge prevents, Git proves: a merge pushed around the status is
  still caught by `verify`.
- The judging job must never run the branch's code with credentials;
  the guide says how each forge keeps the two parts apart.
