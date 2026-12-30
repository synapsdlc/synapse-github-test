# PDR-0007: The forge guide and the test on Forgejo

Status: approved 2026-12-27

## Context

The guarantee meets real teams on a forge. The forge's settings decide
whether the honest path is also the easy one.

## Decision

A guide to the forge's settings: merge commits only, the required
status, the protected target. It is proven by one test on a real
Forgejo with two people.

## Done when

On Forgejo two people approve a pull request and the forge merges it;
`verify` in a fresh clone agrees; a merge pushed around the status is
refused by `verify`.

## Consequences

- The test needs a second person or a second principal, and a CI
  runner on the forge; both come from the maintainer.
- Squash and rebase merges are not supported: they make new commits
  that no approval names.
